package daemon

import (
	"net/http"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/profile"
)

type privacySummaryView struct {
	EnabledCount          int  `json:"enabled_count"`
	TotalCount            int  `json:"total_count"`
	Port7890Clean         bool `json:"port_7890_clean"`
	HostsClean            bool `json:"hosts_clean"`
	CustomRootCAClean     bool `json:"custom_root_ca_clean"`
	OfficialSignatureOK   bool `json:"official_signature_ok"`
	OfficialSigSupported  bool `json:"official_signature_supported"`
	StripHostFingerprints bool `json:"strip_host_fingerprints"`
	TelemetryShieldOn     bool  `json:"telemetry_shield_on"`
	TelemetryBlockedTotal int64 `json:"telemetry_blocked_total"`
}

var (
	exposureCacheMu sync.Mutex
	exposureCache   host.ExposureReport
	exposureCacheAt time.Time
)

func (s *Server) cachedExposure(cfg *config.Config, force bool) host.ExposureReport {
	exposureCacheMu.Lock()
	defer exposureCacheMu.Unlock()
	if !force && !exposureCacheAt.IsZero() && time.Since(exposureCacheAt) < 30*time.Second {
		return exposureCache
	}
	rep := host.InspectExposure(cfg)
	exposureCache = rep
	exposureCacheAt = time.Now()
	return rep
}

func (s *Server) invalidateExposureCache() {
	exposureCacheMu.Lock()
	exposureCacheAt = time.Time{}
	exposureCacheMu.Unlock()
}

func (s *Server) privacySummary(cfg *config.Config) privacySummaryView {
	exp := s.cachedExposure(cfg, false)
	stats := s.audit.Stats()
	return privacySummaryView{
		EnabledCount:          exp.PrivacyEnabledCount,
		TotalCount:            exp.PrivacyTotalCount,
		Port7890Clean:         !exp.Port7890Exposed,
		HostsClean:            !exp.HostsPolluted,
		CustomRootCAClean:     len(exp.CustomRootCAs) == 0,
		OfficialSignatureOK:   exp.DesktopSignature.Verified,
		OfficialSigSupported:  exp.DesktopSignature.Supported,
		StripHostFingerprints: exp.StripHostFingerprints,
		TelemetryShieldOn:     cfg.Shield.TelemetryShield,
		TelemetryBlockedTotal: stats.BlockedTelemetry,
	}
}

func (s *Server) handlePrivacyExposure(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	force := r.URL.Query().Get("refresh") == "1"
	exp := s.cachedExposure(&cfg, force)
	syncRep := profile.InspectClaudeCodePrivacySettings(&cfg)
	writeJSON(w, http.StatusOK, map[string]any{
		"exposure":     exp,
		"privacy_sync": syncRep,
		"config":       cfg.Shield.ClaudeCodePrivacy,
	})
}

func (s *Server) handlePrivacyClaudeCodeUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DisableTelemetry           *bool `json:"disable_telemetry"`
		DisableErrorReporting      *bool `json:"disable_error_reporting"`
		DisableFeedbackSurvey      *bool `json:"disable_feedback_survey"`
		DisableFeedbackCommand     *bool `json:"disable_feedback_command"`
		DisableNonessentialTraffic *bool `json:"disable_nonessential_traffic"`
		StripHostFingerprints      *bool `json:"strip_host_fingerprints"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}

	s.mu.Lock()
	next := *s.cfg
	if body.DisableTelemetry != nil {
		v := *body.DisableTelemetry
		next.Shield.ClaudeCodePrivacy.DisableTelemetry = &v
	}
	if body.DisableErrorReporting != nil {
		v := *body.DisableErrorReporting
		next.Shield.ClaudeCodePrivacy.DisableErrorReporting = &v
	}
	if body.DisableFeedbackSurvey != nil {
		v := *body.DisableFeedbackSurvey
		next.Shield.ClaudeCodePrivacy.DisableFeedbackSurvey = &v
	}
	if body.DisableFeedbackCommand != nil {
		v := *body.DisableFeedbackCommand
		next.Shield.ClaudeCodePrivacy.DisableFeedbackCommand = &v
	}
	if body.DisableNonessentialTraffic != nil {
		next.Shield.ClaudeCodePrivacy.DisableNonessentialTraffic = *body.DisableNonessentialTraffic
	}
	if body.StripHostFingerprints != nil {
		v := *body.StripHostFingerprints
		next.Shield.ClaudeCodePrivacy.StripHostFingerprints = &v
	}
	err := s.saveConfig(&next)
	if err == nil {
		s.swapConfigLocked(next)
	}
	s.mu.Unlock()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	syncRep, syncErr := profile.ApplyClaudeCodePrivacySettings(&next)
	s.invalidateExposureCache()
	exp := s.cachedExposure(&next, true)

	resp := map[string]any{
		"ok":           syncErr == nil,
		"exposure":     exp,
		"privacy_sync": syncRep,
		"config":       next.Redacted(),
	}
	if syncErr != nil {
		resp["warning"] = syncErr.Error()
	}
	writeJSON(w, http.StatusOK, resp)
}
