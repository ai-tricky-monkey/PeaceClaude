package daemon

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/policy"
)

func writeDecodeJSONError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, errUnsupportedMediaType) {
		status = http.StatusUnsupportedMediaType
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (s *Server) integrationEnv() integrations.EnvOptions {
	o := s.integrationsEnv
	r := o.Resolved()
	if _, err := os.Stat(r.PeaceBinPath); err != nil && s.selfBin != "" {
		o.PeaceBinPath = s.selfBin
	}
	return o
}

func (s *Server) gateTimezone() string {
	return s.gate.Snapshot().EffectiveTimezone
}

// syncWorkbenchesAfterSwitch rebinds already-integrated workbenches to the new active profile.
// Running apps are never killed here; they are reported as needs_restart.
func (s *Server) syncWorkbenchesAfterSwitch() []integrations.ApplyResult {
	s.integMu.Lock()
	defer s.integMu.Unlock()
	cfg := s.configSnapshot()
	if !cfg.Integrations.ShouldAutoSyncOnProfileSwitch() {
		return nil
	}
	return integrations.SyncActiveProfile(&cfg, s.integrationEnv(), false)
}

type packView struct {
	policy.ProviderPack
	Enabled bool `json:"enabled"`
}

func (s *Server) providersView(cfg *config.Config) map[string]any {
	enabled := policy.EnabledPackSet(cfg)
	packs := policy.ProviderPacks()
	views := make([]packView, 0, len(packs))
	for _, p := range packs {
		views = append(views, packView{ProviderPack: p, Enabled: enabled[p.ID]})
	}
	return map[string]any{"packs": views, "extra_domains": cfg.Shield.ExtraClaudeDomains}
}

func (s *Server) handleProvidersGet(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, s.providersView(&cfg))
}

func (s *Server) handleProvidersUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		EnabledProviderPacks []string `json:"enabled_provider_packs"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	for _, id := range body.EnabledProviderPacks {
		if !policy.IsValidProviderPack(id) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知安全域包: " + id})
			return
		}
	}
	s.mu.Lock()
	next := *s.cfg
	next.Shield.EnabledProviderPacks = slices.Clone(body.EnabledProviderPacks)
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()
	s.goBG(s.syncNativeBrowserShield)
	s.goBG(func(context.Context) { s.refreshSystemBrowserPAC() })
	cfg := s.configSnapshot()
	view := s.providersView(&cfg)
	view["ok"] = true
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleIntegrationsGet(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"clients":        integrations.Status(&cfg, s.integrationEnv()),
		"providers":      integrations.AllProviders,
		"auto_sync":      cfg.Integrations.ShouldAutoSyncOnProfileSwitch(),
		"active_profile": cfg.ActiveProfile,
		"backup_root":    filepath.Join(s.effectiveBaseDir(), "backups", "integrations"),
	})
}

func (s *Server) handleIntegrationsApply(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Client      string   `json:"client"`
		Providers   []string `json:"providers"`
		RestartApp  *bool    `json:"restart_app"`
		EnablePacks *bool    `json:"enable_packs"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	providers, err := integrations.NormalizeProviders(body.Providers)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var clients []integrations.ClientID
	if strings.EqualFold(strings.TrimSpace(body.Client), "all") {
		clients = integrations.AllClients
	} else if id, ok := integrations.ParseClient(body.Client); ok {
		clients = []integrations.ClientID{id}
	} else {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知接入目标: " + body.Client})
		return
	}
	restart := body.RestartApp == nil || *body.RestartApp
	s.integMu.Lock()
	defer s.integMu.Unlock()
	if body.EnablePacks == nil || *body.EnablePacks {
		s.enablePacksFor(providers)
	}
	cfg := s.configSnapshot()
	env := s.integrationEnv()
	ao := integrations.ApplyOptions{Providers: providers, RestartApp: restart, Timezone: s.gateTimezone()}
	results := make([]integrations.ApplyResult, 0, len(clients))
	for _, c := range clients {
		results = append(results, s.applyOne(&cfg, env, c, ao, len(clients) > 1))
	}
	s.recordSynced(results)
	cfgAfter := s.configSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"results": results,
		"clients": integrations.Status(&cfgAfter, env),
	})
}

func (s *Server) applyOne(cfg *config.Config, env integrations.EnvOptions, c integrations.ClientID, ao integrations.ApplyOptions, skipMissing bool) integrations.ApplyResult {
	if skipMissing {
		var st integrations.ClientStatus
		switch c {
		case integrations.ClientOrca:
			st = integrations.InspectOrca(cfg, env)
		case integrations.ClientT3Code:
			st = integrations.InspectT3Code(cfg, env)
		default:
			st = integrations.InspectClaudeCLI(cfg, env)
		}
		if !st.Installed {
			return integrations.ApplyResult{Client: c, OK: true, Message: "未检测到 " + st.Name + "，已跳过"}
		}
	}
	return integrations.Apply(cfg, env, c, ao)
}

func (s *Server) enablePacksFor(providers []string) {
	s.mu.Lock()
	next := *s.cfg
	if !integrations.EnsurePacks(&next, providers) {
		s.mu.Unlock()
		return
	}
	saved := s.saveConfig(&next) == nil
	if saved {
		s.swapConfigLocked(next)
	}
	s.mu.Unlock()
	if saved {
		s.goBG(s.syncNativeBrowserShield)
		s.goBG(func(context.Context) { s.refreshSystemBrowserPAC() })
	}
}

func (s *Server) recordSynced(results []integrations.ApplyResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := *s.cfg
	next.Integrations.SyncedClients = slices.Clone(next.Integrations.SyncedClients)
	set := map[string]bool{}
	for _, c := range next.Integrations.SyncedClients {
		set[c] = true
	}
	changed := false
	for _, r := range results {
		if r.OK && r.Changed && !set[string(r.Client)] {
			set[string(r.Client)] = true
			next.Integrations.SyncedClients = append(next.Integrations.SyncedClients, string(r.Client))
			changed = true
		}
	}
	if changed && s.saveConfig(&next) == nil {
		s.swapConfigLocked(next)
	}
}

func (s *Server) removeSynced(clients ...integrations.ClientID) {
	if len(clients) == 0 {
		return
	}
	drop := map[string]bool{}
	for _, c := range clients {
		drop[string(c)] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := *s.cfg
	kept := make([]string, 0, len(next.Integrations.SyncedClients))
	changed := false
	for _, c := range next.Integrations.SyncedClients {
		if drop[c] {
			changed = true
			continue
		}
		kept = append(kept, c)
	}
	if changed {
		next.Integrations.SyncedClients = kept
		if s.saveConfig(&next) == nil {
			s.swapConfigLocked(next)
		}
	}
}

func (s *Server) handleIntegrationsRollback(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Client     string `json:"client"`
		RestartApp *bool  `json:"restart_app"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	isAll := strings.EqualFold(strings.TrimSpace(body.Client), "all")
	var targetID integrations.ClientID
	if !isAll {
		var ok bool
		targetID, ok = integrations.ParseClient(body.Client)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知回滚目标: " + body.Client})
			return
		}
	}
	restart := body.RestartApp == nil || *body.RestartApp

	s.integMu.Lock()
	defer s.integMu.Unlock()
	cfg := s.configSnapshot()
	env := s.integrationEnv()

	var results []integrations.ApplyResult
	if isAll {
		for _, c := range integrations.AllClients {
			if integrations.LatestBackupDir(c) == "" {
				results = append(results, integrations.ApplyResult{Client: c, OK: true, Message: "无备份可回滚，已跳过"})
				continue
			}
			results = append(results, integrations.RollbackWithConfig(&cfg, env, c, restart))
		}
	} else {
		results = []integrations.ApplyResult{integrations.RollbackWithConfig(&cfg, env, targetID, restart)}
	}

	statuses := integrations.Status(&cfg, env)
	integratedByClient := map[integrations.ClientID]bool{}
	for _, st := range statuses {
		integratedByClient[st.ID] = st.Integrated
	}
	var rolledBack []integrations.ClientID
	for _, res := range results {
		if res.OK && (res.Changed || !integratedByClient[res.Client]) && !integratedByClient[res.Client] {
			rolledBack = append(rolledBack, res.Client)
		}
	}
	s.removeSynced(rolledBack...)

	writeJSON(w, http.StatusOK, map[string]any{"results": results, "clients": statuses})
}

func (s *Server) handleIntegrationsSyncProfile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Client     string `json:"client"`
		RestartApp *bool  `json:"restart_app"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	target := strings.TrimSpace(body.Client)
	isAll := target == "" || strings.EqualFold(target, "all")
	var id integrations.ClientID
	if !isAll {
		var ok bool
		id, ok = integrations.ParseClient(target)
		if !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知同步目标: " + body.Client})
			return
		}
	}
	force := body.RestartApp == nil || *body.RestartApp

	s.integMu.Lock()
	defer s.integMu.Unlock()
	cfg := s.configSnapshot()
	env := s.integrationEnv()
	var results []integrations.ApplyResult
	if isAll {
		results = integrations.SyncActiveProfile(&cfg, env, force)
	} else {
		results = []integrations.ApplyResult{integrations.SyncClientProfile(&cfg, env, id, force)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results, "clients": integrations.Status(&cfg, env)})
}

func (s *Server) handleIntegrationsSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AutoSyncOnProfileSwitch *bool `json:"auto_sync_on_profile_switch"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if body.AutoSyncOnProfileSwitch == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "缺少 auto_sync_on_profile_switch"})
		return
	}
	s.mu.Lock()
	next := *s.cfg
	v := *body.AutoSyncOnProfileSwitch
	next.Integrations.AutoSyncOnProfileSwitch = &v
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "auto_sync": v})
}
