package profile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"peaceclaude/internal/config"
)

// ClaudeCodePrivacyEnvKeys lists all official Claude Code privacy env keys managed by PeaceClaude.
var ClaudeCodePrivacyEnvKeys = []string{
	"DISABLE_TELEMETRY",
	"DO_NOT_TRACK",
	"DISABLE_ERROR_REPORTING",
	"CLAUDE_CODE_DISABLE_FEEDBACK_SURVEY",
	"DISABLE_FEEDBACK_COMMAND",
	"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC",
}

// PrivacySwitchState summarizes the desired state of all Claude Code privacy controls.
type PrivacySwitchState struct {
	DisableTelemetry           bool `json:"disable_telemetry"`
	DisableErrorReporting      bool `json:"disable_error_reporting"`
	DisableFeedbackSurvey      bool `json:"disable_feedback_survey"`
	DisableFeedbackCommand     bool `json:"disable_feedback_command"`
	DisableNonessentialTraffic bool `json:"disable_nonessential_traffic"`
	StripHostFingerprints      bool `json:"strip_host_fingerprints"`
}

// ProfilePrivacyStatus reports the settings.json sync state for a single isolated profile.
type ProfilePrivacyStatus struct {
	Profile      string   `json:"profile"`
	SettingsPath string   `json:"settings_path"`
	Synced       bool     `json:"synced"`
	Updated      bool     `json:"updated,omitempty"`
	EnabledKeys  []string `json:"enabled_keys,omitempty"`
	Error        string   `json:"error,omitempty"`
}

// PrivacySyncReport summarizes Claude Code privacy settings inspection or synchronization.
type PrivacySyncReport struct {
	Desired  PrivacySwitchState     `json:"desired"`
	Profiles []ProfilePrivacyStatus `json:"profiles"`
	Synced   int                    `json:"synced"`
	Updated  int                    `json:"updated"`
	Errors   int                    `json:"errors"`
}

// DesiredPrivacyState resolves effective booleans from config.
func DesiredPrivacyState(cfg *config.Config) PrivacySwitchState {
	if cfg == nil {
		cfg = config.Default()
	}
	p := cfg.Shield.ClaudeCodePrivacy
	return PrivacySwitchState{
		DisableTelemetry:           p.ShouldDisableTelemetry(),
		DisableErrorReporting:      p.ShouldDisableErrorReporting(),
		DisableFeedbackSurvey:      p.ShouldDisableFeedbackSurvey(),
		DisableFeedbackCommand:     p.ShouldDisableFeedbackCommand(),
		DisableNonessentialTraffic: p.DisableNonessentialTraffic,
		StripHostFingerprints:      p.ShouldStripHostFingerprints(),
	}
}

func desiredPrivacyEnvMap(state PrivacySwitchState) map[string]bool {
	return map[string]bool{
		"DISABLE_TELEMETRY":                        state.DisableTelemetry,
		"DO_NOT_TRACK":                             state.DisableTelemetry,
		"DISABLE_ERROR_REPORTING":                  state.DisableErrorReporting,
		"CLAUDE_CODE_DISABLE_FEEDBACK_SURVEY":      state.DisableFeedbackSurvey,
		"DISABLE_FEEDBACK_COMMAND":                 state.DisableFeedbackCommand,
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": state.DisableNonessentialTraffic,
	}
}

// EnabledPrivacyEnvKeys returns the exact env keys set to "1" for the given config.
func EnabledPrivacyEnvKeys(cfg *config.Config) []string {
	want := desiredPrivacyEnvMap(DesiredPrivacyState(cfg))
	out := make([]string, 0, len(ClaudeCodePrivacyEnvKeys))
	for _, k := range ClaudeCodePrivacyEnvKeys {
		if want[k] {
			out = append(out, k)
		}
	}
	return out
}

func isTruthyEnvValue(key, val string) bool {
	if val == "" {
		return false
	}
	switch key {
	case "DISABLE_TELEMETRY", "DISABLE_ERROR_REPORTING", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC":
		// Claude Code treats ANY non-empty value (even "0") as enabled.
		return true
	default:
		switch strings.ToLower(strings.TrimSpace(val)) {
		case "1", "true", "yes", "on":
			return true
		default:
			return false
		}
	}
}

func readSettingsObject(path string) (map[string]any, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]any{}, false, nil
		}
		return nil, false, err
	}
	trimmed := bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	trimmed = bytes.TrimSpace(trimmed)
	if len(trimmed) == 0 {
		return map[string]any{}, true, nil
	}
	var doc map[string]any
	if err := json.Unmarshal(trimmed, &doc); err != nil {
		return nil, true, fmt.Errorf("settings.json 格式无效，已保留原文件未覆盖: %w", err)
	}
	if doc == nil {
		doc = map[string]any{}
	}
	if envRaw, exists := doc["env"]; exists && envRaw != nil {
		if _, ok := envRaw.(map[string]any); !ok {
			return nil, true, fmt.Errorf("settings.json 的 env 字段不是对象，已保留原文件未覆盖")
		}
	}
	return doc, true, nil
}

func writeSettingsObjectAtomic(path string, doc map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), "settings.json.*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	mode := os.FileMode(0o600)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	_ = os.Chmod(tmpName, mode)
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// InspectClaudeCodePrivacySettings inspects every isolated profile's settings.json without modifying files.
func InspectClaudeCodePrivacySettings(cfg *config.Config) PrivacySyncReport {
	return syncClaudeCodePrivacySettings(cfg, false)
}

// ApplyClaudeCodePrivacySettings atomically updates managed privacy keys across all isolated profiles'
// settings.json files. Enabled switches are written as "1"; disabled switches are DELETED (never "0").
func ApplyClaudeCodePrivacySettings(cfg *config.Config) (PrivacySyncReport, error) {
	rep := syncClaudeCodePrivacySettings(cfg, true)
	if rep.Errors > 0 {
		return rep, fmt.Errorf("有 %d 个隔离档案的 settings.json 未能写入（已保留原文件）", rep.Errors)
	}
	return rep, nil
}

func syncClaudeCodePrivacySettings(cfg *config.Config, write bool) PrivacySyncReport {
	if cfg == nil {
		cfg = config.Default()
	}
	desired := DesiredPrivacyState(cfg)
	wantMap := desiredPrivacyEnvMap(desired)
	rep := PrivacySyncReport{Desired: desired}

	profs, err := List(cfg)
	if err != nil || len(profs) == 0 {
		return rep
	}

	for _, p := range profs {
		settingsPath := filepath.Join(p.CLIConfigDir, "settings.json")
		st := ProfilePrivacyStatus{
			Profile:      p.Name,
			SettingsPath: settingsPath,
		}
		doc, exists, rerr := readSettingsObject(settingsPath)
		if rerr != nil {
			st.Error = rerr.Error()
			rep.Errors++
			rep.Profiles = append(rep.Profiles, st)
			continue
		}

		envMap := map[string]any{}
		if rawEnv, ok := doc["env"].(map[string]any); ok {
			for k, v := range rawEnv {
				envMap[k] = v
			}
		}

		changed := false
		for _, k := range ClaudeCodePrivacyEnvKeys {
			wantOn := wantMap[k]
			curVal, hasKey := envMap[k]
			curStr := ""
			if hasKey && curVal != nil {
				curStr = fmt.Sprint(curVal)
			}
			curOn := hasKey && isTruthyEnvValue(k, curStr)
			if wantOn {
				if curStr != "1" {
					envMap[k] = "1"
					changed = true
				}
				st.EnabledKeys = append(st.EnabledKeys, k)
			} else if hasKey {
				// CRITICAL: delete key rather than writing "0" because Claude Code treats any non-empty value as ON.
				delete(envMap, k)
				changed = true
			} else if curOn {
				delete(envMap, k)
				changed = true
			}
		}

		if write && changed {
			if len(envMap) > 0 {
				doc["env"] = envMap
			} else {
				delete(doc, "env")
			}
			if werr := writeSettingsObjectAtomic(settingsPath, doc); werr != nil {
				st.Error = werr.Error()
				rep.Errors++
				rep.Profiles = append(rep.Profiles, st)
				continue
			}
			st.Updated = true
			st.Synced = true
			rep.Updated++
			rep.Synced++
		} else {
			if !changed && (exists || len(EnabledPrivacyEnvKeys(cfg)) == 0) {
				st.Synced = true
				rep.Synced++
			} else if !changed && !exists {
				st.Synced = true
				rep.Synced++
			}
		}
		rep.Profiles = append(rep.Profiles, st)
	}
	return rep
}
