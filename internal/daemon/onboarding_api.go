package daemon

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/profile"
)

type onboardingStateView struct {
	NeedsSetup     bool                      `json:"needs_setup"`
	IsFreshDefault bool                      `json:"is_fresh_default"`
	Diagnosis      host.OnboardingDiagnosis  `json:"diagnosis"`
	LocalProxies   []host.DetectedLocalProxy `json:"local_proxies"`
	CloudLoggedIn  bool                      `json:"cloud_logged_in"`
	ProfilesCount  int                       `json:"profiles_count"`
}

var (
	localProxyCacheMu sync.Mutex
	localProxyCache   []host.DetectedLocalProxy
	localProxyCacheAt time.Time
)

func (s *Server) cachedLocalProxies(ctx context.Context, force bool) []host.DetectedLocalProxy {
	if s.scanLocalProxiesFn != nil {
		return s.scanLocalProxiesFn(ctx)
	}
	localProxyCacheMu.Lock()
	if !force && !localProxyCacheAt.IsZero() && time.Since(localProxyCacheAt) < 10*time.Second {
		cached := append([]host.DetectedLocalProxy(nil), localProxyCache...)
		localProxyCacheMu.Unlock()
		return cached
	}
	localProxyCacheMu.Unlock()

	pctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	hits := host.ScanLocalProxies(pctx)

	localProxyCacheMu.Lock()
	localProxyCache = append([]host.DetectedLocalProxy(nil), hits...)
	localProxyCacheAt = time.Now()
	localProxyCacheMu.Unlock()
	return hits
}

func (s *Server) onboardingState(ctx context.Context, cfg *config.Config, forceScan bool) onboardingStateView {
	snap := s.gate.Snapshot()
	var proxies []host.DetectedLocalProxy
	if !snap.Open || forceScan {
		proxies = s.cachedLocalProxies(ctx, forceScan)
	}
	diag := host.DiagnoseGateFailure(cfg, snap, proxies)
	profs, _ := profile.List(cfg)
	cloudSum := s.cloudSync.Summary()
	return onboardingStateView{
		NeedsSetup:     diag.NeedsSetup,
		IsFreshDefault: host.IsFreshDefaultUpstream(cfg),
		Diagnosis:      diag,
		LocalProxies:   proxies,
		CloudLoggedIn:  cloudSum.LoggedIn,
		ProfilesCount:  len(profs),
	}
}

func (s *Server) handleOnboardingState(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	force := r.URL.Query().Get("refresh") == "1"
	writeJSON(w, http.StatusOK, s.onboardingState(r.Context(), &cfg, force))
}

func (s *Server) handleOnboardingParseURI(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RawURI string `json:"raw_uri"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	parsed, err := host.ParseUpstreamURI(body.RawURI)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	// parsed.Password carries json:"-" and is never serialized in HTTP responses.
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"parsed": parsed,
	})
}

func (s *Server) handleOnboardingTestUpstream(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RawURI               string   `json:"raw_uri"`
		Mode                 string   `json:"mode"`
		Address              string   `json:"address"`
		Username             string   `json:"username"`
		Password             string   `json:"password"`
		BypassVPN            *bool    `json:"bypass_vpn"`
		ExpectedIP           string   `json:"expected_ip"`
		AllowedCountries     []string `json:"allowed_countries"`
		AutoExpectedIP       bool     `json:"auto_expected_ip"`
		AllowDetectedCountry bool     `json:"allow_detected_country"`
		SaveIfOK             bool     `json:"save_if_ok"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeDecodeJSONError(w, err)
		return
	}

	curCfg := s.configSnapshot()
	testCfg := curCfg

	mode := strings.TrimSpace(body.Mode)
	addr := strings.TrimSpace(body.Address)
	user := strings.TrimSpace(body.Username)
	pass := body.Password
	expectedIP := strings.TrimSpace(body.ExpectedIP)

	if strings.TrimSpace(body.RawURI) != "" {
		parsed, err := host.ParseUpstreamURI(body.RawURI)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if mode == "" {
			mode = parsed.Mode
		}
		if addr == "" {
			addr = parsed.Address
		}
		if user == "" && parsed.Username != "" {
			user = parsed.Username
		}
		if pass == "" && parsed.Password != "" {
			pass = parsed.Password
		}
		if expectedIP == "" && parsed.ExpectedIP != "" {
			expectedIP = parsed.ExpectedIP
		}
	}

	if mode == "" {
		mode = "direct-socks5"
	}
	if addr == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请填写代理地址（host:port）或粘贴完整代理链接"})
		return
	}
	testCfg.Upstream.Mode = mode
	testCfg.Upstream.Address = addr
	testCfg.Upstream.Username = user
	if pass != "" {
		testCfg.Upstream.Password = pass
	} else if addr != curCfg.Upstream.Address {
		// Never reuse an old node's password when testing a different address.
		testCfg.Upstream.Password = ""
	}
	if body.BypassVPN != nil {
		v := *body.BypassVPN
		testCfg.Upstream.BypassVPN = &v
	} else if mode != "local-proxy" {
		v := true
		testCfg.Upstream.BypassVPN = &v
	}

	if len(body.AllowedCountries) > 0 {
		testCfg.Egress.AllowedCountries = append([]string(nil), body.AllowedCountries...)
	}
	// Clear expected IP during probe only when auto-lock is requested so we can discover the true static exit IP.
	if expectedIP == "" && body.AutoExpectedIP {
		testCfg.Egress.ExpectedIP = ""
	} else {
		testCfg.Egress.ExpectedIP = expectedIP
	}
	if body.AllowDetectedCountry {
		testCfg.Egress.AllowedCountries = nil
	}
	if err := testCfg.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	probeCtx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	var res egress.ProbeResult
	if s.testProbeFn != nil {
		res = s.testProbeFn(probeCtx, &testCfg)
	} else {
		tmpGate := egress.NewGate(&testCfg)
		res = tmpGate.Check(probeCtx, false)
	}

	countryMismatch := false
	detectedCountry := strings.ToUpper(strings.TrimSpace(res.Country))
	if !res.OK && res.EgressIP != "" && detectedCountry != "" {
		lowReason := strings.ToLower(res.FailureReason)
		if strings.Contains(lowReason, "country") || strings.Contains(lowReason, "allowed") {
			countryMismatch = true
		}
	}

	saved := false
	if res.OK && body.SaveIfOK {
		finalCfg := curCfg
		finalCfg.Upstream.Mode = testCfg.Upstream.Mode
		finalCfg.Upstream.Address = testCfg.Upstream.Address
		finalCfg.Upstream.Username = testCfg.Upstream.Username
		if pass != "" || addr != curCfg.Upstream.Address {
			finalCfg.Upstream.Password = testCfg.Upstream.Password
		}
		finalCfg.Upstream.BypassVPN = testCfg.Upstream.BypassVPN

		switch {
		case expectedIP != "":
			finalCfg.Egress.ExpectedIP = expectedIP
		case body.AutoExpectedIP && mode != "local-proxy" && res.EgressIP != "":
			finalCfg.Egress.ExpectedIP = res.EgressIP
		case mode == "local-proxy":
			finalCfg.Egress.ExpectedIP = ""
		}

		if len(body.AllowedCountries) > 0 {
			finalCfg.Egress.AllowedCountries = append([]string(nil), body.AllowedCountries...)
		} else if body.AllowDetectedCountry && detectedCountry != "" {
			if !containsStringFold(finalCfg.Egress.AllowedCountries, detectedCountry) {
				finalCfg.Egress.AllowedCountries = append(finalCfg.Egress.AllowedCountries, detectedCountry)
			}
		}

		s.mu.Lock()
		err := s.saveConfig(&finalCfg)
		if err == nil {
			s.swapConfigLocked(finalCfg)
		}
		s.mu.Unlock()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存配置失败: " + err.Error()})
			return
		}
		saved = true
		s.gate.SetManualLock(false, "")
		checkCtx, ccancel := context.WithTimeout(r.Context(), 12*time.Second)
		_ = s.gate.Check(checkCtx, false)
		ccancel()
		s.goBG(s.syncNativeBrowserShield)
		s.goBG(func(context.Context) { s.refreshSystemBrowserPAC() })
	}

	// Build plain-language diagnosis for failed probes without leaking secrets or raw URI.
	var diag host.OnboardingDiagnosis
	if !res.OK {
		tmpSnap := egress.GateSnapshot{
			Open:       false,
			LockReason: res.FailureReason,
			LastProbe:  res,
		}
		diag = host.DiagnoseGateFailure(&testCfg, tmpSnap, nil)
		// Avoid showing "needs_setup" inside the setup wizard after the user actively tested an address.
		if diag.Code == "needs_setup" {
			diag.NeedsSetup = false
			diag.Code = "local_proxy_offline"
			diag.Title = "无法连接到输入的代理地址"
			diag.Summary = fmt.Sprintf("测试连接 %s 被拒绝，请确认该代理已启动或改填直连静态住宅 IP。", testCfg.Upstream.Address)
		}
	} else {
		diag = host.OnboardingDiagnosis{
			Code:     "ok",
			Severity: "ok",
			Title:    "静态出口测试通过",
			Summary:  fmt.Sprintf("已成功连通 %s（%s · %s · %dms）。", res.EgressIP, nonEmptyStr(res.Country, "未知"), nonEmptyStr(res.City, "未知"), res.LatencyMs),
		}
	}

	resp := map[string]any{
		"ok":               res.OK,
		"saved":            saved,
		"probe":            res,
		"diagnosis":        diag,
		"country_mismatch": countryMismatch,
		"detected_country": detectedCountry,
		"effective_mode":   testCfg.Upstream.Mode,
		"effective_addr":   testCfg.Upstream.Address,
	}
	if saved {
		afterCfg := s.configSnapshot()
		resp["config"] = afterCfg.Redacted()
		resp["gate"] = s.gate.Snapshot()
	}
	writeJSON(w, http.StatusOK, resp)
}

func containsStringFold(list []string, target string) bool {
	for _, item := range list {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func nonEmptyStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
