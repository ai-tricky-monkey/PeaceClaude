package daemon

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/profile"
)

const (
	autoHealInitialDelay    = 18 * time.Second
	autoHealInterval        = 3 * time.Minute
	autoHealRecoveryMinGap  = 20 * time.Second
	autoHealFailureCooldown = 15 * time.Minute
)

// DoctorSummary caches the latest lightweight doctor score & anomaly counts for /api/status.
type DoctorSummary struct {
	Score          int       `json:"score"`
	Grade          string    `json:"grade"`
	CriticalPassed int       `json:"critical_passed"`
	CriticalTotal  int       `json:"critical_total"`
	FailCount      int       `json:"fail_count"`
	WarnCount      int       `json:"warn_count"`
	FixableCount   int       `json:"fixable_count"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

// AutoHealStatus summarizes background periodic self-healing state.
type AutoHealStatus struct {
	Enabled          bool      `json:"enabled"`
	Running          bool      `json:"running"`
	IntervalSec      int       `json:"interval_sec"`
	LastCheckAt      time.Time `json:"last_check_at,omitempty"`
	LastHealAt       time.Time `json:"last_heal_at,omitempty"`
	LastHealActions  []string  `json:"last_heal_actions,omitempty"`
	LastHealError    string    `json:"last_heal_error,omitempty"`
	HealedTotal      int       `json:"healed_total"`
	ConsecutiveFails int       `json:"consecutive_fails"`
	PausedUntil      time.Time `json:"paused_until,omitempty"`
}

// isSafeAutoHealAction restricts unattended background repair to idempotent,
// non-privileged, non-destructive fixes. It explicitly excludes sudo pf installs,
// manual gate unlock, desktop kills/takeovers, and upstream protocol switches.
func isSafeAutoHealAction(act string) bool {
	switch act {
	case "recheck_egress",
		"enable_hardening",
		"repair_browser_shields",
		"enable_pac",
		"repair_binaries":
		return true
	default:
		return false
	}
}

func (s *Server) recordDoctorSummary(rep host.DoctorReport) {
	sum := DoctorSummary{
		Score:          rep.Score,
		Grade:          rep.Grade,
		CriticalPassed: rep.CriticalPassed,
		CriticalTotal:  rep.CriticalTotal,
		UpdatedAt:      time.Now().UTC(),
	}
	for _, ck := range rep.Checks {
		if ck.Status == "fail" {
			sum.FailCount++
		} else if ck.Status == "warn" {
			sum.WarnCount++
		}
		if ck.Status != "pass" && ck.Fixable && ck.FixAction != "" {
			sum.FixableCount++
		}
	}
	s.autoHealMu.Lock()
	s.doctorSummary = &sum
	s.autoHealMu.Unlock()
}

func (s *Server) doctorSummarySnapshot() *DoctorSummary {
	s.autoHealMu.RLock()
	defer s.autoHealMu.RUnlock()
	if s.doctorSummary == nil {
		return nil
	}
	cp := *s.doctorSummary
	return &cp
}

func (s *Server) autoHealSnapshot(cfg *config.Config) AutoHealStatus {
	s.autoHealMu.RLock()
	st := s.autoHealStatus
	if len(s.autoHealStatus.LastHealActions) > 0 {
		st.LastHealActions = append([]string(nil), s.autoHealStatus.LastHealActions...)
	}
	s.autoHealMu.RUnlock()
	st.Enabled = cfg.ShouldAutoHeal()
	st.IntervalSec = int(autoHealInterval / time.Second)
	return st
}

func (s *Server) resetAutoHealBackoff() {
	s.autoHealMu.Lock()
	s.autoHealStatus.ConsecutiveFails = 0
	s.autoHealStatus.PausedUntil = time.Time{}
	s.autoHealStatus.LastHealError = ""
	s.autoHealMu.Unlock()
}

func (s *Server) runDoctorInternal(ctx context.Context, cfg *config.Config, gateSnap egress.GateSnapshot) host.DoctorReport {
	if s.runDoctorFn != nil {
		return s.runDoctorFn(ctx, cfg, gateSnap)
	}
	return host.RunDoctor(ctx, cfg, true, gateSnap)
}

func (s *Server) execSafeHealAction(ctx context.Context, act string) (string, error) {
	cfg := s.configSnapshot()
	if s.safeHealActionFn != nil {
		return s.safeHealActionFn(ctx, &cfg, act)
	}
	switch act {
	case "enable_hardening":
		s.mu.Lock()
		next := *s.cfg
		next.Egress.FailClosed = true
		next.Shield.TelemetryShield = true
		next.Identity.SyncTimezone = true
		next.Identity.StripHostAnthropicEnv = true
		next.Identity.DisableDesktopQUIC = true
		next.Identity.BlockDesktopLocalDNS = true
		next.Identity.AutoPeaceDesktop = true
		tTrue := true
		next.Shield.ClaudeCodePrivacy.DisableTelemetry = &tTrue
		next.Shield.ClaudeCodePrivacy.DisableErrorReporting = &tTrue
		next.Shield.ClaudeCodePrivacy.DisableFeedbackSurvey = &tTrue
		next.Shield.ClaudeCodePrivacy.DisableFeedbackCommand = &tTrue
		next.Shield.ClaudeCodePrivacy.StripHostFingerprints = &tTrue
		if strings.TrimSpace(next.Identity.Language) == "" {
			next.Identity.Language = "en-US"
		}
		if strings.TrimSpace(next.Identity.Locale) == "" {
			next.Identity.Locale = "en_US.UTF-8"
		}
		if next.Listen.BindAddr == "" {
			next.Listen.BindAddr = "127.0.0.1"
		}
		_, _ = profile.Ensure(&next, next.ActiveProfile, "")
		if err := s.saveConfig(&next); err != nil {
			s.mu.Unlock()
			return "", fmt.Errorf("保存安全配置失败: %w", err)
		}
		s.swapConfigLocked(next)
		_ = os.Chmod(s.effectiveConfigPath(), 0o600)
		_, _ = profile.ApplyClaudeCodePrivacySettings(&next)
		s.invalidateExposureCache()
		s.mu.Unlock()
		return "已自动补齐安全加固与隐私保护开关", nil

	case "enable_pac":
		if s.customHome || cfg.Listen.BrowserPACPaused {
			return "", nil
		}
		if _, _, err := host.SetSystemBrowserPAC(&cfg, true, false); err != nil {
			return "", fmt.Errorf("开启浏览器 PAC 失败: %w", err)
		}
		s.mu.Lock()
		next := *s.cfg
		autoTrue := true
		next.Listen.AutoEnableBrowserPAC = &autoTrue
		next.Listen.BrowserPACPaused = false
		if s.saveConfig(&next) == nil {
			s.swapConfigLocked(next)
		}
		s.mu.Unlock()
		return "已自动恢复浏览器 PAC 分流护航", nil

	case "repair_browser_shields":
		repaired, healed, warns := launcher.RepairIsolatedBrowserShields(ctx, &cfg)
		if len(warns) > 0 && len(repaired) == 0 && len(healed) == 0 {
			return "", fmt.Errorf("%s", strings.Join(warns, "；"))
		}
		if len(repaired) > 0 || len(healed) > 0 {
			return fmt.Sprintf("已自动修复 %d 个隔离浏览器护盾", len(repaired)+len(healed)), nil
		}
		return "", nil

	case "recheck_egress":
		if s.gate.Snapshot().ManualLock {
			return "", nil
		}
		res := s.gate.Check(ctx, false)
		if !res.OK {
			return "", fmt.Errorf("出口复检未通过: %s", res.FailureReason)
		}
		return fmt.Sprintf("已自动复检并恢复静态出口 (%s)", res.EgressIP), nil

	case "repair_binaries":
		_, _ = profile.Ensure(&cfg, cfg.ActiveProfile, "")
		_, _, _, _ = host.WritePFArtifacts(&cfg)
		return "已自动补齐隔离目录与 pf 脚本产物", nil
	}
	return "", fmt.Errorf("unsupported auto-heal action: %s", act)
}

func doctorIssueCount(rep host.DoctorReport) int {
	n := 0
	for _, ck := range rep.Checks {
		if ck.Status != "pass" {
			n++
		}
	}
	return n
}

func (s *Server) runAutoHealPass(ctx context.Context, trigger string) {
	now := time.Now().UTC()
	s.autoHealMu.Lock()
	if s.autoHealStatus.Running {
		s.autoHealMu.Unlock()
		return
	}
	if trigger == "gate_recovered" && !s.autoHealStatus.LastCheckAt.IsZero() && now.Sub(s.autoHealStatus.LastCheckAt) < autoHealRecoveryMinGap {
		s.autoHealMu.Unlock()
		return
	}
	pausedUntil := s.autoHealStatus.PausedUntil
	s.autoHealStatus.Running = true
	s.autoHealMu.Unlock()

	defer func() {
		s.autoHealMu.Lock()
		s.autoHealStatus.Running = false
		s.autoHealMu.Unlock()
	}()

	cfg := s.configSnapshot()
	enabled := cfg.ShouldAutoHeal()
	s.autoHealMu.Lock()
	s.autoHealStatus.Enabled = enabled
	s.autoHealStatus.IntervalSec = int(autoHealInterval / time.Second)
	s.autoHealStatus.LastCheckAt = now
	s.autoHealMu.Unlock()

	// Skip running doctor on unconfigured fresh devices.
	if strings.TrimSpace(cfg.Upstream.Address) == "" {
		return
	}

	pctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()

	gateSnap := s.gate.Snapshot()
	before := s.runDoctorInternal(pctx, &cfg, gateSnap)
	s.recordDoctorSummary(before)

	if !enabled {
		return
	}
	if !pausedUntil.IsZero() && now.Before(pausedUntil) {
		return
	}

	seen := map[string]bool{}
	var todo []string
	for _, ck := range before.Checks {
		if ck.Status == "pass" || !ck.Fixable || !isSafeAutoHealAction(ck.FixAction) {
			continue
		}
		if ck.FixAction == "recheck_egress" && gateSnap.ManualLock {
			continue
		}
		if ck.FixAction == "enable_pac" && (s.customHome || cfg.Listen.BrowserPACPaused) {
			continue
		}
		if seen[ck.FixAction] {
			continue
		}
		seen[ck.FixAction] = true
		todo = append(todo, ck.FixAction)
	}

	if len(todo) == 0 {
		s.autoHealMu.Lock()
		s.autoHealStatus.ConsecutiveFails = 0
		s.autoHealStatus.PausedUntil = time.Time{}
		s.autoHealMu.Unlock()
		return
	}

	var actions []string
	var errs []string
	for _, act := range todo {
		msg, err := s.execSafeHealAction(pctx, act)
		if err != nil {
			errs = append(errs, err.Error())
		} else if msg != "" {
			actions = append(actions, msg)
		}
	}

	cfgAfter := s.configSnapshot()
	after := s.runDoctorInternal(pctx, &cfgAfter, s.gate.Snapshot())
	s.recordDoctorSummary(after)

	improved := after.Score > before.Score || doctorIssueCount(after) < doctorIssueCount(before)
	s.autoHealMu.Lock()
	defer s.autoHealMu.Unlock()
	if len(errs) == 0 && len(actions) > 0 {
		s.autoHealStatus.HealedTotal += len(actions)
		s.autoHealStatus.LastHealAt = time.Now().UTC()
		s.autoHealStatus.LastHealActions = actions
		s.autoHealStatus.LastHealError = ""
		s.autoHealStatus.ConsecutiveFails = 0
		s.autoHealStatus.PausedUntil = time.Time{}
		log.Printf("[auto-heal] trigger=%s healed=%d actions=%s", trigger, len(actions), strings.Join(actions, " | "))
	} else if improved && len(actions) > 0 {
		s.autoHealStatus.HealedTotal += len(actions)
		s.autoHealStatus.LastHealAt = time.Now().UTC()
		s.autoHealStatus.LastHealActions = actions
		s.autoHealStatus.LastHealError = strings.Join(errs, "；")
		s.autoHealStatus.ConsecutiveFails = 0
		s.autoHealStatus.PausedUntil = time.Time{}
		log.Printf("[auto-heal] trigger=%s partial-healed=%d warns=%s", trigger, len(actions), s.autoHealStatus.LastHealError)
	} else if len(errs) > 0 {
		s.autoHealStatus.ConsecutiveFails++
		s.autoHealStatus.LastHealError = strings.Join(errs, "；")
		if s.autoHealStatus.ConsecutiveFails >= 2 {
			s.autoHealStatus.PausedUntil = time.Now().UTC().Add(autoHealFailureCooldown)
			log.Printf("[auto-heal] trigger=%s circuit breaker tripped (consecutive=%d), pausing for %s: %s",
				trigger, s.autoHealStatus.ConsecutiveFails, autoHealFailureCooldown, s.autoHealStatus.LastHealError)
		} else {
			log.Printf("[auto-heal] trigger=%s failed (%d): %s", trigger, s.autoHealStatus.ConsecutiveFails, s.autoHealStatus.LastHealError)
		}
	}
}

func (s *Server) autoHealLoop(ctx context.Context) {
	first := time.NewTimer(autoHealInitialDelay)
	select {
	case <-ctx.Done():
		first.Stop()
		return
	case <-first.C:
	}
	s.runAutoHealPass(ctx, "startup")

	ticker := time.NewTicker(autoHealInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runAutoHealPass(ctx, "periodic")
		}
	}
}
