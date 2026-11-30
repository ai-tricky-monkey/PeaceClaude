// Package integrations implements PeaceGate's one-click workbench integrations:
// Orca, T3 Code and the host-wide Claude Code CLI launcher. Every write is backed up,
// verified by reading back, and reversible via Rollback.
package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

type ClientID string

const (
	ClientOrca      ClientID = "orca"
	ClientT3Code    ClientID = "t3code"
	ClientClaudeCLI ClientID = "claude_cli"
)

// AllClients is the stable display / processing order.
var AllClients = []ClientID{ClientClaudeCLI, ClientOrca, ClientT3Code}

// AllProviders are the AI agents that can be wired into a workbench.
var AllProviders = []string{"claude", "antigravity", "cursor", "codex"}

func ParseClient(s string) (ClientID, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, "-", "_"))) {
	case "orca":
		return ClientOrca, true
	case "t3code", "t3_code", "t3":
		return ClientT3Code, true
	case "claude_cli", "claudecli", "claude":
		return ClientClaudeCLI, true
	}
	return "", false
}

// EnvOptions makes every filesystem / process dependency injectable for sandboxed tests.
type EnvOptions struct {
	HomeDir            string
	OrcaDBPath         string
	OrcaAppPath        string
	T3HomeDir          string
	T3AppPaths         []string
	ClaudeBinPath      string
	ZshrcPath          string
	CACDir             string
	PeaceBinPath       string
	SQLiteBin          string
	SkipProcessControl bool
}

func (o EnvOptions) Resolved() EnvOptions {
	if o.HomeDir == "" {
		o.HomeDir, _ = os.UserHomeDir()
	}
	if o.OrcaDBPath == "" {
		o.OrcaDBPath = filepath.Join(o.HomeDir, "Library", "Application Support", "orca", "profiles", "local-default", "profile-state.db")
	}
	if o.OrcaAppPath == "" {
		o.OrcaAppPath = "/Applications/Orca.app"
	}
	if o.T3HomeDir == "" {
		o.T3HomeDir = filepath.Join(o.HomeDir, ".t3")
	}
	if len(o.T3AppPaths) == 0 {
		o.T3AppPaths = []string{"/Applications/T3 Code (Beta).app", "/Applications/T3 Code.app"}
	}
	if o.ClaudeBinPath == "" {
		o.ClaudeBinPath = filepath.Join(o.HomeDir, ".local", "bin", "claude")
	}
	if o.ZshrcPath == "" {
		o.ZshrcPath = filepath.Join(o.HomeDir, ".zshrc")
	}
	if o.CACDir == "" {
		o.CACDir = filepath.Join(o.HomeDir, ".cac")
	}
	if o.PeaceBinPath == "" {
		gate := filepath.Join(o.HomeDir, ".local", "bin", "peacegate")
		if _, err := os.Stat(gate); err == nil {
			o.PeaceBinPath = gate
		} else {
			o.PeaceBinPath = filepath.Join(o.HomeDir, ".local", "bin", "peaceclaude")
		}
	}
	if o.SQLiteBin == "" {
		const sysSQLite = "/usr/bin/sqlite3"
		if fi, err := os.Stat(sysSQLite); err == nil && !fi.IsDir() && fi.Mode().Perm()&0o111 != 0 {
			o.SQLiteBin = sysSQLite
		} else {
			o.SQLiteBin = "sqlite3"
		}
	}
	return o
}

type CacheSummary struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Auth    string `json:"auth"`
	Models  int    `json:"models"`
	Message string `json:"message,omitempty"`
}

// ClientStatus is the read-only detection result for one client.
type ClientStatus struct {
	ID                ClientID       `json:"id"`
	Name              string         `json:"name"`
	Installed         bool           `json:"installed"`
	Running           bool           `json:"running"`
	Integrated        bool           `json:"integrated"`
	InSync            bool           `json:"in_sync"`
	Status            string         `json:"status"` // not_installed | not_integrated | integrated | out_of_sync | error
	Providers         []string       `json:"providers"`
	BoundProfile      string         `json:"bound_profile,omitempty"`
	CodexBoundProfile string         `json:"codex_bound_profile,omitempty"`
	CLIAuthChecked    bool           `json:"cli_auth_checked,omitempty"`
	CLIAuthLoggedIn   bool           `json:"cli_auth_logged_in,omitempty"`
	CLIAuthProfile    string         `json:"cli_auth_profile,omitempty"`
	CLIAuthCommand    string         `json:"cli_auth_command,omitempty"`
	CLIAuthHint       string         `json:"cli_auth_hint,omitempty"`
	Summary           string         `json:"summary"`
	Issues            []string       `json:"issues,omitempty"`
	LastBackup        string         `json:"last_backup,omitempty"`
	Caches            []CacheSummary `json:"caches,omitempty"`
}

type ApplyOptions struct {
	Providers  []string `json:"providers"`
	RestartApp bool     `json:"restart_app"`
	Timezone   string   `json:"timezone,omitempty"`
}

type ApplyResult struct {
	Client       ClientID `json:"client"`
	OK           bool     `json:"ok"`
	Changed      bool     `json:"changed"`
	BackupDir    string   `json:"backup_dir,omitempty"`
	Message      string   `json:"message"`
	NeedsRestart bool     `json:"needs_restart,omitempty"`
	Restarted    bool     `json:"restarted,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
}

type EnvVar struct {
	Name  string
	Value string
}

// RequiredPacksForProviders maps workbench providers to the provider packs they depend on.
func RequiredPacksForProviders(providers []string) []string {
	m := map[string]string{"claude": "claude", "codex": "openai", "antigravity": "antigravity", "cursor": "cursor"}
	seen := map[string]bool{}
	var out []string
	for _, p := range providers {
		if id, ok := m[strings.ToLower(strings.TrimSpace(p))]; ok && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func NormalizeProviders(in []string) ([]string, error) {
	if len(in) == 0 {
		return append([]string(nil), AllProviders...), nil
	}
	valid := map[string]bool{}
	for _, p := range AllProviders {
		valid[p] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, raw := range in {
		p := strings.ToLower(strings.TrimSpace(raw))
		if p == "gpt" || p == "openai" {
			p = "codex"
		}
		if !valid[p] {
			return nil, fmt.Errorf("未知 AI 提供方 %q（可选: %s）", raw, strings.Join(AllProviders, ", "))
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out, nil
}

func effectiveTZ(cfg *config.Config, override string) string {
	if t := strings.TrimSpace(override); t != "" {
		return t
	}
	if cfg != nil && strings.TrimSpace(cfg.Identity.Timezone) != "" {
		return strings.TrimSpace(cfg.Identity.Timezone)
	}
	return "America/Denver"
}

// BuildAgentEnv returns the ordered proxy / locale / telemetry environment injected into a workbench.
func BuildAgentEnv(cfg *config.Config, tz string, telemetryOff bool) []EnvVar {
	locale := "en_US.UTF-8"
	if cfg != nil && strings.TrimSpace(cfg.Identity.Locale) != "" {
		locale = strings.TrimSpace(cfg.Identity.Locale)
	}
	noProxy := profile.BuildNoProxy(cfg)
	httpURL, socksURL := cfg.HTTPProxyURL(), cfg.SOCKS5ProxyURL()
	out := []EnvVar{
		{"HTTP_PROXY", httpURL}, {"HTTPS_PROXY", httpURL}, {"ALL_PROXY", socksURL},
		{"http_proxy", httpURL}, {"https_proxy", httpURL}, {"all_proxy", socksURL},
		{"NO_PROXY", noProxy}, {"no_proxy", noProxy},
		{"TZ", tz}, {"LANG", locale}, {"LC_ALL", locale},
	}
	if telemetryOff {
		out = append(out, EnvVar{"DISABLE_TELEMETRY", "1"}, EnvVar{"DISABLE_ERROR_REPORTING", "1"})
	}
	return out
}

// providerEnv returns the environment for one provider (Cursor keeps its own telemetry untouched).
func providerEnv(cfg *config.Config, provider, tz string) []EnvVar {
	return BuildAgentEnv(cfg, tz, provider != "cursor")
}

// peaceAgentEnvKeys returns the exact set of environment variable names managed by PeaceGate for a provider.
func peaceAgentEnvKeys(provider string) map[string]bool {
	keys := map[string]bool{
		"HTTP_PROXY": true, "HTTPS_PROXY": true, "ALL_PROXY": true,
		"http_proxy": true, "https_proxy": true, "all_proxy": true,
		"NO_PROXY": true, "no_proxy": true,
		"TZ": true, "LANG": true, "LC_ALL": true,
	}
	if provider != "cursor" {
		keys["DISABLE_TELEMETRY"] = true
		keys["DISABLE_ERROR_REPORTING"] = true
	}
	return keys
}

// extractBoundProfile validates that dir is strictly <ProfilesDir>/<valid-profile>/claude-config
// and returns the bound profile name. Non-conforming or empty paths return ("", false).
func extractBoundProfile(dir string) (string, bool) {
	raw := strings.TrimSpace(dir)
	if raw == "" {
		return "", false
	}
	clean := filepath.Clean(raw)
	if !filepath.IsAbs(clean) {
		return "", false
	}
	profilesRoot := filepath.Clean(config.ProfilesDir())
	rel, err := filepath.Rel(profilesRoot, clean)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) != 2 || parts[1] != "claude-config" {
		return "", false
	}
	if err := profile.ValidateName(parts[0]); err != nil {
		return "", false
	}
	return parts[0], true
}

func isPeaceClaudeConfigDir(dir string) bool {
	_, ok := extractBoundProfile(dir)
	return ok
}

func isPeaceProxyEnvMap(pe map[string]any, cfg *config.Config) bool {
	if len(pe) == 0 {
		return false
	}
	if isPeaceClaudeConfigDir(strVal(pe["CLAUDE_CONFIG_DIR"])) {
		return true
	}
	for k := range pe {
		if strings.HasPrefix(k, "PEACECLAUDE_") || strings.HasPrefix(k, "PEACEGATE_") {
			return true
		}
	}
	hp := strVal(pe["HTTP_PROXY"])
	if hp == "" {
		return false
	}
	if cfg != nil && hp == cfg.HTTPProxyURL() {
		ap := strVal(pe["ALL_PROXY"])
		if ap == "" || ap == cfg.SOCKS5ProxyURL() {
			return true
		}
	}
	// Fallback fingerprint for default PeaceGate ports (18897/18898) only when full
	// PeaceGate env signature is present (never matches arbitrary 127.0.0.1:7890 proxies).
	if hp == "http://127.0.0.1:18897" &&
		strVal(pe["HTTPS_PROXY"]) == "http://127.0.0.1:18897" &&
		strVal(pe["ALL_PROXY"]) == "socks5h://127.0.0.1:18898" &&
		strVal(pe["http_proxy"]) == hp &&
		strVal(pe["all_proxy"]) == "socks5h://127.0.0.1:18898" &&
		strings.Contains(strVal(pe["NO_PROXY"]), "127.0.0.1,localhost,::1,.local") &&
		strings.TrimSpace(strVal(pe["TZ"])) != "" &&
		strings.TrimSpace(strVal(pe["LANG"])) != "" {
		return true
	}
	return false
}

func isProviderPartiallyWired(provider string, pe map[string]any, cfg *config.Config) bool {
	if len(pe) == 0 {
		return false
	}
	if cfg != nil {
		wantHTTP := cfg.HTTPProxyURL()
		wantSOCKS := cfg.SOCKS5ProxyURL()
		if strVal(pe["HTTP_PROXY"]) == wantHTTP ||
			strVal(pe["HTTPS_PROXY"]) == wantHTTP ||
			strVal(pe["ALL_PROXY"]) == wantSOCKS {
			return true
		}
	}
	if provider == "claude" && isPeaceClaudeConfigDir(strVal(pe["CLAUDE_CONFIG_DIR"])) {
		return true
	}
	if provider == "codex" {
		if _, managed := extractBoundCodexProfile(strVal(pe["CODEX_HOME"])); managed {
			return true
		}
	}
	return isPeaceProxyEnvMap(pe, cfg)
}

func checkProviderEnvIssues(provider string, pe map[string]any, cfg *config.Config) []string {
	var issues []string
	wantHTTP := cfg.HTTPProxyURL()
	wantSOCKS := cfg.SOCKS5ProxyURL()
	wantNoProxy := profile.BuildNoProxy(cfg)

	if strVal(pe["HTTP_PROXY"]) != wantHTTP {
		issues = append(issues, fmt.Sprintf("%s 缺少或未对齐 HTTP_PROXY", provider))
	}
	if strVal(pe["HTTPS_PROXY"]) != wantHTTP {
		issues = append(issues, fmt.Sprintf("%s 缺少或未对齐 HTTPS_PROXY", provider))
	}
	if strVal(pe["ALL_PROXY"]) != wantSOCKS {
		issues = append(issues, fmt.Sprintf("%s 缺少或未对齐 ALL_PROXY", provider))
	}
	if strVal(pe["NO_PROXY"]) != wantNoProxy {
		issues = append(issues, fmt.Sprintf("%s 缺少或未对齐 NO_PROXY", provider))
	}
	if strings.TrimSpace(strVal(pe["TZ"])) == "" {
		issues = append(issues, fmt.Sprintf("%s 缺少 TZ 时区隔离", provider))
	}
	return issues
}

func ClaudeConfigDir(cfg *config.Config) string {
	name := "default"
	if cfg != nil && strings.TrimSpace(cfg.ActiveProfile) != "" {
		name = cfg.ActiveProfile
	}
	return filepath.Join(profile.Dir(name), "claude-config")
}

// codexManagedHome returns the active isolated Codex profile name and directory when
// a non-default isolated Codex profile is selected; empty dir means native ~/.codex.
func codexManagedHome(cfg *config.Config) (profileName, dir string) {
	if cfg != nil && len(cfg.ActiveProductProfiles) > 0 {
		name := strings.TrimSpace(cfg.ActiveProductProfiles["codex"])
		if name != "" && !strings.EqualFold(name, "default") && profile.ValidateName(name) == nil {
			return name, filepath.Join(config.ProductProfilesDir(), "codex", name)
		}
	}
	return "default", ""
}

// extractBoundCodexProfile validates whether dir lives strictly under
// <ProductProfilesDir>/codex/<valid-profile>.
func extractBoundCodexProfile(dir string) (string, bool) {
	raw := strings.TrimSpace(dir)
	if raw == "" {
		return "", false
	}
	clean := filepath.Clean(raw)
	if !filepath.IsAbs(clean) {
		return "", false
	}
	codexRoot := filepath.Clean(filepath.Join(config.ProductProfilesDir(), "codex"))
	rel, err := filepath.Rel(codexRoot, clean)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || strings.ContainsRune(rel, filepath.Separator) {
		return "", false
	}
	if strings.EqualFold(rel, "default") || profile.ValidateName(rel) != nil {
		return "", false
	}
	return rel, true
}

func enrichClaudeCLIAuth(st *ClientStatus, cfg *config.Config) {
	if st == nil || !st.Integrated || !slices.Contains(st.Providers, "claude") {
		return
	}
	prof := strings.TrimSpace(st.BoundProfile)
	if prof == "" && cfg != nil {
		prof = strings.TrimSpace(cfg.ActiveProfile)
	}
	if prof == "" {
		prof = "default"
	}
	cliDir := filepath.Join(profile.Dir(prof), "claude-config")
	token, _ := profile.LookupOAuthAccessToken(cliDir)
	st.CLIAuthChecked = true
	st.CLIAuthProfile = prof
	st.CLIAuthLoggedIn = strings.TrimSpace(token) != ""
	if !st.CLIAuthLoggedIn {
		cmd := "peaceclaude cli auth login"
		if cfg == nil || prof != strings.TrimSpace(cfg.ActiveProfile) {
			cmd = "peaceclaude cli --profile " + prof + " auth login"
		}
		st.CLIAuthCommand = cmd
		st.CLIAuthHint = fmt.Sprintf("当前绑定档案 @%s 的 Claude Code CLI 尚未登录（Desktop 登录态与 CLI 登录态相互独立；为防跨号串凭据，PeaceClaude 不会自动复用 ~/.claude）。请在终端执行 %s 完成登录。", prof, cmd)
	}
}

func deepCloneMap(m map[string]any) (map[string]any, error) {
	raw, err := encodeJSON(m, false)
	if err != nil {
		return nil, err
	}
	return decodeJSONMap(raw)
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	am := make(map[string]bool, len(a))
	for _, x := range a {
		am[x] = true
	}
	for _, y := range b {
		if !am[y] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- backups

func integrationsBackupRoot() string {
	return filepath.Join(config.BackupsDir(), "integrations")
}

func newBackupDir(client ClientID, baseline bool) (string, error) {
	ts := time.Now().UTC().Format("20060102-150405.000000")
	dir := filepath.Join(integrationsBackupRoot(), fmt.Sprintf("%s-%s", client, ts))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if baseline {
		_ = os.WriteFile(filepath.Join(dir, "BASELINE"), []byte("pre-integration state\n"), 0o600)
	}
	return dir, nil
}

func listBackups(client ClientID) []string {
	entries, err := os.ReadDir(integrationsBackupRoot())
	if err != nil {
		return nil
	}
	var out []string
	prefix := string(client) + "-"
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), prefix) {
			out = append(out, filepath.Join(integrationsBackupRoot(), e.Name()))
		}
	}
	sort.Strings(out)
	return out
}

// LatestBackupDir returns the newest backup of the client (empty when none).
func LatestBackupDir(client ClientID) string {
	b := listBackups(client)
	if len(b) == 0 {
		return ""
	}
	return b[len(b)-1]
}

// rollbackBackupDir prefers the newest pre-integration baseline, falling back to the newest backup.
func rollbackBackupDir(client ClientID) string {
	b := listBackups(client)
	for i := len(b) - 1; i >= 0; i-- {
		if _, err := os.Stat(filepath.Join(b[i], "BASELINE")); err == nil {
			return b[i]
		}
	}
	if len(b) > 0 {
		return b[len(b)-1]
	}
	return ""
}

// ---------------------------------------------------------------- file helpers

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func atomicWrite(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".peacegate.tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func decodeJSONMap(raw []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, fmt.Errorf("JSON 根值必须是对象，不能为 null")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("JSON 末尾存在多余数据")
		}
		return nil, fmt.Errorf("JSON 末尾存在非法数据: %w", err)
	}
	return m, nil
}

func encodeJSON(v any, indent bool) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok && m != nil {
		return m
	}
	return map[string]any{}
}

func strVal(v any) string {
	s, _ := v.(string)
	return s
}

func envToMap(env []EnvVar) map[string]any {
	m := make(map[string]any, len(env))
	for _, e := range env {
		m[e.Name] = e.Value
	}
	return m
}

// ---------------------------------------------------------------- process control

func runCmd(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if err != nil {
		return out.String(), fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

func appRunning(o EnvOptions, appPath string) bool {
	if o.SkipProcessControl || appPath == "" {
		return false
	}
	err := exec.Command("pgrep", "-f", regexp.QuoteMeta(appPath)+"/Contents/MacOS/").Run()
	return err == nil
}

func anyAppRunning(o EnvOptions, paths []string) (string, bool) {
	for _, p := range paths {
		if fileExists(p) && appRunning(o, p) {
			return p, true
		}
	}
	return "", false
}

func quitApp(o EnvOptions, appPath string) error {
	if o.SkipProcessControl || !appRunning(o, appPath) {
		return nil
	}
	name := strings.TrimSuffix(filepath.Base(appPath), ".app")
	_, _ = runCmd(8*time.Second, "osascript", "-e", fmt.Sprintf(`tell application %q to quit`, name))
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if !appRunning(o, appPath) {
			return nil
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("%s 未能在 10 秒内优雅退出，请手动保存并退出后重试（不会强制结束进程）", name)
}

func openApp(o EnvOptions, appPath string) {
	if o.SkipProcessControl {
		return
	}
	_, _ = runCmd(8*time.Second, "open", appPath)
}

// sandboxGuard refuses to rewrite real workbenches when the PeaceGate data dir lives outside the
// user's home (tests, scratch HOME overrides): a sandboxed daemon must never touch real Orca / T3 Code.
func sandboxGuard(o EnvOptions) error {
	if os.Getenv("PEACEGATE_ALLOW_FOREIGN_HOME") == "1" {
		return nil
	}
	rel, err := filepath.Rel(o.HomeDir, config.BaseDir())
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("PeaceClaude 数据目录 %s 不在用户主目录 %s 内，出于安全拒绝改写 Orca / T3 Code / claude 命令（沙盒或非标准 HOME；确需执行请设置 PEACEGATE_ALLOW_FOREIGN_HOME=1）", config.BaseDir(), o.HomeDir)
	}
	return nil
}
