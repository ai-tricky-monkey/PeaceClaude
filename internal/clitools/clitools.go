// Package clitools detects local Claude Code CLI, Codex CLI, and Gemini CLI
// versions, checks upstream latest releases, and runs safe parameterised upgrades.
package clitools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type ToolID string

const (
	ToolClaudeDesktop ToolID = "claude-desktop"
	ToolClaude        ToolID = "claude"
	ToolCodex         ToolID = "codex"
	ToolGemini        ToolID = "gemini"
)

// AllTools is the stable display and check order.
var AllTools = []ToolID{ToolClaudeDesktop, ToolClaude, ToolCodex, ToolGemini}

type InstallMethod string

const (
	MethodNative    InstallMethod = "native"
	MethodNPM       InstallMethod = "npm"
	MethodHomebrew  InstallMethod = "homebrew"
	MethodAppBundle InstallMethod = "app_bundle"
	MethodUnknown   InstallMethod = "unknown"
	MethodNone      InstallMethod = "none"
)

const (
	DefaultClaudeLatestURL          = "https://storage.googleapis.com/claude-code-dist-86c565f3-f756-42ad-8dfa-d59b1c096819/claude-code-releases/latest"
	DefaultClaudeDesktopReleasesURL = "https://downloads.claude.ai/releases/darwin/universal/RELEASES.json"
	DefaultHomebrewAPIBaseURL       = "https://formulae.brew.sh/api"
	DefaultNPMRegistryURL           = "https://registry.npmjs.org"
	defaultVersionTimeout           = 6 * time.Second
	defaultHTTPTimeout              = 8 * time.Second
	defaultUpgradeTimeout           = 4 * time.Minute
	defaultDesktopUpgradeTimeout    = 12 * time.Minute
	maxRemoteResponseBytes          = 256 * 1024
	maxShellWrapperReadSize         = 64 * 1024
)

type toolSpec struct {
	ID             ToolID
	Name           string
	Command        string
	PackageName    string
	RejectPackages []string
	BrewName       string
}

var toolSpecs = map[ToolID]toolSpec{
	ToolClaudeDesktop: {
		ID:          ToolClaudeDesktop,
		Name:        "Claude Desktop",
		Command:     "Claude.app",
		PackageName: "com.anthropic.claudefordesktop",
	},
	ToolClaude: {
		ID:          ToolClaude,
		Name:        "Claude Code CLI",
		Command:     "claude",
		PackageName: "@anthropic-ai/claude-code",
		BrewName:    "claude-code",
	},
	ToolCodex: {
		ID:             ToolCodex,
		Name:           "Codex CLI",
		Command:        "codex",
		PackageName:    "@openai/codex",
		RejectPackages: []string{"codex-cli"},
		BrewName:       "codex",
	},
	ToolGemini: {
		ID:          ToolGemini,
		Name:        "Gemini CLI",
		Command:     "gemini",
		PackageName: "@google/gemini-cli",
		BrewName:    "gemini-cli",
	},
}

// ParseToolID parses aliases for claude-desktop, claude, codex, and gemini.
func ParseToolID(raw string) (ToolID, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))) {
	case "claude-desktop", "desktop", "claude-app":
		return ToolClaudeDesktop, true
	case "claude", "claude-cli", "claude-code":
		return ToolClaude, true
	case "codex", "codex-cli", "openai-codex":
		return ToolCodex, true
	case "gemini", "gemini-cli", "google-gemini":
		return ToolGemini, true
	default:
		return "", false
	}
}

// EnvOptions makes binary paths, PATH, proxy, and registry endpoints injectable for tests.
type EnvOptions struct {
	HomeDir             string
	PathEnv             string
	ExtraBinDirs        []string
	ClaudeCLIPath            string
	ClaudeBinPath            string
	ClaudeDesktopAppPath     string
	ClaudeDesktopReleasesURL string
	DesktopUpgradeTimeout    time.Duration
	SkipCodesignVerify       bool
	HTTPProxyURL             string
	NPMRegistryOverride string
	ClaudeLatestURL     string
	HomebrewAPIBaseURL  string
	FallbackRegistryURL string
	HTTPClient          *http.Client
	VersionTimeout      time.Duration
	UpgradeTimeout      time.Duration
}

func (o EnvOptions) Resolved() EnvOptions {
	if o.HomeDir == "" {
		o.HomeDir, _ = os.UserHomeDir()
	}
	if o.PathEnv == "" {
		o.PathEnv = os.Getenv("PATH")
	}
	if o.ClaudeBinPath == "" && o.HomeDir != "" {
		o.ClaudeBinPath = filepath.Join(o.HomeDir, ".local", "bin", "claude")
	}
	if o.ClaudeLatestURL == "" {
		o.ClaudeLatestURL = DefaultClaudeLatestURL
	}
	if o.ClaudeDesktopReleasesURL == "" {
		o.ClaudeDesktopReleasesURL = DefaultClaudeDesktopReleasesURL
	}
	if o.HomebrewAPIBaseURL == "" {
		o.HomebrewAPIBaseURL = DefaultHomebrewAPIBaseURL
	}
	if o.FallbackRegistryURL == "" {
		o.FallbackRegistryURL = DefaultNPMRegistryURL
	}
	if o.VersionTimeout <= 0 {
		o.VersionTimeout = defaultVersionTimeout
	}
	if o.UpgradeTimeout <= 0 {
		o.UpgradeTimeout = defaultUpgradeTimeout
	}
	if o.DesktopUpgradeTimeout <= 0 {
		o.DesktopUpgradeTimeout = defaultDesktopUpgradeTimeout
	}
	return o
}

// ToolStatus describes the local installation and upstream update state of one CLI.
type ToolStatus struct {
	ID              ToolID        `json:"id"`
	Name            string        `json:"name"`
	Command         string        `json:"command"`
	PackageName     string        `json:"package_name"`
	Installed       bool          `json:"installed"`
	CurrentVersion  string        `json:"current_version,omitempty"`
	LatestVersion   string        `json:"latest_version,omitempty"`
	UpdateAvailable bool          `json:"update_available"`
	CanUpgrade      bool          `json:"can_upgrade"`
	Upgrading       bool          `json:"upgrading,omitempty"`
	ProgressText    string        `json:"progress_text,omitempty"`
	InstallMethod   InstallMethod `json:"install_method"`
	BinaryPath      string        `json:"binary_path,omitempty"`
	ResolvedPath    string        `json:"resolved_path,omitempty"`
	WrapperPath     string        `json:"wrapper_path,omitempty"`
	UpgradeCommand  string        `json:"upgrade_command,omitempty"`
	LatestSource    string        `json:"latest_source,omitempty"`
	CheckedAt       string        `json:"checked_at,omitempty"`
	CheckError      string        `json:"check_error,omitempty"`
	Note            string        `json:"note,omitempty"`

	npmBinPath  string
	registryURL string
	brewBinPath string
	brewIsCask  bool
}

// UpgradeResult records the outcome of upgrading a single CLI.
type UpgradeResult struct {
	ID              ToolID `json:"id"`
	Name            string `json:"name"`
	OK              bool   `json:"ok"`
	Upgraded        bool   `json:"upgraded"`
	FromVersion     string `json:"from_version,omitempty"`
	ToVersion       string `json:"to_version,omitempty"`
	Command         string `json:"command,omitempty"`
	Message         string `json:"message"`
	OutputTail      string `json:"output_tail,omitempty"`
	WrapperRestored bool   `json:"wrapper_restored,omitempty"`
	DurationMs      int64  `json:"duration_ms"`
}

// UpdateItem is the compact update item embedded into /api/status.
type UpdateItem struct {
	ID              ToolID `json:"id"`
	Name            string `json:"name"`
	Installed       bool   `json:"installed"`
	CurrentVersion  string `json:"current_version,omitempty"`
	LatestVersion   string `json:"latest_version,omitempty"`
	UpdateAvailable bool   `json:"update_available"`
	Upgrading       bool   `json:"upgrading,omitempty"`
	ProgressText    string `json:"progress_text,omitempty"`
}

// UpdateSummary is a fast non-blocking summary for dashboard banners and sidebar badges.
type UpdateSummary struct {
	AvailableCount int          `json:"available_count"`
	Checking       bool         `json:"checking"`
	CheckedAt      string       `json:"checked_at,omitempty"`
	Items          []UpdateItem `json:"items"`
}

var (
	shellAssignRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=(.+)$`)
	shellExecRe   = regexp.MustCompile(`\bexec\s+(?:-a\s+\S+\s+)?(.+)`)
)

func discoverBinDirs(o EnvOptions) []string {
	o = o.Resolved()
	var dirs []string
	seen := map[string]bool{}
	add := func(dir string) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			return
		}
		clean := filepath.Clean(dir)
		if seen[clean] {
			return
		}
		if fi, err := os.Stat(clean); err == nil && fi.IsDir() {
			seen[clean] = true
			dirs = append(dirs, clean)
		}
	}

	for _, d := range o.ExtraBinDirs {
		add(d)
	}
	if o.HomeDir != "" {
		add(filepath.Join(o.HomeDir, ".local", "bin"))
		add(filepath.Join(o.HomeDir, ".agents", "bin"))

		// Follow ~/.local/bin/{node,npm} symlinks so LaunchAgent finds nvm/asdf/custom Node bins.
		for _, tool := range []string{"node", "npm"} {
			linkPath := filepath.Join(o.HomeDir, ".local", "bin", tool)
			if resolved, err := filepath.EvalSymlinks(linkPath); err == nil {
				add(filepath.Dir(resolved))
			}
		}

		// nvm default alias + installed versions (descending semver).
		nvmRoot := filepath.Join(o.HomeDir, ".nvm")
		if rawAlias, err := os.ReadFile(filepath.Join(nvmRoot, "alias", "default")); err == nil {
			alias := strings.TrimSpace(string(rawAlias))
			if alias != "" {
				add(filepath.Join(nvmRoot, "versions", "node", alias, "bin"))
				add(filepath.Join(nvmRoot, "versions", "node", "v"+strings.TrimPrefix(alias, "v"), "bin"))
			}
		}
		if entries, err := os.ReadDir(filepath.Join(nvmRoot, "versions", "node")); err == nil {
			var nvmNames []string
			for _, e := range entries {
				if e.IsDir() {
					nvmNames = append(nvmNames, e.Name())
				}
			}
			sort.Slice(nvmNames, func(i, j int) bool {
				return CompareSemver(nvmNames[i], nvmNames[j]) > 0
			})
			for _, name := range nvmNames {
				add(filepath.Join(nvmRoot, "versions", "node", name, "bin"))
			}
		}

		add(filepath.Join(o.HomeDir, ".volta", "bin"))
		add(filepath.Join(o.HomeDir, ".fnm", "aliases", "default", "installation", "bin"))
		add(filepath.Join(o.HomeDir, ".local", "share", "mise", "shims"))
		add(filepath.Join(o.HomeDir, ".asdf", "shims"))
		add(filepath.Join(o.HomeDir, ".bun", "bin"))
	}

	add("/opt/homebrew/bin")
	add("/usr/local/bin")
	for _, d := range filepath.SplitList(o.PathEnv) {
		add(d)
	}
	return dirs
}

func isExecutableFile(p string) bool {
	if strings.TrimSpace(p) == "" {
		return false
	}
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && fi.Mode().Perm()&0o111 != 0
}

func isPeaceWrapperText(content string) bool {
	return strings.Contains(content, "PEACECLAUDE_ACTIVE") &&
		(strings.Contains(content, "PeaceGate") || strings.Contains(content, "PeaceClaude")) &&
		strings.Contains(content, "cli -- ")
}

func extractQuotedAssignment(content, varName string) string {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, varName+"=") {
			continue
		}
		v := strings.TrimSpace(strings.TrimPrefix(t, varName+"="))
		return unquoteShellValue(v)
	}
	return ""
}

func unquoteShellValue(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && strings.HasPrefix(v, "'") && strings.HasSuffix(v, "'") {
		return strings.ReplaceAll(v[1:len(v)-1], `'\''`, "'")
	}
	if len(v) >= 2 && strings.HasPrefix(v, `"`) && strings.HasSuffix(v, `"`) {
		return v[1 : len(v)-1]
	}
	return v
}

func readSmallTextFile(p string) (string, bool) {
	fi, err := os.Stat(p)
	if err != nil || fi.IsDir() || fi.Size() > maxShellWrapperReadSize {
		return "", false
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", false
	}
	for _, b := range raw {
		if b == 0 {
			return "", false
		}
	}
	return string(raw), true
}

// unwrapShellLauncher inspects an executable shell wrapper and returns the wrapped target path
// (plus whether the file is a PeaceGate Fail-Closed claude wrapper).
func unwrapShellLauncher(p string) (target string, isPeace bool) {
	content, ok := readSmallTextFile(p)
	if !ok {
		return "", false
	}
	if isPeaceWrapperText(content) {
		return extractQuotedAssignment(content, "_embedded_real"), true
	}
	if !strings.HasPrefix(content, "#!") {
		return "", false
	}
	vars := map[string]string{}
	var execTokens []string
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if m := shellAssignRe.FindStringSubmatch(line); len(m) == 3 {
			val := unquoteShellValue(m[2])
			if strings.HasPrefix(val, "/") {
				vars[m[1]] = val
			}
			continue
		}
		if m := shellExecRe.FindStringSubmatch(line); len(m) == 2 {
			first := firstShellWord(m[1])
			execTokens = append(execTokens, first)
		}
	}
	for _, key := range []string{"REAL_CODEX", "REAL_GEMINI", "REAL_CLAUDE", "REAL_BIN", "TARGET_BIN"} {
		if v := vars[key]; v != "" && filepath.Clean(v) != filepath.Clean(p) {
			return v, false
		}
	}
	for _, tok := range execTokens {
		if strings.HasPrefix(tok, "$") {
			name := strings.Trim(strings.TrimPrefix(tok, "$"), "{}")
			if v := vars[name]; v != "" && filepath.Clean(v) != filepath.Clean(p) {
				return v, false
			}
		} else if strings.HasPrefix(tok, "/") && filepath.Clean(tok) != filepath.Clean(p) {
			return tok, false
		}
	}
	return "", false
}

func firstShellWord(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	quote := byte(0)
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				return b.String()
			}
			b.WriteByte(c)
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == ' ' || c == '\t' {
			break
		}
		b.WriteByte(c)
	}
	return b.String()
}

type pkgJSON struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func readPackageJSON(path string) (pkgJSON, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return pkgJSON{}, false
	}
	var pj pkgJSON
	if err := json.Unmarshal(raw, &pj); err != nil {
		return pkgJSON{}, false
	}
	return pj, strings.TrimSpace(pj.Name) != ""
}

func findPackageJSONForResolved(resolvedPath string) (pkgName, version, npmBin string, ok bool) {
	if resolvedPath == "" {
		return "", "", "", false
	}
	dir := filepath.Dir(resolvedPath)
	for i := 0; i < 4; i++ {
		cand := filepath.Join(dir, "package.json")
		if pj, hit := readPackageJSON(cand); hit && strings.Contains(filepath.ToSlash(dir), "/node_modules/") {
			pkgRoot := dir
			npmPath := locateSiblingNPM(pkgRoot)
			return pj.Name, ExtractVersion(pj.Version), npmPath, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", "", "", false
}

func locateSiblingNPM(pkgRoot string) string {
	slash := filepath.ToSlash(pkgRoot)
	idx := strings.LastIndex(slash, "/lib/node_modules/")
	if idx < 0 {
		idx = strings.LastIndex(slash, "/node_modules/")
	}
	if idx <= 0 {
		return ""
	}
	prefix := filepath.FromSlash(slash[:idx])
	cand := filepath.Join(prefix, "bin", "npm")
	if isExecutableFile(cand) {
		return cand
	}
	return ""
}

func readNPMRegistry(o EnvOptions) string {
	o = o.Resolved()
	if reg := cleanHTTPURL(o.NPMRegistryOverride); reg != "" {
		return reg
	}
	if o.HomeDir == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(o.HomeDir, ".npmrc"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
			continue
		}
		eq := strings.IndexByte(t, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(t[:eq])
		// Strict exact match on `registry` so scoped registries and `_authToken` are ignored.
		if key != "registry" {
			continue
		}
		if u := cleanHTTPURL(t[eq+1:]); u != "" {
			return u
		}
	}
	return ""
}

func cleanHTTPURL(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, `"'`)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	u.User = nil
	return strings.TrimRight(u.String(), "/")
}

func detectInstallMethod(resolvedPath, binaryPath, pkgName string, homeDir string, isClaude bool) (InstallMethod, bool) {
	rSlash := filepath.ToSlash(resolvedPath)
	bSlash := filepath.ToSlash(binaryPath)
	if pkgName != "" {
		return MethodNPM, false
	}
	if strings.Contains(rSlash, "/Caskroom/") || strings.Contains(bSlash, "/Caskroom/") {
		return MethodHomebrew, true
	}
	if strings.Contains(rSlash, "/Cellar/") || strings.Contains(bSlash, "/Cellar/") {
		return MethodHomebrew, false
	}
	if isClaude {
		versionsPrefix := ""
		if homeDir != "" {
			versionsPrefix = filepath.ToSlash(filepath.Join(homeDir, ".local", "share", "claude", "versions")) + "/"
		}
		if (versionsPrefix != "" && strings.HasPrefix(rSlash, versionsPrefix)) ||
			strings.Contains(rSlash, "/.local/share/claude/versions/") ||
			strings.Contains(rSlash, "/claude/versions/") {
			return MethodNative, false
		}
		if fi, err := os.Stat(resolvedPath); err == nil && fi.Size() > 1024*1024 {
			return MethodNative, false
		}
	}
	return MethodUnknown, false
}

func runVersionCommand(binPath string, o EnvOptions, dirs []string) string {
	ctx, cancel := context.WithTimeout(context.Background(), o.VersionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binPath, "--version")
	cmd.Env = buildSafeCommandEnv(o, dirs, filepath.Dir(binPath), false, "")
	out, err := cmd.CombinedOutput()
	v := ExtractVersion(string(out))
	if v != "" {
		return v
	}
	if err != nil {
		return ""
	}
	return ""
}

func buildSafeCommandEnv(o EnvOptions, dirs []string, preferredBinDir string, forClaude bool, registryHost string) []string {
	o = o.Resolved()
	pathParts := make([]string, 0, len(dirs)+2)
	seen := map[string]bool{}
	addPath := func(d string) {
		d = strings.TrimSpace(d)
		if d == "" || seen[d] {
			return
		}
		seen[d] = true
		pathParts = append(pathParts, d)
	}
	if preferredBinDir != "" {
		addPath(preferredBinDir)
	}
	for _, d := range dirs {
		addPath(d)
	}

	var env []string
	if o.HomeDir != "" {
		env = append(env, "HOME="+o.HomeDir)
	}
	if user := os.Getenv("USER"); user != "" {
		env = append(env, "USER="+user)
	}
	if tmp := os.Getenv("TMPDIR"); tmp != "" {
		env = append(env, "TMPDIR="+tmp)
	}
	env = append(env,
		"PATH="+strings.Join(pathParts, string(os.PathListSeparator)),
		"TERM=dumb",
		"NO_COLOR=1",
		"npm_config_update_notifier=false",
		"npm_config_fund=false",
		"npm_config_audit=false",
	)
	if reg := cleanHTTPURL(o.NPMRegistryOverride); reg != "" {
		env = append(env, "npm_config_registry="+reg)
	}

	if forClaude {
		noProxy := "localhost,127.0.0.1,::1,.local"
		env = append(env, "NO_PROXY="+noProxy, "no_proxy="+noProxy)
		if o.HTTPProxyURL != "" {
			env = append(env,
				"HTTP_PROXY="+o.HTTPProxyURL,
				"HTTPS_PROXY="+o.HTTPProxyURL,
				"http_proxy="+o.HTTPProxyURL,
				"https_proxy="+o.HTTPProxyURL,
			)
		}
		return env
	}

	noProxyItems := []string{"localhost", "127.0.0.1", "::1", ".local"}
	if registryHost != "" {
		noProxyItems = append(noProxyItems, registryHost)
	}
	noProxy := strings.Join(noProxyItems, ",")
	env = append(env, "NO_PROXY="+noProxy, "no_proxy="+noProxy)
	return env
}

// InspectTool inspects the local installation and version of one CLI without network calls.
func InspectTool(o EnvOptions, id ToolID) ToolStatus {
	o = o.Resolved()
	spec, ok := toolSpecs[id]
	if !ok {
		return ToolStatus{ID: id, InstallMethod: MethodNone, Note: fmt.Sprintf("未知 CLI 工具: %s", id)}
	}
	dirs := discoverBinDirs(o)
	switch id {
	case ToolClaudeDesktop:
		return inspectClaudeDesktop(o, spec)
	case ToolClaude:
		return inspectClaude(o, spec, dirs)
	default:
		return inspectNodeOrGenericTool(o, spec, dirs)
	}
}

func inspectClaude(o EnvOptions, spec toolSpec, dirs []string) ToolStatus {
	st := ToolStatus{
		ID:            spec.ID,
		Name:          spec.Name,
		Command:       spec.Command,
		PackageName:   spec.PackageName,
		InstallMethod: MethodNone,
	}

	var wrapperPath string
	if o.ClaudeBinPath != "" && isExecutableFile(o.ClaudeBinPath) {
		if _, isPeace := unwrapShellLauncher(o.ClaudeBinPath); isPeace {
			wrapperPath = o.ClaudeBinPath
		}
	}

	var candidates []string
	addCand := func(p string) {
		p = strings.TrimSpace(p)
		if p != "" && isExecutableFile(p) {
			candidates = append(candidates, p)
		}
	}

	addCand(o.ClaudeCLIPath)

	if o.HomeDir != "" {
		versionsDir := filepath.Join(o.HomeDir, ".local", "share", "claude", "versions")
		if entries, err := os.ReadDir(versionsDir); err == nil && len(entries) > 0 {
			var names []string
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				full := filepath.Join(versionsDir, e.Name())
				if isExecutableFile(full) {
					if _, isPeace := unwrapShellLauncher(full); !isPeace {
						names = append(names, e.Name())
					}
				}
			}
			sort.Slice(names, func(i, j int) bool {
				return CompareSemver(names[i], names[j]) > 0
			})
			for _, n := range names {
				addCand(filepath.Join(versionsDir, n))
			}
		}
		if raw, err := os.ReadFile(filepath.Join(o.HomeDir, ".cac", "real_claude")); err == nil {
			addCand(strings.TrimSpace(string(raw)))
		}
	}

	if o.ClaudeBinPath != "" && isExecutableFile(o.ClaudeBinPath) {
		if emb, isPeace := unwrapShellLauncher(o.ClaudeBinPath); isPeace && emb != "" {
			addCand(emb)
		}
		addCand(o.ClaudeBinPath)
	}
	addCand("/opt/homebrew/bin/claude")
	addCand("/usr/local/bin/claude")
	for _, d := range dirs {
		addCand(filepath.Join(d, "claude"))
	}

	var selectedBinary, selectedResolved, pkgName, pkgVer, npmBin string
	for _, cand := range candidates {
		cur := cand
		if target, isPeace := unwrapShellLauncher(cur); isPeace {
			if wrapperPath == "" {
				wrapperPath = cur
			}
			if target == "" || !isExecutableFile(target) {
				continue
			}
			cur = target
		} else if target != "" && isExecutableFile(target) {
			if wrapperPath == "" {
				wrapperPath = cur
			}
			cur = target
		}

		resolved := cur
		if r, err := filepath.EvalSymlinks(cur); err == nil && r != "" {
			resolved = r
		}
		if _, isPeace := unwrapShellLauncher(resolved); isPeace {
			continue
		}
		pn, pv, nb, hasPkg := findPackageJSONForResolved(resolved)
		selectedBinary = cand
		if wrapperPath != "" && filepath.Clean(o.ClaudeBinPath) != "" {
			selectedBinary = o.ClaudeBinPath
		}
		selectedResolved = resolved
		if hasPkg {
			pkgName, pkgVer, npmBin = pn, pv, nb
		}
		break
	}

	if selectedResolved == "" {
		if wrapperPath != "" {
			st.BinaryPath = wrapperPath
			st.WrapperPath = wrapperPath
			st.Note = "仅检测到 PeaceClaude 包装器，未找到真实 Claude Code CLI"
		} else {
			st.Note = "未检测到本机 Claude Code CLI"
		}
		return st
	}

	st.Installed = true
	st.BinaryPath = selectedBinary
	st.ResolvedPath = selectedResolved
	st.WrapperPath = wrapperPath
	st.npmBinPath = npmBin
	st.registryURL = readNPMRegistry(o)
	st.InstallMethod, st.brewIsCask = detectInstallMethod(selectedResolved, selectedBinary, pkgName, o.HomeDir, true)
	if st.InstallMethod == MethodNPM && pkgName != "" {
		st.PackageName = pkgName
	}

	if st.InstallMethod == MethodNPM && pkgVer != "" {
		st.CurrentVersion = pkgVer
	} else {
		st.CurrentVersion = runVersionCommand(selectedResolved, o, dirs)
		if st.CurrentVersion == "" {
			if baseVer := ExtractVersion(filepath.Base(selectedResolved)); baseVer != "" {
				st.CurrentVersion = baseVer
			} else if pkgVer != "" {
				st.CurrentVersion = pkgVer
			}
		}
	}

	st.populateUpgradePlan(o, spec, dirs)
	return st
}

type resolvedCandidate struct {
	entryPath    string
	resolvedPath string
	wrapperPath  string
	pkgName      string
	pkgVersion   string
	npmBin       string
	brewIsCask   bool
	method       InstallMethod
	rejectedPkg  bool
}

func inspectNodeOrGenericTool(o EnvOptions, spec toolSpec, dirs []string) ToolStatus {
	st := ToolStatus{
		ID:            spec.ID,
		Name:          spec.Name,
		Command:       spec.Command,
		PackageName:   spec.PackageName,
		InstallMethod: MethodNone,
	}

	var fallback *resolvedCandidate
	var chosen *resolvedCandidate

	for _, d := range dirs {
		entry := filepath.Join(d, spec.Command)
		if !isExecutableFile(entry) {
			continue
		}
		var wrapper string
		target := entry
		if wTarget, isPeace := unwrapShellLauncher(entry); wTarget != "" && !isPeace && isExecutableFile(wTarget) {
			wrapper = entry
			target = wTarget
		}
		resolved := target
		if r, err := filepath.EvalSymlinks(target); err == nil && r != "" {
			resolved = r
		}
		pn, pv, nb, hasPkg := findPackageJSONForResolved(resolved)
		method, isCask := detectInstallMethod(resolved, entry, pn, o.HomeDir, false)
		rejected := false
		for _, rej := range spec.RejectPackages {
			if pn == rej {
				rejected = true
				break
			}
		}
		if !rejected && spec.Command == "codex" && strings.Contains(filepath.ToSlash(resolved), "/node_modules/codex-cli/") {
			rejected = true
		}

		rc := &resolvedCandidate{
			entryPath:    entry,
			resolvedPath: resolved,
			wrapperPath:  wrapper,
			pkgName:      pn,
			pkgVersion:   pv,
			npmBin:       nb,
			brewIsCask:   isCask,
			method:       method,
			rejectedPkg:  rejected,
		}
		if hasPkg && pn == spec.PackageName {
			chosen = rc
			break
		}
		if fallback == nil || (fallback.rejectedPkg && !rejected) {
			fallback = rc
		}
	}

	if chosen == nil {
		chosen = fallback
	}
	if chosen == nil {
		st.Note = fmt.Sprintf("未检测到本机 %s", spec.Name)
		return st
	}

	st.Installed = true
	st.BinaryPath = chosen.entryPath
	st.ResolvedPath = chosen.resolvedPath
	st.WrapperPath = chosen.wrapperPath
	st.npmBinPath = chosen.npmBin
	st.registryURL = readNPMRegistry(o)
	st.InstallMethod = chosen.method
	st.brewIsCask = chosen.brewIsCask

	if chosen.pkgVersion != "" {
		st.CurrentVersion = chosen.pkgVersion
	} else {
		st.CurrentVersion = runVersionCommand(chosen.resolvedPath, o, dirs)
	}

	if chosen.rejectedPkg {
		st.InstallMethod = MethodUnknown
		st.CanUpgrade = false
		st.Note = fmt.Sprintf("检测到非官方兼容包（%s），为防误覆盖已跳过自动升级；请确认 %s", chosen.pkgName, spec.PackageName)
		return st
	}

	st.populateUpgradePlan(o, spec, dirs)
	return st
}

func (st *ToolStatus) populateUpgradePlan(o EnvOptions, spec toolSpec, dirs []string) {
	switch st.InstallMethod {
	case MethodNative:
		st.CanUpgrade = true
		st.UpgradeCommand = fmt.Sprintf("%s update", st.Command)
		if st.WrapperPath != "" {
			st.Note = "经 PeaceClaude 静态 IP 包装运行，升级后将自动恢复包装器"
		}
	case MethodNPM:
		if st.npmBinPath == "" {
			st.npmBinPath = findExecutableInDirs("npm", dirs)
		}
		if st.npmBinPath != "" {
			st.CanUpgrade = true
			st.UpgradeCommand = fmt.Sprintf("npm install -g %s@latest", st.PackageName)
		} else {
			st.Note = "未找到同环境 npm 可执行文件，无法自动升级"
		}
		if st.WrapperPath != "" {
			st.Note = "本地保留自定义 wrapper，升级目标包时不覆盖入口脚本"
		}
	case MethodHomebrew:
		if brew := findExecutableInDirs("brew", dirs); brew != "" {
			st.brewBinPath = brew
			st.CanUpgrade = true
			if st.brewIsCask {
				st.UpgradeCommand = fmt.Sprintf("brew upgrade --cask %s", spec.BrewName)
			} else {
				st.UpgradeCommand = fmt.Sprintf("brew upgrade %s", spec.BrewName)
			}
		} else {
			st.Note = "未找到 brew 命令，无法自动升级"
		}
	default:
		st.CanUpgrade = false
		st.Note = "安装来源未识别，暂不支持一键升级"
	}
}

func findExecutableInDirs(name string, dirs []string) string {
	for _, d := range dirs {
		cand := filepath.Join(d, name)
		if isExecutableFile(cand) {
			return cand
		}
	}
	return ""
}

// CheckLatest fetches the latest upstream version for a tool.
func CheckLatest(ctx context.Context, o EnvOptions, st ToolStatus) (latest, source, errMsg string) {
	o = o.Resolved()
	spec, ok := toolSpecs[st.ID]
	if !ok {
		return "", "", "未知工具"
	}

	if st.ID == ToolClaudeDesktop {
		ver, _, src, errMsg := checkLatestClaudeDesktop(ctx, o)
		return ver, src, errMsg
	}

	if st.InstallMethod == MethodHomebrew && spec.BrewName != "" {
		srcName := "homebrew-formula"
		if st.brewIsCask {
			srcName = "homebrew-cask"
		}
		var lastErr error
		if v, err := fetchHomebrewVersion(ctx, o, spec.BrewName, st.brewIsCask, false); err == nil && v != "" {
			return v, srcName, ""
		} else if err != nil {
			lastErr = err
		}
		if o.HTTPProxyURL != "" && o.HTTPClient == nil {
			if v, err := fetchHomebrewVersion(ctx, o, spec.BrewName, st.brewIsCask, true); err == nil && v != "" {
				return v, srcName + "(proxy)", ""
			} else if err != nil {
				lastErr = err
			}
		}
		if st.brewBinPath != "" {
			if v, err := fetchHomebrewLocalInfoVersion(ctx, o, st.brewBinPath, spec.BrewName, st.brewIsCask); err == nil && v != "" {
				return v, srcName + "(local)", ""
			} else if err != nil && lastErr == nil {
				lastErr = err
			}
		}
		if lastErr != nil {
			return "", "", SanitizeOutput(lastErr.Error(), 240)
		}
		return "", "", "未获取到 Homebrew 通道最新版本"
	}

	if st.ID == ToolClaude && (st.InstallMethod == MethodNative || !st.Installed) {
		if v, err := fetchTextVersion(ctx, o, o.ClaudeLatestURL, false); err == nil {
			return v, "claude-releases", ""
		}
		if o.HTTPProxyURL != "" && o.HTTPClient == nil {
			if v, err := fetchTextVersion(ctx, o, o.ClaudeLatestURL, true); err == nil {
				return v, "claude-releases(proxy)", ""
			}
		}
	}

	var candidates []struct {
		base   string
		source string
		proxy  bool
	}
	reg := st.registryURL
	if reg == "" {
		reg = readNPMRegistry(o)
	}
	if reg != "" && reg != strings.TrimRight(o.FallbackRegistryURL, "/") {
		candidates = append(candidates, struct {
			base   string
			source string
			proxy  bool
		}{reg, registryHost(reg), false})
	}
	if fb := cleanHTTPURL(o.FallbackRegistryURL); fb != "" {
		candidates = append(candidates, struct {
			base   string
			source string
			proxy  bool
		}{fb, registryHost(fb), false})
		if o.HTTPProxyURL != "" && o.HTTPClient == nil {
			candidates = append(candidates, struct {
				base   string
				source string
				proxy  bool
			}{fb, registryHost(fb) + "(proxy)", true})
		}
	}

	var lastErr error
	for _, c := range candidates {
		u := c.base + "/" + spec.PackageName + "/latest"
		v, err := fetchNPMVersion(ctx, o, u, c.proxy)
		if err == nil && v != "" {
			return v, c.source, ""
		}
		lastErr = err
	}
	if lastErr != nil {
		return "", "", SanitizeOutput(lastErr.Error(), 240)
	}
	return "", "", "无可用版本查询源"
}

func registryHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return u.Host
}

func httpClientFor(o EnvOptions, useProxy bool) *http.Client {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	tr := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 4 * time.Second}).DialContext,
		Proxy:       nil,
	}
	if useProxy && o.HTTPProxyURL != "" {
		if pu, err := url.Parse(o.HTTPProxyURL); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{Timeout: defaultHTTPTimeout, Transport: tr}
}

func fetchBody(ctx context.Context, o EnvOptions, targetURL string, useProxy bool) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, defaultHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PeaceClaude-CLITools/0.3")
	resp, err := httpClientFor(o, useProxy).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRemoteResponseBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, nil
}

func fetchTextVersion(ctx context.Context, o EnvOptions, targetURL string, useProxy bool) (string, error) {
	raw, err := fetchBody(ctx, o, targetURL, useProxy)
	if err != nil {
		return "", err
	}
	v := ExtractVersion(string(raw))
	if !IsValidSemver(v) {
		return "", errors.New("返回内容不包含有效版本号")
	}
	return v, nil
}

func fetchNPMVersion(ctx context.Context, o EnvOptions, targetURL string, useProxy bool) (string, error) {
	raw, err := fetchBody(ctx, o, targetURL, useProxy)
	if err != nil {
		return "", err
	}
	var payload struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	v := ExtractVersion(payload.Version)
	if !IsValidSemver(v) {
		return "", errors.New("npm 元数据缺少有效 version")
	}
	return v, nil
}

func fetchHomebrewVersion(ctx context.Context, o EnvOptions, brewName string, isCask bool, useProxy bool) (string, error) {
	base := strings.TrimRight(o.HomebrewAPIBaseURL, "/")
	if base == "" {
		base = DefaultHomebrewAPIBaseURL
	}
	kind := "formula"
	if isCask {
		kind = "cask"
	}
	raw, err := fetchBody(ctx, o, fmt.Sprintf("%s/%s/%s.json", base, kind, url.PathEscape(brewName)), useProxy)
	if err != nil {
		return "", err
	}
	if isCask {
		var payload struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return "", err
		}
		v := ExtractVersion(payload.Version)
		if !IsValidSemver(v) {
			return "", errors.New("homebrew cask 元数据缺少有效 version")
		}
		return v, nil
	}
	var payload struct {
		Versions struct {
			Stable string `json:"stable"`
		} `json:"versions"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	v := ExtractVersion(payload.Versions.Stable)
	if !IsValidSemver(v) {
		return "", errors.New("homebrew formula 元数据缺少有效 stable version")
	}
	return v, nil
}

func fetchHomebrewLocalInfoVersion(ctx context.Context, o EnvOptions, brewBin, brewName string, isCask bool) (string, error) {
	infoCtx, cancel := context.WithTimeout(ctx, o.VersionTimeout)
	defer cancel()
	kindFlag := "--formula"
	if isCask {
		kindFlag = "--cask"
	}
	cmd := exec.CommandContext(infoCtx, brewBin, "info", "--json=v2", kindFlag, brewName)
	cmd.Env = buildSafeCommandEnv(o, discoverBinDirs(o), filepath.Dir(brewBin), false, "")
	raw, err := cmd.Output()
	if err != nil {
		return "", err
	}
	if isCask {
		var payload struct {
			Casks []struct {
				Version string `json:"version"`
			} `json:"casks"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return "", err
		}
		if len(payload.Casks) == 0 {
			return "", errors.New("brew info 未返回 cask 信息")
		}
		v := ExtractVersion(payload.Casks[0].Version)
		if !IsValidSemver(v) {
			return "", errors.New("brew cask version 无效")
		}
		return v, nil
	}
	var payload struct {
		Formulae []struct {
			Versions struct {
				Stable string `json:"stable"`
			} `json:"versions"`
		} `json:"formulae"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	if len(payload.Formulae) == 0 {
		return "", errors.New("brew info 未返回 formula 信息")
	}
	v := ExtractVersion(payload.Formulae[0].Versions.Stable)
	if !IsValidSemver(v) {
		return "", errors.New("brew formula version 无效")
	}
	return v, nil
}

// InspectAllWithCheck inspects all tools locally and concurrently fetches latest versions.
func InspectAllWithCheck(ctx context.Context, o EnvOptions) []ToolStatus {
	o = o.Resolved()
	now := time.Now().UTC().Format(time.RFC3339)
	results := make([]ToolStatus, len(AllTools))
	var wg sync.WaitGroup
	for i, id := range AllTools {
		wg.Add(1)
		go func(idx int, tool ToolID) {
			defer wg.Done()
			st := InspectTool(o, tool)
			latest, src, errMsg := CheckLatest(ctx, o, st)
			st.LatestVersion = latest
			st.LatestSource = src
			st.CheckError = errMsg
			st.CheckedAt = now
			st.UpdateAvailable = st.Installed && IsUpdateAvailable(st.CurrentVersion, st.LatestVersion)
			results[idx] = st
		}(i, id)
	}
	wg.Wait()
	return results
}

// UpgradeTool runs the safe, parameterised upgrade command for the given CLI or desktop app.
func UpgradeTool(ctx context.Context, o EnvOptions, id ToolID) UpgradeResult {
	if id == ToolClaudeDesktop {
		res, _ := upgradeClaudeDesktop(ctx, o, nil, nil)
		return res
	}
	start := time.Now()
	o = o.Resolved()
	pre := InspectTool(o, id)
	res := UpgradeResult{
		ID:          id,
		Name:        pre.Name,
		FromVersion: pre.CurrentVersion,
		Command:     pre.UpgradeCommand,
	}
	if !pre.Installed {
		res.Message = fmt.Sprintf("%s 尚未安装，无法执行升级", pre.Name)
		res.DurationMs = time.Since(start).Milliseconds()
		return res
	}
	if !pre.CanUpgrade {
		res.Message = pre.Note
		if res.Message == "" {
			res.Message = fmt.Sprintf("%s 当前安装方式不支持一键升级", pre.Name)
		}
		res.DurationMs = time.Since(start).Milliseconds()
		return res
	}

	dirs := discoverBinDirs(o)
	uctx, cancel := context.WithTimeout(ctx, o.UpgradeTimeout)
	defer cancel()

	var cmd *exec.Cmd
	switch pre.InstallMethod {
	case MethodNative:
		cmd = exec.CommandContext(uctx, pre.ResolvedPath, "update")
		cmd.Env = buildSafeCommandEnv(o, dirs, filepath.Dir(pre.ResolvedPath), true, "")
	case MethodNPM:
		if pre.npmBinPath == "" {
			res.Message = "未找到同环境 npm 可执行文件"
			res.DurationMs = time.Since(start).Milliseconds()
			return res
		}
		pkgTarget := pre.PackageName + "@latest"
		cmd = exec.CommandContext(uctx, pre.npmBinPath, "install", "-g", pkgTarget)
		cmd.Env = buildSafeCommandEnv(o, dirs, filepath.Dir(pre.npmBinPath), false, registryHost(pre.registryURL))
	case MethodHomebrew:
		if pre.brewBinPath == "" {
			res.Message = "未找到 brew 命令"
			res.DurationMs = time.Since(start).Milliseconds()
			return res
		}
		spec := toolSpecs[id]
		if pre.brewIsCask {
			cmd = exec.CommandContext(uctx, pre.brewBinPath, "upgrade", "--cask", spec.BrewName)
		} else {
			cmd = exec.CommandContext(uctx, pre.brewBinPath, "upgrade", spec.BrewName)
		}
		cmd.Env = buildSafeCommandEnv(o, dirs, filepath.Dir(pre.brewBinPath), false, "")
	default:
		res.Message = "安装方式不支持自动升级"
		res.DurationMs = time.Since(start).Milliseconds()
		return res
	}

	rawOut, runErr := cmd.CombinedOutput()
	res.OutputTail = SanitizeOutput(string(rawOut), 2048)

	post := InspectTool(o, id)
	res.ToVersion = post.CurrentVersion
	res.DurationMs = time.Since(start).Milliseconds()

	if runErr != nil {
		if pre.FromHasNewer(post.CurrentVersion) {
			res.OK = true
			res.Upgraded = true
			res.Message = fmt.Sprintf("%s 已升级至 %s（命令退出异常已忽略）", pre.Name, post.CurrentVersion)
			return res
		}
		res.OK = false
		res.Message = fmt.Sprintf("%s 升级失败: %s", pre.Name, SanitizeOutput(runErr.Error(), 240))
		return res
	}

	res.OK = true
	if res.FromVersion != "" && res.ToVersion != "" && CompareSemver(res.FromVersion, res.ToVersion) < 0 {
		res.Upgraded = true
		res.Message = fmt.Sprintf("%s 已从 %s 升级到 %s", pre.Name, res.FromVersion, res.ToVersion)
	} else if res.ToVersion != "" {
		res.Message = fmt.Sprintf("%s 已是最新版本 %s", pre.Name, res.ToVersion)
	} else {
		res.Message = fmt.Sprintf("%s 升级命令执行完成", pre.Name)
	}
	return res
}

func (st ToolStatus) FromHasNewer(after string) bool {
	return IsUpdateAvailable(st.CurrentVersion, after)
}
