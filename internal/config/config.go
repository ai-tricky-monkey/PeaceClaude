package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const CurrentVersion = 1

type ListenConfig struct {
	BindAddr             string   `json:"bind_addr"`
	HTTPPort             int      `json:"http_port"`
	SOCKS5Port           int      `json:"socks5_port"`
	ControlPort          int      `json:"control_port"`
	AutoStartLaunchAgent *bool    `json:"auto_start_launch_agent,omitempty"`
	AutoEnableBrowserPAC *bool    `json:"auto_enable_browser_pac,omitempty"`
	BrowserPACPaused     bool     `json:"browser_pac_paused,omitempty"`
	VMProxyEnabled       bool     `json:"vm_proxy_enabled"`
	VMProxyBind          string   `json:"vm_proxy_bind,omitempty"`
	VMProxySubnets       []string `json:"vm_proxy_subnets,omitempty"`
}

func (c *Config) ShouldAutoStartLaunchAgent() bool {
	if c != nil && c.Listen.AutoStartLaunchAgent != nil {
		return *c.Listen.AutoStartLaunchAgent
	}
	return true
}

func (c *Config) ShouldAutoEnableBrowserPAC() bool {
	if c == nil || c.Listen.BrowserPACPaused {
		return false
	}
	if c.Listen.AutoEnableBrowserPAC != nil {
		return *c.Listen.AutoEnableBrowserPAC
	}
	return true
}

type UpstreamConfig struct {
	// Mode: "local-proxy" | "direct-socks5" | "direct-http"
	Mode              string `json:"mode"`
	Address           string `json:"address"`
	Username          string `json:"username,omitempty"`
	Password          string `json:"password,omitempty"`
	BypassVPN         *bool  `json:"bypass_vpn,omitempty"`
	OutboundInterface string `json:"outbound_interface,omitempty"`
	BackupMode        string `json:"backup_mode,omitempty"`
	BackupAddress     string `json:"backup_address,omitempty"`
	BackupUsername    string `json:"backup_username,omitempty"`
	BackupPassword    string `json:"backup_password,omitempty"`
	ClashSocket       string `json:"clash_socket,omitempty"`
	Label             string `json:"label,omitempty"`
}

func (u UpstreamConfig) ShouldBypassVPN() bool {
	if u.BypassVPN != nil {
		return *u.BypassVPN
	}
	return true
}

type EgressConfig struct {
	ExpectedIP            string   `json:"expected_ip,omitempty"`
	AllowedCountries      []string `json:"allowed_countries,omitempty"`
	ProbeIntervalSec      int      `json:"probe_interval_sec"`
	BadIntervalSec        int      `json:"bad_interval_sec"`
	ProbeTimeoutSec       int      `json:"probe_timeout_sec"`
	FailClosed            bool     `json:"fail_closed"`
	SkipProbeDuringSSE    bool     `json:"skip_probe_during_sse"`
	StrictDomainIsolation bool     `json:"strict_domain_isolation"`
}

type IdentityConfig struct {
	SyncTimezone          bool   `json:"sync_timezone"`
	Timezone              string `json:"timezone,omitempty"`
	Language              string `json:"language"`
	Locale                string `json:"locale"`
	StripHostAnthropicEnv bool   `json:"strip_host_anthropic_env"`
	DisableDesktopQUIC    bool   `json:"disable_desktop_quic"`
	BlockDesktopLocalDNS  bool   `json:"block_desktop_local_dns"`
	AutoPeaceDesktop      bool   `json:"auto_peace_desktop"`
	SingleActiveDesktop   bool   `json:"single_active_desktop"`
}

// ClaudeCodePrivacyConfig controls official Claude Code CLI privacy/telemetry env switches,
// managed permissions.deny sensitive-file rules, and stripping of host fingerprint env vars
// (IDE/terminal/CI/SSH/SWE-bench).
// NOTE: In Claude Code, DISABLE_TELEMETRY, DISABLE_ERROR_REPORTING, DISABLE_BUG_COMMAND,
// DISABLE_AUTOUPDATER and CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC treat ANY non-empty value
// (even "0") as enabled, so disabling a switch must DELETE the key from settings.json env
// instead of setting "0".
type ClaudeCodePrivacyConfig struct {
	DisableTelemetry           *bool `json:"disable_telemetry,omitempty"`
	DisableErrorReporting      *bool `json:"disable_error_reporting,omitempty"`
	DisableFeedbackSurvey      *bool `json:"disable_feedback_survey,omitempty"`
	DisableFeedbackCommand     *bool `json:"disable_feedback_command,omitempty"`
	DisableBugCommand          *bool `json:"disable_bug_command,omitempty"`
	DisableAutoupdater         bool  `json:"disable_autoupdater,omitempty"`
	DisableNonessentialTraffic bool  `json:"disable_nonessential_traffic,omitempty"`
	StripHostFingerprints      *bool `json:"strip_host_fingerprints,omitempty"`
	DenySensitiveFiles         *bool `json:"deny_sensitive_files,omitempty"`
}

func (c ClaudeCodePrivacyConfig) ShouldDisableTelemetry() bool {
	if c.DisableTelemetry != nil {
		return *c.DisableTelemetry
	}
	return true
}

func (c ClaudeCodePrivacyConfig) ShouldDisableErrorReporting() bool {
	if c.DisableErrorReporting != nil {
		return *c.DisableErrorReporting
	}
	return true
}

func (c ClaudeCodePrivacyConfig) ShouldDisableFeedbackSurvey() bool {
	if c.DisableFeedbackSurvey != nil {
		return *c.DisableFeedbackSurvey
	}
	return true
}

func (c ClaudeCodePrivacyConfig) ShouldDisableFeedbackCommand() bool {
	if c.DisableFeedbackCommand != nil {
		return *c.DisableFeedbackCommand
	}
	return true
}

func (c ClaudeCodePrivacyConfig) ShouldDisableBugCommand() bool {
	if c.DisableBugCommand != nil {
		return *c.DisableBugCommand
	}
	return true
}

func (c ClaudeCodePrivacyConfig) ShouldStripHostFingerprints() bool {
	if c.StripHostFingerprints != nil {
		return *c.StripHostFingerprints
	}
	return true
}

func (c ClaudeCodePrivacyConfig) ShouldDenySensitiveFiles() bool {
	if c.DenySensitiveFiles != nil {
		return *c.DenySensitiveFiles
	}
	return true
}

type ShieldConfig struct {
	TelemetryShield      bool     `json:"telemetry_shield"`
	BlockPrivateTargets  bool     `json:"block_private_targets"`
	AllowCorporateDirect bool     `json:"allow_corporate_direct"`
	ProxyAuthDomains     bool     `json:"proxy_auth_domains"`
	DesktopProxyMode     string   `json:"desktop_proxy_mode,omitempty"`
	ProtectedBrowsers    []string `json:"protected_browsers,omitempty"`
	ArcProtectedProfiles []string `json:"arc_protected_profiles,omitempty"`
	CorporateDomains     []string `json:"corporate_domains,omitempty"`
	ExtraBlockedDomains  []string `json:"extra_blocked_domains,omitempty"`
	ExtraClaudeDomains   []string `json:"extra_claude_domains,omitempty"`
	// PACFallbackProxy optionally specifies a loopback proxy (e.g. "127.0.0.1:7897" for Clash)
	// used as the fallback for non-AI domains in host browser PAC mode. Protected AI domains never use it.
	PACFallbackProxy string `json:"pac_fallback_proxy,omitempty"`
	// EnabledProviderPacks lists built-in AI provider domain packs routed via the static-IP gate
	// ("claude" is always on; others: "openai", "antigravity", "gemini", "cursor").
	EnabledProviderPacks []string                `json:"enabled_provider_packs,omitempty"`
	AutoHeal             *bool                   `json:"auto_heal,omitempty"`
	ClaudeCodePrivacy    ClaudeCodePrivacyConfig `json:"claude_code_privacy"`
}

func (c *Config) ShouldAutoHeal() bool {
	if c == nil || c.Shield.AutoHeal == nil {
		return true
	}
	return *c.Shield.AutoHeal
}

// IntegrationsConfig controls PeaceGate workbench integrations (Orca / T3 Code / Claude CLI).
type IntegrationsConfig struct {
	AutoSyncOnProfileSwitch *bool    `json:"auto_sync_on_profile_switch,omitempty"`
	SyncedClients           []string `json:"synced_clients,omitempty"`
}

func (c IntegrationsConfig) ShouldAutoSyncOnProfileSwitch() bool {
	if c.AutoSyncOnProfileSwitch != nil {
		return *c.AutoSyncOnProfileSwitch
	}
	return true
}

type RulesConfig struct {
	SharedEnabled bool     `json:"shared_enabled"`
	SyncItems     []string `json:"sync_items,omitempty"`
}

type CaptureConfig struct {
	Enabled    bool `json:"enabled"`
	MaxEntries int  `json:"max_entries"`
}

type BinariesConfig struct {
	ClaudeCLIPath    string `json:"claude_cli_path,omitempty"`
	ClaudeDesktopApp string `json:"claude_desktop_app"`
	LoginBrowserApp  string `json:"login_browser_app,omitempty"`
}

type ThemeOverride struct {
	Accent string `json:"accent,omitempty"`
	Bg     string `json:"bg,omitempty"`
	Text   string `json:"text,omitempty"`
}

type SavedTheme struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	ThemeMode   string        `json:"theme_mode,omitempty"`
	PresetLight string        `json:"preset_light,omitempty"`
	PresetDark  string        `json:"preset_dark,omitempty"`
	Light       ThemeOverride `json:"light"`
	Dark        ThemeOverride `json:"dark"`
	UIFont      string        `json:"ui_font,omitempty"`
	CodeFont    string        `json:"code_font,omitempty"`
}

type AppearanceConfig struct {
	ThemeMode      string         `json:"theme_mode"`
	PresetLight    string         `json:"preset_light"`
	PresetDark     string         `json:"preset_dark"`
	SurfaceTexture string         `json:"surface_texture,omitempty"`
	CustomLight    *ThemeOverride `json:"custom_light,omitempty"`
	CustomDark     *ThemeOverride `json:"custom_dark,omitempty"`
	SavedThemes    []SavedTheme   `json:"saved_themes,omitempty"`
	ActiveSaved    string         `json:"active_saved_theme,omitempty"`
	UIFont         string         `json:"ui_font,omitempty"`
	CodeFont       string         `json:"code_font,omitempty"`
	UIFontSize     int            `json:"ui_font_size,omitempty"`
	CodeFontSize   int            `json:"code_font_size,omitempty"`
}

type PairedDevice struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	OS         string    `json:"os"`
	TokenHash  string    `json:"-"`
	PairedAt   time.Time `json:"paired_at"`
	LastSeenAt time.Time `json:"last_seen_at,omitempty"`
}

type RemoteConfig struct {
	Enabled               bool           `json:"enabled"`
	RelayMode             string         `json:"relay_mode"` // "lan" | "custom" | "official"
	CustomRelayURL        string         `json:"custom_relay_url,omitempty"`
	RelayAdminToken       string         `json:"relay_admin_token,omitempty"`
	MobilePort            int            `json:"mobile_port"`
	AllowMobileProxySync  *bool          `json:"allow_mobile_proxy_sync,omitempty"`
	RequireMobileApproval bool           `json:"require_mobile_approval,omitempty"`
	PairedDevices         []PairedDevice `json:"paired_devices,omitempty"`
}

// ShouldAllowMobileProxySync defaults to true so paired iOS PeaceSwitch devices
// can sync the workstation's direct static proxy unless explicitly disabled.
func (r RemoteConfig) ShouldAllowMobileProxySync() bool {
	if r.AllowMobileProxySync != nil {
		return *r.AllowMobileProxySync
	}
	return true
}

type RedactedRemote struct {
	Enabled               bool           `json:"enabled"`
	RelayMode             string         `json:"relay_mode"`
	CustomRelayURL        string         `json:"custom_relay_url,omitempty"`
	HasAdminToken         bool           `json:"has_admin_token"`
	MobilePort            int            `json:"mobile_port"`
	AllowMobileProxySync  bool           `json:"allow_mobile_proxy_sync"`
	RequireMobileApproval bool           `json:"require_mobile_approval"`
	PairedDevices         []PairedDevice `json:"paired_devices,omitempty"`
}

type CloudSyncConfig struct {
	Enabled           bool   `json:"enabled"`
	Provider          string `json:"provider,omitempty"`
	GitHubClientID    string `json:"github_client_id,omitempty"`
	RepoOwner         string `json:"repo_owner,omitempty"`
	RepoName          string `json:"repo_name,omitempty"`
	Branch            string `json:"branch,omitempty"`
	DeviceName        string `json:"device_name,omitempty"`
	AutoSync          *bool  `json:"auto_sync,omitempty"`
	SyncIntervalSec   int    `json:"sync_interval_sec,omitempty"`
	SyncUpstreamVault      *bool `json:"sync_upstream_vault,omitempty"`
	SyncCLICredsVault      *bool `json:"sync_cli_creds_vault,omitempty"`
	SyncSharedRules        *bool `json:"sync_shared_rules,omitempty"`
	UseProxyForGitHub      *bool `json:"use_proxy_for_github,omitempty"`
	AutoHandoff            *bool `json:"auto_handoff,omitempty"`
	AutoYieldOnRemoteClaim *bool `json:"auto_yield_on_remote_claim,omitempty"`
}

func (c CloudSyncConfig) ShouldAutoSync() bool {
	if c.AutoSync != nil {
		return *c.AutoSync
	}
	return true
}

func (c CloudSyncConfig) ShouldSyncUpstreamVault() bool {
	if c.SyncUpstreamVault != nil {
		return *c.SyncUpstreamVault
	}
	return true
}

func (c CloudSyncConfig) ShouldSyncCLICredsVault() bool {
	if c.SyncCLICredsVault != nil {
		return *c.SyncCLICredsVault
	}
	return true
}

func (c CloudSyncConfig) ShouldSyncSharedRules() bool {
	if c.SyncSharedRules != nil {
		return *c.SyncSharedRules
	}
	return true
}

func (c CloudSyncConfig) ShouldUseProxyForGitHub() bool {
	if c.UseProxyForGitHub != nil {
		return *c.UseProxyForGitHub
	}
	return true
}

func (c CloudSyncConfig) ShouldAutoHandoff() bool {
	if c.AutoHandoff != nil {
		return *c.AutoHandoff
	}
	return true
}

func (c CloudSyncConfig) ShouldAutoYieldOnRemoteClaim() bool {
	if c.AutoYieldOnRemoteClaim != nil {
		return *c.AutoYieldOnRemoteClaim
	}
	return true
}

func (c CloudSyncConfig) EffectiveRepoName() string {
	if n := strings.TrimSpace(c.RepoName); n != "" {
		return n
	}
	return "peaceclaude-sync"
}

func (c CloudSyncConfig) EffectiveBranch() string {
	if b := strings.TrimSpace(c.Branch); b != "" {
		return b
	}
	return "main"
}

func (c CloudSyncConfig) EffectiveIntervalSec() int {
	if c.SyncIntervalSec <= 0 {
		return 300
	}
	if c.SyncIntervalSec < 60 {
		return 60
	}
	return c.SyncIntervalSec
}

// BrowserRouterConfig configures smart URL routing so AI/OAuth links open in the isolated
// Chrome profile while everyday links forward to the user's preferred normal browser.
type BrowserRouterConfig struct {
	Enabled                bool     `json:"enabled"`
	FallbackBrowserBundle  string   `json:"fallback_browser_bundle,omitempty"`
	FallbackBrowserApp     string   `json:"fallback_browser_app,omitempty"`
	FallbackBrowserName    string   `json:"fallback_browser_name,omitempty"`
	CLIAutoIsolatedBrowser *bool    `json:"cli_auto_isolated_browser,omitempty"`
	RouteAuthDomains       *bool    `json:"route_auth_domains,omitempty"`
	ExtraIsolatedDomains   []string `json:"extra_isolated_domains,omitempty"`
}

func (c BrowserRouterConfig) ShouldCLIAutoIsolatedBrowser() bool {
	if c.CLIAutoIsolatedBrowser != nil {
		return *c.CLIAutoIsolatedBrowser
	}
	return true
}

func (c BrowserRouterConfig) ShouldRouteAuthDomains() bool {
	if c.RouteAuthDomains != nil {
		return *c.RouteAuthDomains
	}
	return true
}

type Config struct {
	Version               int                 `json:"version"`
	ActiveProfile         string              `json:"active_profile"`
	ActiveProductProfiles map[string]string   `json:"active_product_profiles,omitempty"`
	Listen                ListenConfig        `json:"listen"`
	Upstream              UpstreamConfig      `json:"upstream"`
	Egress                EgressConfig        `json:"egress"`
	Identity              IdentityConfig      `json:"identity"`
	Shield                ShieldConfig        `json:"shield"`
	Rules                 RulesConfig         `json:"rules"`
	Capture               CaptureConfig       `json:"capture"`
	Binaries              BinariesConfig      `json:"binaries"`
	Appearance            AppearanceConfig    `json:"appearance"`
	Remote                RemoteConfig        `json:"remote"`
	Integrations          IntegrationsConfig  `json:"integrations"`
	CloudSync             CloudSyncConfig     `json:"cloud_sync"`
	BrowserRouter         BrowserRouterConfig `json:"browser_router"`
}

// RedactedUpstream hides secrets while preserving diagnostic visibility.
type RedactedUpstream struct {
	Mode              string `json:"mode"`
	Address           string `json:"address"`
	HasCredentials    bool   `json:"has_credentials"`
	BypassVPN         bool   `json:"bypass_vpn"`
	OutboundInterface string `json:"outbound_interface,omitempty"`
	BackupMode        string `json:"backup_mode,omitempty"`
	BackupAddress     string `json:"backup_address,omitempty"`
	HasBackupCreds    bool   `json:"has_backup_credentials"`
	ClashSocket       string `json:"clash_socket,omitempty"`
	Label             string `json:"label,omitempty"`
}

type RedactedConfig struct {
	Version               int                `json:"version"`
	ActiveProfile         string             `json:"active_profile"`
	ActiveProductProfiles map[string]string  `json:"active_product_profiles,omitempty"`
	Listen                ListenConfig       `json:"listen"`
	Upstream              RedactedUpstream   `json:"upstream"`
	Egress                EgressConfig       `json:"egress"`
	Identity              IdentityConfig     `json:"identity"`
	Shield                ShieldConfig       `json:"shield"`
	Rules                 RulesConfig        `json:"rules"`
	Capture               CaptureConfig      `json:"capture"`
	Binaries              BinariesConfig     `json:"binaries"`
	Appearance            AppearanceConfig   `json:"appearance"`
	Remote                RedactedRemote      `json:"remote"`
	Integrations          IntegrationsConfig  `json:"integrations"`
	CloudSync             CloudSyncConfig     `json:"cloud_sync"`
	BrowserRouter         BrowserRouterConfig `json:"browser_router"`
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (c *Config) Redacted() RedactedConfig {
	return RedactedConfig{
		Version:               c.Version,
		ActiveProfile:         c.ActiveProfile,
		ActiveProductProfiles: cloneStringMap(c.ActiveProductProfiles),
		Listen:                c.Listen,
		Upstream: RedactedUpstream{
			Mode:              c.Upstream.Mode,
			Address:           c.Upstream.Address,
			HasCredentials:    c.Upstream.Username != "" || c.Upstream.Password != "",
			BypassVPN:         c.Upstream.ShouldBypassVPN(),
			OutboundInterface: c.Upstream.OutboundInterface,
			BackupMode:        c.Upstream.BackupMode,
			BackupAddress:     c.Upstream.BackupAddress,
			HasBackupCreds:    c.Upstream.BackupUsername != "" || c.Upstream.BackupPassword != "",
			ClashSocket:       c.Upstream.ClashSocket,
			Label:             c.Upstream.Label,
		},
		Egress:     c.Egress,
		Identity:   c.Identity,
		Shield:     c.Shield,
		Rules:      c.Rules,
		Capture:    c.Capture,
		Binaries:   c.Binaries,
		Appearance: c.Appearance,
		Remote: RedactedRemote{
			Enabled:               c.Remote.Enabled,
			RelayMode:             c.Remote.RelayMode,
			CustomRelayURL:        c.Remote.CustomRelayURL,
			HasAdminToken:         c.Remote.RelayAdminToken != "",
			MobilePort:            c.Remote.MobilePort,
			AllowMobileProxySync:  c.Remote.ShouldAllowMobileProxySync(),
			RequireMobileApproval: c.Remote.RequireMobileApproval,
			PairedDevices:         c.Remote.PairedDevices,
		},
		Integrations:  c.Integrations,
		CloudSync:     c.CloudSync,
		BrowserRouter: c.BrowserRouter,
	}
}

// HasCustomHomeEnv reports whether PEACEGATE_HOME or PEACECLAUDE_HOME overrides the data dir.
func HasCustomHomeEnv() bool {
	return strings.TrimSpace(os.Getenv("PEACEGATE_HOME")) != "" || strings.TrimSpace(os.Getenv("PEACECLAUDE_HOME")) != ""
}

func BaseDir() string {
	for _, key := range []string{"PEACEGATE_HOME", "PEACECLAUDE_HOME"} {
		if env := strings.TrimSpace(os.Getenv(key)); env != "" {
			return env
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".peaceclaude"
	}
	return filepath.Join(home, ".peaceclaude")
}

func ConfigPath() string             { return filepath.Join(BaseDir(), "config.json") }
func ProfilesDir() string            { return filepath.Join(BaseDir(), "profiles") }
func ProductProfilesDir() string     { return filepath.Join(BaseDir(), "product-profiles") }
func SharedRulesDir() string         { return filepath.Join(BaseDir(), "shared-rules") }
func LogsDir() string                { return filepath.Join(BaseDir(), "logs") }
func BackupsDir() string             { return filepath.Join(BaseDir(), "backups") }
func StateDir() string               { return filepath.Join(BaseDir(), "state") }
func RunDir() string                 { return filepath.Join(BaseDir(), "run") }
func DaemonLogPath() string          { return filepath.Join(LogsDir(), "daemon.log") }
func LeaksLogPath() string           { return filepath.Join(LogsDir(), "leaks.jsonl") }
func CaptureLogPath() string         { return filepath.Join(LogsDir(), "capture.jsonl") }
func AppLauncherLog() string         { return filepath.Join(LogsDir(), "launcher-app.log") }
func DaemonPIDPath() string          { return filepath.Join(RunDir(), "daemon.pid") }
func GeoCachePath() string           { return filepath.Join(StateDir(), "geo-cache.json") }
func PFDir() string                  { return filepath.Join(StateDir(), "pf") }
func HostIdentityPath() string       { return filepath.Join(StateDir(), "host_identity.json") }
func CloudSyncAuthPath() string      { return filepath.Join(StateDir(), "cloudsync_auth.json") }
func CloudSyncStatePath() string     { return filepath.Join(StateDir(), "cloudsync_state.json") }
func ExtensionsDir() string          { return filepath.Join(BaseDir(), "extensions") }

// NativeBrowserShieldDirFor returns the MV3 native browser shield extension directory
// under the explicit baseDir (falling back to BaseDir() only when baseDir is empty).
func NativeBrowserShieldDirFor(baseDir string) string {
	baseDir = strings.TrimSpace(baseDir)
	if baseDir == "" {
		baseDir = BaseDir()
	}
	return filepath.Join(baseDir, "extensions", "native-browser-shield")
}

func NativeBrowserShieldDir() string { return NativeBrowserShieldDirFor(BaseDir()) }

func EnsureDirs() error {
	dirs := []string{
		BaseDir(),
		ProfilesDir(),
		ProductProfilesDir(),
		SharedRulesDir(),
		LogsDir(),
		BackupsDir(),
		StateDir(),
		RunDir(),
		PFDir(),
		ExtensionsDir(),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
		_ = os.Chmod(d, 0o700)
	}
	return nil
}

func DetectClashSocket() string {
	uid := strconv.Itoa(os.Getuid())
	candidates := []string{
		filepath.Join("/var/run/clash-verge-service/users", uid, "verge-mihomo.sock"),
		"/tmp/verge/verge-mihomo.sock",
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && (fi.Mode()&os.ModeSocket != 0) {
			return p
		}
	}
	return candidates[0]
}

func detectExpectedIPFromHost() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(home, ".local/share/claude-egress/expected_ip"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func defaultClaudeDesktopPath() string {
	switch runtime.GOOS {
	case "windows":
		if localApp := strings.TrimSpace(os.Getenv("LocalAppData")); localApp != "" {
			return filepath.Join(localApp, "AnthropicClaude", "claude.exe")
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "AppData", "Local", "AnthropicClaude", "claude.exe")
	case "linux":
		for _, cand := range []string{"/usr/bin/claude-desktop", "/opt/Claude/claude-desktop"} {
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
		return "/usr/bin/claude-desktop"
	default:
		return "/Applications/Claude.app"
	}
}

func Default() *Config {
	expectedIP := detectExpectedIPFromHost()
	autoHeal := true
	return &Config{
		Version:       CurrentVersion,
		ActiveProfile: "default",
		Listen: ListenConfig{
			BindAddr:       "127.0.0.1",
			HTTPPort:       18897,
			SOCKS5Port:     18898,
			ControlPort:    18899,
			VMProxyEnabled: false,
			VMProxyBind:    "192.168.64.1",
			VMProxySubnets: []string{"192.168.64.0/24"},
		},
		Upstream: UpstreamConfig{
			Mode:        "local-proxy",
			Address:     "127.0.0.1:7897",
			ClashSocket: DetectClashSocket(),
			Label:       "Local Clash Verge / Webshare Static IP",
		},
		Egress: EgressConfig{
			ExpectedIP:            expectedIP,
			AllowedCountries:      []string{"US"},
			ProbeIntervalSec:      45,
			BadIntervalSec:        5,
			ProbeTimeoutSec:       12,
			FailClosed:            true,
			SkipProbeDuringSSE:    true,
			StrictDomainIsolation: false,
		},
		Identity: IdentityConfig{
			SyncTimezone:          true,
			Timezone:              "",
			Language:              "en-US",
			Locale:                "en_US.UTF-8",
			StripHostAnthropicEnv: true,
			DisableDesktopQUIC:    true,
			BlockDesktopLocalDNS:  true,
			AutoPeaceDesktop:      true,
			SingleActiveDesktop:   true,
		},
		Shield: ShieldConfig{
			TelemetryShield:      true,
			BlockPrivateTargets:  false,
			AllowCorporateDirect: true,
			DesktopProxyMode:     "pac",
			CorporateDomains:     []string{},
			ExtraBlockedDomains:  []string{},
			ExtraClaudeDomains:   []string{},
			EnabledProviderPacks: []string{"claude"},
			AutoHeal:             &autoHeal,
		},
		Rules: RulesConfig{
			SharedEnabled: true,
			SyncItems:     []string{"CLAUDE.md", "skills", "agents", "hooks"},
		},
		Capture: CaptureConfig{
			Enabled:    false,
			MaxEntries: 500,
		},
		Binaries: BinariesConfig{
			ClaudeCLIPath:    "",
			ClaudeDesktopApp: defaultClaudeDesktopPath(),
			LoginBrowserApp:  "",
		},
		Appearance: AppearanceConfig{
			ThemeMode:      "dark",
			PresetLight:    "paper",
			PresetDark:     "obsidian",
			SurfaceTexture: "none",
			UIFontSize:     14,
			CodeFontSize:   12,
		},
		Remote: RemoteConfig{
			Enabled:    false,
			RelayMode:  "lan",
			MobilePort: 18900,
		},
		CloudSync: CloudSyncConfig{
			Provider:        "github",
			RepoName:        "peaceclaude-sync",
			Branch:          "main",
			SyncIntervalSec: 300,
		},
	}
}

func (c *Config) Normalize() {
	def := Default()
	if c.Version == 0 {
		c.Version = CurrentVersion
	}
	if strings.TrimSpace(c.ActiveProfile) == "" {
		c.ActiveProfile = "default"
	}
	if c.Listen.BindAddr == "" {
		c.Listen.BindAddr = def.Listen.BindAddr
	}
	if c.Listen.HTTPPort <= 0 {
		c.Listen.HTTPPort = def.Listen.HTTPPort
	}
	if c.Listen.SOCKS5Port <= 0 {
		c.Listen.SOCKS5Port = def.Listen.SOCKS5Port
	}
	if c.Listen.ControlPort <= 0 {
		c.Listen.ControlPort = def.Listen.ControlPort
	}
	if len(c.Listen.VMProxySubnets) == 0 {
		c.Listen.VMProxySubnets = def.Listen.VMProxySubnets
	}
	if c.Upstream.Mode == "" {
		c.Upstream.Mode = def.Upstream.Mode
	}
	if c.Upstream.Address == "" {
		c.Upstream.Address = def.Upstream.Address
	}
	if c.Upstream.ClashSocket == "" {
		c.Upstream.ClashSocket = DetectClashSocket()
	}
	if c.Egress.ProbeIntervalSec <= 0 {
		c.Egress.ProbeIntervalSec = def.Egress.ProbeIntervalSec
	}
	if c.Egress.BadIntervalSec <= 0 {
		c.Egress.BadIntervalSec = def.Egress.BadIntervalSec
	}
	if c.Egress.ProbeTimeoutSec <= 0 {
		c.Egress.ProbeTimeoutSec = def.Egress.ProbeTimeoutSec
	}
	if c.Identity.Language == "" {
		c.Identity.Language = def.Identity.Language
	}
	if c.Identity.Locale == "" {
		c.Identity.Locale = def.Identity.Locale
	}
	if len(c.Rules.SyncItems) == 0 {
		c.Rules.SyncItems = def.Rules.SyncItems
	}
	if c.Capture.MaxEntries <= 0 {
		c.Capture.MaxEntries = def.Capture.MaxEntries
	}
	if c.Binaries.ClaudeDesktopApp == "" {
		c.Binaries.ClaudeDesktopApp = def.Binaries.ClaudeDesktopApp
	}
	if c.Appearance.ThemeMode != "light" && c.Appearance.ThemeMode != "dark" && c.Appearance.ThemeMode != "system" {
		c.Appearance.ThemeMode = def.Appearance.ThemeMode
	}
	if c.Appearance.PresetLight == "" {
		c.Appearance.PresetLight = def.Appearance.PresetLight
	}
	if c.Appearance.PresetDark == "" {
		c.Appearance.PresetDark = def.Appearance.PresetDark
	}
	c.Appearance.SurfaceTexture = NormalizeSurfaceTexture(c.Appearance.SurfaceTexture)
	if c.Appearance.UIFontSize < 12 || c.Appearance.UIFontSize > 20 {
		c.Appearance.UIFontSize = def.Appearance.UIFontSize
	}
	if c.Appearance.CodeFontSize < 11 || c.Appearance.CodeFontSize > 18 {
		c.Appearance.CodeFontSize = def.Appearance.CodeFontSize
	}
	switch c.Remote.RelayMode {
	case "lan", "custom", "official":
	default:
		c.Remote.RelayMode = def.Remote.RelayMode
	}
	if c.Remote.MobilePort < 1024 || c.Remote.MobilePort > 65535 {
		c.Remote.MobilePort = def.Remote.MobilePort
	}
	c.Shield.DesktopProxyMode = strings.ToLower(strings.TrimSpace(c.Shield.DesktopProxyMode))
	if c.Shield.DesktopProxyMode == "" {
		c.Shield.DesktopProxyMode = "pac"
	}
	if c.Shield.ArcProtectedProfiles != nil {
		c.Shield.ArcProtectedProfiles = NormalizeArcProtectedProfiles(c.Shield.ArcProtectedProfiles)
	}
	if strings.TrimSpace(c.Shield.PACFallbackProxy) == "" {
		c.Shield.PACFallbackProxy = ""
	} else if norm, err := NormalizeLoopbackProxyAddr(c.Shield.PACFallbackProxy); err == nil {
		c.Shield.PACFallbackProxy = norm
	}
	c.normalizeActiveProductProfiles()
	c.normalizeProviderPacks()
	c.CloudSync.Provider = strings.ToLower(strings.TrimSpace(c.CloudSync.Provider))
	if c.CloudSync.Provider == "" {
		c.CloudSync.Provider = "github"
	}
	c.CloudSync.RepoName = c.CloudSync.EffectiveRepoName()
	c.CloudSync.Branch = c.CloudSync.EffectiveBranch()
	c.CloudSync.SyncIntervalSec = c.CloudSync.EffectiveIntervalSec()
	// Hard anti-recursion guard: never allow PeaceClaude itself as the fallback browser.
	if strings.EqualFold(strings.TrimSpace(c.BrowserRouter.FallbackBrowserBundle), "com.peaceclaude.launcher.app") {
		c.BrowserRouter.FallbackBrowserBundle = ""
		c.BrowserRouter.FallbackBrowserApp = ""
		c.BrowserRouter.FallbackBrowserName = ""
	}
	if len(c.BrowserRouter.ExtraIsolatedDomains) > 0 {
		cleaned := make([]string, 0, len(c.BrowserRouter.ExtraIsolatedDomains))
		seen := map[string]bool{}
		for _, raw := range c.BrowserRouter.ExtraIsolatedDomains {
			d := strings.ToLower(strings.TrimSpace(raw))
			d = strings.TrimPrefix(strings.TrimPrefix(d, "*."), ".")
			if d != "" && !seen[d] {
				seen[d] = true
				cleaned = append(cleaned, d)
			}
		}
		c.BrowserRouter.ExtraIsolatedDomains = cleaned
	}
}

// NormalizeLoopbackProxyAddr validates and canonicalizes an optional loopback HTTP proxy address
// ("127.0.0.1:PORT", "localhost:PORT", or "[::1]:PORT") so it is safe to embed in PAC scripts.
func NormalizeLoopbackProxyAddr(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "http://"):
		s = s[len("http://"):]
	case strings.HasPrefix(lower, "https://"):
		s = s[len("https://"):]
	case strings.Contains(s, "://"):
		return "", errors.New("unsupported scheme; use host:port (e.g. 127.0.0.1:7897)")
	}
	s = strings.TrimRight(s, "/")
	if strings.ContainsAny(s, "/?#@;\"'\\\r\n\t ") {
		return "", errors.New("must be a plain loopback host:port without path, credentials, or quotes")
	}
	host, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return "", fmt.Errorf("invalid host:port %q: %w", raw, err)
	}
	host = strings.ToLower(strings.TrimSpace(host))
	switch host {
	case "127.0.0.1", "localhost", "::1":
	default:
		return "", fmt.Errorf("host %q must be loopback (127.0.0.1, localhost, or ::1)", host)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return "", fmt.Errorf("port %q out of range [1,65535]", portStr)
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}

// NormalizeSurfaceTexture normalizes surface texture names against the 6 supported presets.
func NormalizeSurfaceTexture(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "glass", "droplets", "wood", "marble", "linen-weave":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "none"
	}
}

// NormalizeArcProtectedProfiles keeps only valid Chromium profile directory names ("Default" or "Profile <n>").
func NormalizeArcProtectedProfiles(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, raw := range in {
		clean := strings.TrimSpace(raw)
		if clean == "" {
			continue
		}
		if strings.EqualFold(clean, "default") {
			clean = "Default"
		} else if len(clean) > len("Profile ") && strings.EqualFold(clean[:len("Profile ")], "Profile ") {
			numPart := strings.TrimSpace(clean[len("Profile "):])
			n, err := strconv.Atoi(numPart)
			if err != nil || n <= 0 {
				continue
			}
			clean = "Profile " + strconv.Itoa(n)
		} else {
			continue
		}
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

func (c *Config) normalizeActiveProductProfiles() {
	if len(c.ActiveProductProfiles) == 0 {
		c.ActiveProductProfiles = nil
		return
	}
	cleaned := make(map[string]string, 3)
	for _, prod := range []string{"codex", "gemini", "antigravity"} {
		for k, v := range c.ActiveProductProfiles {
			if strings.EqualFold(strings.TrimSpace(k), prod) {
				val := strings.TrimSpace(v)
				if val != "" && !strings.EqualFold(val, "default") {
					cleaned[prod] = val
				}
			}
		}
	}
	if len(cleaned) == 0 {
		c.ActiveProductProfiles = nil
		return
	}
	c.ActiveProductProfiles = cleaned
}

// providerPackProbes maps a pack id to legacy extra_claude_domains hints so that older
// configs that listed those domains manually are upgraded to the matching pack.
var providerPackProbes = map[string][]string{
	"openai":      {"openai.com", "chatgpt.com"},
	"antigravity": {"antigravity.google", "cloudcode-pa.googleapis.com"},
	"gemini":      {"gemini.google.com", "aistudio.google.com", "generativelanguage.googleapis.com"},
	"cursor":      {"cursor.com", "cursor.sh"},
}

var providerPackOrder = []string{"claude", "openai", "antigravity", "gemini", "cursor"}

func (c *Config) normalizeProviderPacks() {
	set := map[string]bool{"claude": true}
	for _, raw := range c.Shield.EnabledProviderPacks {
		id := strings.ToLower(strings.TrimSpace(raw))
		if _, ok := providerPackProbes[id]; ok {
			set[id] = true
		}
	}
	out := make([]string, 0, len(set))
	for _, id := range providerPackOrder {
		if set[id] {
			out = append(out, id)
		}
	}
	c.Shield.EnabledProviderPacks = out
}

// inferProviderPacksFromExtras upgrades legacy configs (no enabled_provider_packs key) whose
// extra_claude_domains already list another AI provider's hosts. It runs once, inside Load.
func (c *Config) inferProviderPacksFromExtras() {
	for id, probes := range providerPackProbes {
		for _, d := range c.Shield.ExtraClaudeDomains {
			clean := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "*."), ".")
			for _, probe := range probes {
				if clean == probe {
					c.Shield.EnabledProviderPacks = append(c.Shield.EnabledProviderPacks, id)
				}
			}
		}
	}
}

func (c *Config) Validate() error {
	switch c.Upstream.Mode {
	case "local-proxy", "direct-socks5", "direct-http":
	default:
		return fmt.Errorf("unsupported upstream.mode %q (want local-proxy|direct-socks5|direct-http)", c.Upstream.Mode)
	}
	switch strings.ToLower(strings.TrimSpace(c.Shield.DesktopProxyMode)) {
	case "", "pac", "proxy":
	default:
		return fmt.Errorf("unsupported shield.desktop_proxy_mode %q (want pac|proxy)", c.Shield.DesktopProxyMode)
	}
	if strings.TrimSpace(c.Upstream.Address) == "" {
		return errors.New("upstream.address must not be empty")
	}
	for name, port := range map[string]int{
		"listen.http_port":    c.Listen.HTTPPort,
		"listen.socks5_port":  c.Listen.SOCKS5Port,
		"listen.control_port": c.Listen.ControlPort,
	} {
		if port < 1024 || port > 65535 {
			return fmt.Errorf("%s out of range [1024,65535]: %d", name, port)
		}
	}
	if c.Listen.HTTPPort == c.Listen.SOCKS5Port || c.Listen.HTTPPort == c.Listen.ControlPort || c.Listen.SOCKS5Port == c.Listen.ControlPort {
		return errors.New("listen ports (http, socks5, control) must be distinct")
	}
	if strings.TrimSpace(c.Shield.PACFallbackProxy) != "" {
		norm, err := NormalizeLoopbackProxyAddr(c.Shield.PACFallbackProxy)
		if err != nil {
			return fmt.Errorf("shield.pac_fallback_proxy: %w", err)
		}
		_, portStr, _ := net.SplitHostPort(norm)
		if p, perr := strconv.Atoi(portStr); perr == nil {
			if p == c.Listen.HTTPPort || p == c.Listen.SOCKS5Port || p == c.Listen.ControlPort {
				return fmt.Errorf("shield.pac_fallback_proxy port %d must not collide with PeaceClaude listen ports", p)
			}
		}
	}
	return nil
}

func (c *Config) HTTPProxyAddr() string {
	return fmt.Sprintf("%s:%d", c.Listen.BindAddr, c.Listen.HTTPPort)
}

func (c *Config) SOCKS5ProxyAddr() string {
	return fmt.Sprintf("%s:%d", c.Listen.BindAddr, c.Listen.SOCKS5Port)
}

func (c *Config) ControlAddr() string {
	return fmt.Sprintf("%s:%d", c.Listen.BindAddr, c.Listen.ControlPort)
}

func (c *Config) ControlURL() string {
	return fmt.Sprintf("http://%s", c.ControlAddr())
}

func (c *Config) HTTPProxyURL() string {
	return fmt.Sprintf("http://%s", c.HTTPProxyAddr())
}

func (c *Config) SOCKS5ProxyURL() string {
	return fmt.Sprintf("socks5h://%s", c.SOCKS5ProxyAddr())
}

func (c *Config) EffectiveDesktopProxyMode() string {
	if c != nil && strings.EqualFold(strings.TrimSpace(c.Shield.DesktopProxyMode), "proxy") {
		return "proxy"
	}
	return "pac"
}

func (c *Config) DesktopPACURL() string {
	return c.ControlURL() + "/peaceclaude.pac?mode=desktop"
}

func (c *Config) LoginBrowserPACURL() string {
	return c.ControlURL() + "/peaceclaude.pac?mode=login"
}

func Load() (*Config, error) {
	if err := EnsureDirs(); err != nil {
		return nil, err
	}
	p := ConfigPath()
	raw, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		cfg := Default()
		if err := Save(cfg); err != nil {
			return nil, err
		}
		return cfg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", p, err)
	}
	cfg := Default()
	if err := json.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", p, err)
	}
	if !strings.Contains(string(raw), `"enabled_provider_packs"`) {
		cfg.inferProviderPacksFromExtras()
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func Save(cfg *Config) error {
	if cfg == nil {
		return errors.New("config is nil")
	}
	if err := EnsureDirs(); err != nil {
		return err
	}
	return SaveTo(ConfigPath(), cfg)
}

// SaveTo atomically writes cfg to path using a unique temporary file in the target directory.
func SaveTo(path string, cfg *Config) error {
	if cfg == nil {
		return errors.New("config is nil")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir %s: %w", dir, err)
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	f, err := os.CreateTemp(dir, ".config-*.json.tmp")
	if err != nil {
		return fmt.Errorf("create config tmp: %w", err)
	}
	tmp := f.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		return fmt.Errorf("chmod config tmp: %w", err)
	}
	if _, err := f.Write(raw); err != nil {
		return fmt.Errorf("write config tmp: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close config tmp: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	renamed = true
	return nil
}
