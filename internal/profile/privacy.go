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
	"DISABLE_BUG_COMMAND",
	"DISABLE_AUTOUPDATER",
	"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC",
}

// ManagedSensitiveFileDenyRules lists the default permissions.deny rules managed by PeaceClaude
// to block Claude Code built-in file tools from reading common secret/credential paths.
// Note: shell commands (e.g. Bash cat) require OS/container isolation such as Docker.
var ManagedSensitiveFileDenyRules = []string{
	"Read(./.env)",
	"Read(./.env.*)",
	"Read(**/.env)",
	"Read(**/.env.*)",
	"Read(**/*.pem)",
	"Read(**/*.key)",
	"Read(**/*secret*)",
	"Read(~/.ssh/**)",
	"Read(~/.aws/**)",
	"Read(~/.gnupg/**)",
	"Read(~/.kube/**)",
}

var managedSensitiveFileDenySet = func() map[string]bool {
	m := make(map[string]bool, len(ManagedSensitiveFileDenyRules))
	for _, r := range ManagedSensitiveFileDenyRules {
		m[r] = true
	}
	return m
}()

// PrivacySwitchState summarizes the desired state of all Claude Code privacy controls.
type PrivacySwitchState struct {
	DisableTelemetry           bool `json:"disable_telemetry"`
	DisableErrorReporting      bool `json:"disable_error_reporting"`
	DisableFeedbackSurvey      bool `json:"disable_feedback_survey"`
	DisableFeedbackCommand     bool `json:"disable_feedback_command"`
	DisableBugCommand          bool `json:"disable_bug_command"`
	DisableAutoupdater         bool `json:"disable_autoupdater"`
	DisableNonessentialTraffic bool `json:"disable_nonessential_traffic"`
	StripHostFingerprints      bool `json:"strip_host_fingerprints"`
	DenySensitiveFiles         bool `json:"deny_sensitive_files"`
}

// ProfilePrivacyStatus reports the settings.json sync state for an isolated profile or host config.
type ProfilePrivacyStatus struct {
	Profile              string   `json:"profile"`
	SettingsPath         string   `json:"settings_path"`
	Exists               bool     `json:"exists"`
	Synced               bool     `json:"synced"`
	Updated              bool     `json:"updated,omitempty"`
	EnabledKeys          []string `json:"enabled_keys,omitempty"`
	DenyRulesCount       int      `json:"deny_rules_count"`
	SensitiveFilesDenied bool     `json:"sensitive_files_denied"`
	Error                string   `json:"error,omitempty"`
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
		DisableBugCommand:          p.ShouldDisableBugCommand(),
		DisableAutoupdater:         p.DisableAutoupdater,
		DisableNonessentialTraffic: p.DisableNonessentialTraffic,
		StripHostFingerprints:      p.ShouldStripHostFingerprints(),
		DenySensitiveFiles:         p.ShouldDenySensitiveFiles(),
	}
}

func desiredPrivacyEnvMap(state PrivacySwitchState) map[string]bool {
	return map[string]bool{
		"DISABLE_TELEMETRY":                        state.DisableTelemetry,
		"DO_NOT_TRACK":                             state.DisableTelemetry,
		"DISABLE_ERROR_REPORTING":                  state.DisableErrorReporting,
		"CLAUDE_CODE_DISABLE_FEEDBACK_SURVEY":      state.DisableFeedbackSurvey,
		"DISABLE_FEEDBACK_COMMAND":                 state.DisableFeedbackCommand,
		"DISABLE_BUG_COMMAND":                      state.DisableBugCommand,
		"DISABLE_AUTOUPDATER":                      state.DisableAutoupdater,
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
	case "DISABLE_TELEMETRY", "DISABLE_ERROR_REPORTING", "DISABLE_BUG_COMMAND", "DISABLE_AUTOUPDATER", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC":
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
	if permRaw, exists := doc["permissions"]; exists && permRaw != nil {
		perms, ok := permRaw.(map[string]any)
		if !ok {
			return nil, true, fmt.Errorf("settings.json 的 permissions 字段不是对象，已保留原文件未覆盖")
		}
		if _, err := parseDenyRules(perms["deny"]); err != nil {
			return nil, true, fmt.Errorf("settings.json 的 permissions.deny 字段无效，已保留原文件未覆盖: %w", err)
		}
	}
	return doc, true, nil
}

func parseDenyRules(raw any) ([]string, error) {
	if raw == nil {
		return nil, nil
	}
	switch v := raw.(type) {
	case []string:
		return append([]string(nil), v...), nil
	case []any:
		out := make([]string, 0, len(v))
		for i, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("第 %d 项不是字符串", i+1)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("不是数组")
	}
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

// ApplyClaudeCodePrivacyToDoc mutates doc in place to match PeaceClaude's managed env switches
// and managed permissions.deny rules while preserving all user-defined fields, env entries, and rules.
// Enabled env switches are written as "1"; disabled switches are DELETED (never "0").
func ApplyClaudeCodePrivacyToDoc(cfg *config.Config, doc map[string]any) (changed bool, enabledKeys []string, denyCount int, err error) {
	if cfg == nil {
		cfg = config.Default()
	}
	if doc == nil {
		return false, nil, 0, fmt.Errorf("settings document is nil")
	}
	desired := DesiredPrivacyState(cfg)
	wantMap := desiredPrivacyEnvMap(desired)

	envMap := map[string]any{}
	if rawEnv, exists := doc["env"]; exists && rawEnv != nil {
		parsed, ok := rawEnv.(map[string]any)
		if !ok {
			return false, nil, 0, fmt.Errorf("env 字段不是对象")
		}
		for k, v := range parsed {
			envMap[k] = v
		}
	}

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
			enabledKeys = append(enabledKeys, k)
		} else if hasKey || curOn {
			// CRITICAL: delete key rather than writing "0" because Claude Code treats any non-empty value as ON.
			delete(envMap, k)
			changed = true
		}
	}
	if len(envMap) > 0 {
		doc["env"] = envMap
	} else if _, hadEnv := doc["env"]; hadEnv {
		delete(doc, "env")
	}

	perms := map[string]any{}
	hadPerms := false
	if rawPerms, exists := doc["permissions"]; exists && rawPerms != nil {
		parsed, ok := rawPerms.(map[string]any)
		if !ok {
			return false, nil, 0, fmt.Errorf("permissions 字段不是对象")
		}
		hadPerms = true
		for k, v := range parsed {
			perms[k] = v
		}
	}

	curDeny, err := parseDenyRules(perms["deny"])
	if err != nil {
		return false, nil, 0, fmt.Errorf("permissions.deny %w", err)
	}

	nextDeny := make([]string, 0, len(curDeny)+len(ManagedSensitiveFileDenyRules))
	seen := make(map[string]bool, len(curDeny)+len(ManagedSensitiveFileDenyRules))
	if desired.DenySensitiveFiles {
		for _, r := range curDeny {
			nextDeny = append(nextDeny, r)
			seen[r] = true
		}
		for _, r := range ManagedSensitiveFileDenyRules {
			if !seen[r] {
				nextDeny = append(nextDeny, r)
				seen[r] = true
				changed = true
			}
		}
	} else {
		for _, r := range curDeny {
			if managedSensitiveFileDenySet[r] {
				changed = true
				continue
			}
			nextDeny = append(nextDeny, r)
			seen[r] = true
		}
	}

	for _, r := range ManagedSensitiveFileDenyRules {
		if seen[r] {
			denyCount++
		}
	}

	if len(nextDeny) > 0 {
		if desired.DenySensitiveFiles || len(nextDeny) != len(curDeny) || perms["deny"] != nil {
			outAny := make([]any, len(nextDeny))
			for i, r := range nextDeny {
				outAny[i] = r
			}
			perms["deny"] = outAny
		}
		doc["permissions"] = perms
	} else {
		delete(perms, "deny")
		if len(perms) > 0 {
			doc["permissions"] = perms
		} else if hadPerms {
			delete(doc, "permissions")
		}
	}

	return changed, enabledKeys, denyCount, nil
}

func countActualPrivacyState(doc map[string]any) (enabledKeys []string, denyCount int) {
	if doc == nil {
		return nil, 0
	}
	if envMap, ok := doc["env"].(map[string]any); ok {
		for _, k := range ClaudeCodePrivacyEnvKeys {
			if raw, exists := envMap[k]; exists && raw != nil && isTruthyEnvValue(k, fmt.Sprint(raw)) {
				enabledKeys = append(enabledKeys, k)
			}
		}
	}
	if perms, ok := doc["permissions"].(map[string]any); ok {
		if denyRules, err := parseDenyRules(perms["deny"]); err == nil {
			seen := make(map[string]bool, len(denyRules))
			for _, r := range denyRules {
				seen[r] = true
			}
			for _, r := range ManagedSensitiveFileDenyRules {
				if seen[r] {
					denyCount++
				}
			}
		}
	}
	return enabledKeys, denyCount
}

func syncSingleSettingsFile(cfg *config.Config, label, settingsPath string, write bool) ProfilePrivacyStatus {
	st := ProfilePrivacyStatus{
		Profile:      label,
		SettingsPath: settingsPath,
	}
	doc, exists, rerr := readSettingsObject(settingsPath)
	st.Exists = exists
	if rerr != nil {
		st.Error = rerr.Error()
		return st
	}
	// Capture actual on-disk state BEFORE mutating doc so read-only inspections never report desired state as applied.
	beforeKeys, beforeDeny := countActualPrivacyState(doc)
	changed, afterKeys, afterDeny, aerr := ApplyClaudeCodePrivacyToDoc(cfg, doc)
	if aerr != nil {
		st.Error = aerr.Error()
		return st
	}

	if write && changed {
		if werr := writeSettingsObjectAtomic(settingsPath, doc); werr != nil {
			st.Error = werr.Error()
			st.EnabledKeys = beforeKeys
			st.DenyRulesCount = beforeDeny
			st.SensitiveFilesDenied = beforeDeny == len(ManagedSensitiveFileDenyRules)
			return st
		}
		st.Exists = true
		st.Updated = true
		st.Synced = true
		st.EnabledKeys = afterKeys
		st.DenyRulesCount = afterDeny
		st.SensitiveFilesDenied = afterDeny == len(ManagedSensitiveFileDenyRules)
		return st
	}
	st.Synced = !changed
	st.EnabledKeys = beforeKeys
	st.DenyRulesCount = beforeDeny
	st.SensitiveFilesDenied = beforeDeny == len(ManagedSensitiveFileDenyRules)
	return st
}

// InspectClaudeCodePrivacySettings inspects every isolated profile's settings.json without modifying files.
func InspectClaudeCodePrivacySettings(cfg *config.Config) PrivacySyncReport {
	return syncClaudeCodePrivacySettings(cfg, false)
}

// ApplyClaudeCodePrivacySettings atomically updates managed privacy keys and permissions.deny rules
// across all isolated profiles' settings.json files. Enabled switches are written as "1";
// disabled switches are DELETED (never "0").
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
	rep := PrivacySyncReport{Desired: DesiredPrivacyState(cfg)}
	profs, err := List(cfg)
	if err != nil || len(profs) == 0 {
		return rep
	}
	for _, p := range profs {
		settingsPath := filepath.Join(p.CLIConfigDir, "settings.json")
		st := syncSingleSettingsFile(cfg, p.Name, settingsPath, write)
		if st.Error != "" {
			rep.Errors++
		} else {
			if st.Updated {
				rep.Updated++
			}
			if st.Synced {
				rep.Synced++
			}
		}
		rep.Profiles = append(rep.Profiles, st)
	}
	return rep
}

// DefaultHostClaudeSettingsPath returns the default user-level Claude Code settings path (~/.claude/settings.json).
func DefaultHostClaudeSettingsPath() string {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return ""
	}
	return filepath.Join(home, ".claude", "settings.json")
}

// InspectHostClaudePrivacySettings checks host ~/.claude/settings.json read-only against cfg.
func InspectHostClaudePrivacySettings(cfg *config.Config, path string) ProfilePrivacyStatus {
	if cfg == nil {
		cfg = config.Default()
	}
	if strings.TrimSpace(path) == "" {
		path = DefaultHostClaudeSettingsPath()
	}
	if path == "" {
		return ProfilePrivacyStatus{Profile: "host", Error: "无法确定用户主目录"}
	}
	return syncSingleSettingsFile(cfg, "host", path, false)
}

// ApplyHostClaudePrivacySettings explicitly applies only PeaceClaude's managed privacy env keys
// and permissions.deny rules to host ~/.claude/settings.json, preserving proxies, defaultMode, and user rules.
func ApplyHostClaudePrivacySettings(cfg *config.Config, path string) (ProfilePrivacyStatus, error) {
	if cfg == nil {
		cfg = config.Default()
	}
	if strings.TrimSpace(path) == "" {
		path = DefaultHostClaudeSettingsPath()
	}
	if path == "" {
		st := ProfilePrivacyStatus{Profile: "host", Error: "无法确定用户主目录"}
		return st, fmt.Errorf("%s", st.Error)
	}
	st := syncSingleSettingsFile(cfg, "host", path, true)
	if st.Error != "" {
		return st, fmt.Errorf("%s", st.Error)
	}
	return st, nil
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// BuildDockerIsolationCommand renders a copy-pasteable Docker command that mounts only the target
// project directory and the isolated profile's claude-config (never $HOME or docker.sock), routing
// traffic through PeaceClaude's local gateway on host.docker.internal.
func BuildDockerIsolationCommand(cfg *config.Config, prof *Profile, workDir string) string {
	if cfg == nil {
		cfg = config.Default()
	}
	cliDir := ""
	tz := cfg.Identity.Timezone
	if prof != nil {
		cliDir = prof.CLIConfigDir
		if prof.Timezone != "" {
			tz = prof.Timezone
		}
	}
	if cliDir == "" {
		active := cfg.ActiveProfile
		if active == "" {
			active = "default"
		}
		cliDir = filepath.Join(config.ProfilesDir(), active, "claude-config")
	}
	if tz == "" {
		tz = "America/New_York"
	}
	locale := cfg.Identity.Locale
	if locale == "" {
		locale = "en_US.UTF-8"
	}
	mountWork := `"$PWD":/workspace`
	if trimmed := strings.TrimSpace(workDir); trimmed != "" {
		mountWork = shellSingleQuote(trimmed) + ":/workspace"
	}
	httpProxy := fmt.Sprintf("http://host.docker.internal:%d", cfg.Listen.HTTPPort)
	socksProxy := fmt.Sprintf("socks5h://host.docker.internal:%d", cfg.Listen.SOCKS5Port)

	lines := []string{
		"docker run --rm -it \\",
		"  --add-host=host.docker.internal:host-gateway \\",
		"  -v " + mountWork + " \\",
		"  -v " + shellSingleQuote(cliDir) + ":/home/node/.claude \\",
		"  -w /workspace \\",
		"  -e HOME=/home/node \\",
		"  -e HTTP_PROXY=" + httpProxy + " \\",
		"  -e HTTPS_PROXY=" + httpProxy + " \\",
		"  -e ALL_PROXY=" + socksProxy + " \\",
		"  -e NO_PROXY=127.0.0.1,localhost,host.docker.internal \\",
		"  -e TZ=" + tz + " \\",
		"  -e LANG=" + locale + " \\",
	}
	for _, key := range EnabledPrivacyEnvKeys(cfg) {
		lines = append(lines, fmt.Sprintf("  -e %s=1 \\", key))
	}
	lines = append(lines, `  node:22-bookworm sh -lc "npm i -g @anthropic-ai/claude-code >/dev/null && claude"`)
	return strings.Join(lines, "\n")
}
