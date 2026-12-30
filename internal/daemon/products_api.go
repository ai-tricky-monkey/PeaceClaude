package daemon

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"peaceclaude/internal/audit"
	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/multiprofile"
	"peaceclaude/internal/onestop"
	"peaceclaude/internal/policy"
)

type ProductOverviewItem struct {
	multiprofile.ProductSpec
	PackEnabled   bool                          `json:"pack_enabled"`
	PackRequired  bool                          `json:"pack_required"`
	PackDesc      string                        `json:"pack_desc"`
	ProtectedDoms []string                      `json:"protected_domains"`
	ActiveProfile string                        `json:"active_profile"`
	ActivePath    string                        `json:"active_path"`
	ActiveAuthOK   bool                             `json:"active_auth_detected"`
	ActiveAuthMsg  string                           `json:"active_auth_hint"`
	ActiveAccount  *multiprofile.ProductAccountInfo `json:"active_account,omitempty"`
	LaunchCmd      string                           `json:"launch_command"`
	Traffic        audit.ProductTrafficStats     `json:"traffic"`
	CLITool        *clitools.ToolStatus          `json:"cli_tool,omitempty"`
	DesktopTool    *clitools.ToolStatus          `json:"desktop_tool,omitempty"`
	DesktopInstall *onestop.DesktopStatus        `json:"desktop_install,omitempty"`
	OneStopReady   bool                          `json:"onestop_ready"`
	Profiles       []multiprofile.ProductProfile `json:"profiles"`
}

func (s *Server) effectiveProductHome() string {
	if h := s.effectiveNativeBrowserHome(); h != "" {
		return h
	}
	if strings.TrimSpace(s.integrationsEnv.HomeDir) != "" {
		return strings.TrimSpace(s.integrationsEnv.HomeDir)
	}
	if strings.TrimSpace(s.cliToolsEnv.HomeDir) != "" {
		return strings.TrimSpace(s.cliToolsEnv.HomeDir)
	}
	h, _ := os.UserHomeDir()
	return h
}

func (s *Server) handleProductsOverview(w http.ResponseWriter, _ *http.Request) {
	cfg := s.configSnapshot()
	homeDir := s.effectiveProductHome()
	enabledPacks := policy.EnabledPackSet(&cfg)
	packs := policy.ProviderPacks()
	packByID := make(map[string]policy.ProviderPack, len(packs))
	for _, p := range packs {
		packByID[p.ID] = p
	}
	auditStats := s.audit.Stats()
	tools, _ := s.cliTools.CachedList(s.effectiveCLIToolsEnv(&cfg))
	toolByID := make(map[string]clitools.ToolStatus, len(tools))
	for _, t := range tools {
		toolByID[string(t.ID)] = t
	}
	osEnv := s.effectiveOneStopEnv(&cfg)
	osItems := s.oneStop.Catalog(osEnv, s.oneStopCallbacks())
	osByID := make(map[string]onestop.CatalogItem, len(osItems))
	for _, oi := range osItems {
		osByID[oi.ID] = oi
	}

	specs := multiprofile.Catalog(homeDir)
	items := make([]ProductOverviewItem, 0, len(specs))
	for _, spec := range specs {
		profs, _ := multiprofile.List(&cfg, homeDir, spec.ID)
		activeName := multiprofile.ActiveProfileName(&cfg, spec.ID)
		pack := packByID[spec.PackID]
		traffic := auditStats.ProductTraffic[spec.PackID]

		var activeProf *multiprofile.ProductProfile
		for i := range profs {
			if profs[i].Active {
				activeProf = &profs[i]
				break
			}
		}
		if activeProf == nil && len(profs) > 0 {
			activeProf = &profs[0]
		}
		activePath := spec.NativeDir
		launchCmd := spec.LaunchHint
		var activeAuthOK bool
		var activeAuthMsg string
		var activeAcct *multiprofile.ProductAccountInfo
		if activeProf != nil {
			activeName = activeProf.Name
			activePath = activeProf.Path
			activeAuthOK = activeProf.AuthDetected
			activeAuthMsg = activeProf.AuthHint
			activeAcct = activeProf.Account
			launchCmd = activeProf.LaunchCommand
		}
		var cliPtr *clitools.ToolStatus
		if spec.CLIToolID != "" {
			if st, ok := toolByID[spec.CLIToolID]; ok {
				cp := st
				cliPtr = &cp
			}
		}
		var desktopPtr *clitools.ToolStatus
		if spec.ID == "claude" {
			if st, ok := toolByID[string(clitools.ToolClaudeDesktop)]; ok {
				cp := st
				desktopPtr = &cp
			}
		}
		var deskInstallPtr *onestop.DesktopStatus
		oneStopReady := false
		if oi, ok := osByID[spec.ID]; ok {
			ds := onestop.InspectDesktopQuick(osEnv, spec.ID)
			deskInstallPtr = &ds
			oneStopReady = oi.Ready
		}
		items = append(items, ProductOverviewItem{
			ProductSpec:    spec,
			PackEnabled:    enabledPacks[spec.PackID],
			PackRequired:   pack.Required,
			PackDesc:       pack.Desc,
			ProtectedDoms:  pack.Domains,
			ActiveProfile:  activeName,
			ActivePath:     activePath,
			ActiveAuthOK:   activeAuthOK,
			ActiveAuthMsg:  activeAuthMsg,
			ActiveAccount:  activeAcct,
			LaunchCmd:      launchCmd,
			Traffic:        traffic,
			CLITool:        cliPtr,
			DesktopTool:    desktopPtr,
			DesktopInstall: deskInstallPtr,
			OneStopReady:   oneStopReady,
			Profiles:       profs,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"products":             items,
		"product_profiles_dir": config.ProductProfilesDir(),
		"claude_profiles_dir":  config.ProfilesDir(),
		"telemetry_traffic":    auditStats.ProductTraffic["telemetry"],
	})
}

func (s *Server) handleProductProfileCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Product     string `json:"product"`
		Name        string `json:"name"`
		DisplayName string `json:"display_name"`
		Note        string `json:"note"`
		UseNow      bool   `json:"use_now"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	prod, ok := multiprofile.ParseProduct(body.Product)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知 AI 产品: " + body.Product})
		return
	}
	homeDir := s.effectiveProductHome()
	cfgSnap := s.configSnapshot()
	prof, err := multiprofile.Create(&cfgSnap, homeDir, prod, body.Name, body.DisplayName, body.Note)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var syncResults []integrations.ApplyResult
	if body.UseNow {
		s.mu.Lock()
		next := *s.cfg
		used, uerr := multiprofile.Use(&next, homeDir, prod, prof.Name)
		if uerr != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": uerr.Error()})
			return
		}
		if serr := s.saveConfig(&next); serr != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": serr.Error()})
			return
		}
		s.swapConfigLocked(next)
		s.mu.Unlock()
		prof = used
		if prod == "claude" || prod == "codex" {
			syncResults = s.syncWorkbenchesAfterSwitch()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"profile":      prof,
		"sync_results": syncResults,
	})
}

func (s *Server) handleProductProfileUse(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Product string `json:"product"`
		Name    string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	prod, ok := multiprofile.ParseProduct(body.Product)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知 AI 产品: " + body.Product})
		return
	}
	homeDir := s.effectiveProductHome()
	s.mu.Lock()
	next := *s.cfg
	prof, err := multiprofile.Use(&next, homeDir, prod, body.Name)
	if err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.saveConfig(&next); err != nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.swapConfigLocked(next)
	s.mu.Unlock()

	var syncResults []integrations.ApplyResult
	if prod == "claude" || prod == "codex" {
		syncResults = s.syncWorkbenchesAfterSwitch()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"profile":      prof,
		"sync_results": syncResults,
	})
}

func (s *Server) handleProductProfileDelete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Product string `json:"product"`
		Name    string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	prod, ok := multiprofile.ParseProduct(body.Product)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "未知 AI 产品: " + body.Product})
		return
	}
	homeDir := s.effectiveProductHome()
	cfgSnap := s.configSnapshot()
	if err := multiprofile.Delete(&cfgSnap, homeDir, prod, body.Name); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"product": prod,
		"deleted": strings.TrimSpace(body.Name),
	})
}

func (s *Server) handleProductProfileOpen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cfg := s.configSnapshot()
	homeDir := s.effectiveProductHome()
	if !multiprofile.IsAllowedOpenPath(&cfg, homeDir, body.Path) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "路径不在允许打开的 AI 产品档案白名单目录内"})
		return
	}
	clean := filepath.Clean(strings.TrimSpace(body.Path))
	fi, err := os.Stat(clean)
	if err != nil || !fi.IsDir() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "目标目录尚不存在（可先新建档案或启动对应产品一次）: " + clean})
		return
	}
	if s.customHome || os.Getenv("PEACECLAUDE_DISABLE_OPEN") == "1" {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"simulated": true,
			"path":      clean,
		})
		return
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", clean)
	} else {
		cmd = exec.Command("xdg-open", clean)
	}
	if err := cmd.Start(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "打开文件管理器失败: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"path": clean,
	})
}
