package cloudsync

import (
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

const (
	ManifestSchemaVersion = 1
	ManifestPath          = "manifest.json"
	UpstreamVaultPath     = "vault/upstream.enc.json"
	MaxRuleFileBytes      = 256 * 1024
)

// AuthState persists the user's GitHub login and optional persisted E2EE derived key
// inside ~/.peaceclaude/state/cloudsync_auth.json (0600).
// Never serialize raw secrets directly to HTTP responses.
type AuthState struct {
	Provider       string    `json:"provider"` // "github"
	AuthMethod     string    `json:"auth_method"` // "device_flow" | "gh_cli" | "pat"
	Login          string    `json:"login"`
	DisplayName    string    `json:"display_name,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Email          string    `json:"email,omitempty"`
	AccessToken           string    `json:"access_token"`
	ClientID              string    `json:"client_id,omitempty"`
	RefreshToken          string    `json:"refresh_token,omitempty"`
	TokenExpiresAt        time.Time `json:"token_expires_at,omitempty"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at,omitempty"`
	GHAccount             string    `json:"gh_account,omitempty"`
	RepoOwner             string    `json:"repo_owner"`
	RepoName       string    `json:"repo_name"`
	RepoPrivate    bool      `json:"repo_private"`
	RepoHTMLURL    string    `json:"repo_html_url,omitempty"`
	Branch         string    `json:"branch"`
	VaultKeyB64    string    `json:"vault_key_b64,omitempty"`
	VaultSaltB64   string    `json:"vault_salt_b64,omitempty"`
	VaultKDFIter   int       `json:"vault_kdf_iter,omitempty"`
	VaultPersisted bool      `json:"vault_persisted,omitempty"`
	LoggedInAt     time.Time `json:"logged_in_at"`
}

// RedactedAuth exposes non-secret session metadata for API/CLI/UI consumers.
type RedactedAuth struct {
	LoggedIn       bool      `json:"logged_in"`
	Provider       string    `json:"provider,omitempty"`
	AuthMethod     string    `json:"auth_method,omitempty"`
	Login          string    `json:"login,omitempty"`
	DisplayName    string    `json:"display_name,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Email          string    `json:"email,omitempty"`
	RepoOwner      string    `json:"repo_owner,omitempty"`
	RepoName       string    `json:"repo_name,omitempty"`
	RepoPrivate    bool      `json:"repo_private"`
	RepoHTMLURL    string    `json:"repo_html_url,omitempty"`
	Branch                string    `json:"branch,omitempty"`
	VaultPersisted        bool      `json:"vault_persisted"`
	LoggedInAt            time.Time `json:"logged_in_at,omitempty"`
	HasRefreshToken       bool      `json:"has_refresh_token"`
	TokenExpiresAt        time.Time `json:"token_expires_at,omitempty"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at,omitempty"`
	SessionDurability     string    `json:"session_durability,omitempty"` // "auto_refresh" | "long_lived" | "short_lived"
	GHAccount             string    `json:"gh_account,omitempty"`
}

func (a *AuthState) Redacted() RedactedAuth {
	if a == nil || a.AccessToken == "" || a.Login == "" {
		return RedactedAuth{LoggedIn: false}
	}
	durability := "long_lived"
	if a.RefreshToken != "" {
		durability = "auto_refresh"
	} else if !a.TokenExpiresAt.IsZero() && time.Until(a.TokenExpiresAt) < 30*24*time.Hour {
		durability = "short_lived"
	}
	return RedactedAuth{
		LoggedIn:              true,
		Provider:              a.Provider,
		AuthMethod:            a.AuthMethod,
		Login:                 a.Login,
		DisplayName:           a.DisplayName,
		AvatarURL:             a.AvatarURL,
		Email:                 a.Email,
		RepoOwner:             a.RepoOwner,
		RepoName:              a.RepoName,
		RepoPrivate:           a.RepoPrivate,
		RepoHTMLURL:           a.RepoHTMLURL,
		Branch:                a.Branch,
		VaultPersisted:        a.VaultPersisted,
		LoggedInAt:            a.LoggedInAt,
		HasRefreshToken:       a.RefreshToken != "",
		TokenExpiresAt:        a.TokenExpiresAt,
		RefreshTokenExpiresAt: a.RefreshTokenExpiresAt,
		SessionDurability:     durability,
		GHAccount:             a.GHAccount,
	}
}

// Manifest is stored at manifest.json in the private sync repository.
type Manifest struct {
	SchemaVersion int            `json:"schema_version"`
	OwnerLogin    string         `json:"owner_login"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	UpdatedByHost string         `json:"updated_by_host,omitempty"`
	VaultCanary   *VaultEnvelope `json:"vault_canary,omitempty"`
}

// DeviceEnvCheck summarizes local host security/environment state synced to devices/<host_id>.json.
type DeviceEnvCheck struct {
	GateOpen           bool              `json:"gate_open"`
	EgressIP           string            `json:"egress_ip,omitempty"`
	EgressCountry      string            `json:"egress_country,omitempty"`
	EgressCity         string            `json:"egress_city,omitempty"`
	EffectiveTimezone  string            `json:"effective_timezone,omitempty"`
	EffectiveLanguage  string            `json:"effective_language,omitempty"`
	ExpectedIP         string            `json:"expected_ip,omitempty"`
	UpstreamMode       string            `json:"upstream_mode,omitempty"`
	SystemPACEnabled   bool              `json:"system_pac_enabled"`
	PACMatchesPeace    bool              `json:"pac_matches_peace"`
	PFShieldInstalled  bool              `json:"pf_shield_installed"`
	ClashDetected      bool              `json:"clash_detected"`
	CorporateVPNActive bool              `json:"corporate_vpn_active"`
	HasClaudeCLI       bool              `json:"has_claude_cli"`
	HasDesktopApp      bool              `json:"has_desktop_app"`
	HasLoginBrowser    bool              `json:"has_login_browser"`
	CLIVersions        map[string]string `json:"cli_versions,omitempty"`
}

// DeviceSnapshot represents one workstation enrolled under the user's GitHub account.
type DeviceSnapshot struct {
	HostID        string         `json:"host_id"`
	DeviceName    string         `json:"device_name"`
	OS            string         `json:"os"`
	Arch          string         `json:"arch"`
	AppVersion    string         `json:"app_version"`
	ActiveProfile string         `json:"active_profile"`
	Profiles      []string       `json:"profiles,omitempty"`
	Env           DeviceEnvCheck `json:"env"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// EnvDiffItem highlights notable environment differences across enrolled devices.
type EnvDiffItem struct {
	Severity string `json:"severity"` // "warn" | "info"
	Code     string `json:"code"`     // "egress_ip_mismatch" | "os_mismatch" | "pac_missing" | "pf_missing" | "corp_vpn"
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	HostID   string `json:"host_id,omitempty"`
}

// RemoteProfileMeta stores non-secret profile config and app-layer identity fingerprints.
type RemoteProfileMeta struct {
	Name               string              `json:"name"`
	DisplayName        string              `json:"display_name,omitempty"`
	AvatarID           string              `json:"avatar_id,omitempty"`
	Note               string              `json:"note,omitempty"`
	ExpectedIP         string              `json:"expected_ip,omitempty"`
	Timezone           string              `json:"timezone,omitempty"`
	Language           string              `json:"language,omitempty"`
	ManualPlan         string              `json:"manual_plan,omitempty"`
	ManualRegisteredAt string              `json:"manual_registered_at,omitempty"`
	ManualLocked       bool                `json:"manual_locked,omitempty"`
	Fingerprint        profile.Fingerprint `json:"fingerprint"`
	HasCLICredsVault   bool                `json:"has_cli_creds_vault,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	UpdatedByHost      string              `json:"updated_by_host,omitempty"`
	UpdatedByDevice    string              `json:"updated_by_device,omitempty"`
}

// ProfileLease tracks which device currently claims active usage of a shared profile
// to warn users before dual-active OAuth refresh token collisions happen.
type ProfileLease struct {
	Profile    string    `json:"profile"`
	HostID     string    `json:"host_id"`
	DeviceName string    `json:"device_name"`
	EgressIP   string    `json:"egress_ip,omitempty"`
	ClaimedAt  time.Time `json:"claimed_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// UpstreamVaultPayload is encrypted as vault/upstream.enc.json.
type UpstreamVaultPayload struct {
	Upstream       config.UpstreamConfig `json:"upstream"`
	ExpectedIP     string                `json:"expected_ip,omitempty"`
	AllowedCountry []string              `json:"allowed_countries,omitempty"`
	UpdatedAt      time.Time             `json:"updated_at"`
	UpdatedByHost  string                `json:"updated_by_host,omitempty"`
}

// CLICredsVaultPayload is encrypted as vault/profiles/<name>-cli.enc.json.
type CLICredsVaultPayload struct {
	Profile         string    `json:"profile"`
	CredentialsJSON string    `json:"credentials_json"`
	UpdatedAt       time.Time `json:"updated_at"`
	UpdatedByHost   string    `json:"updated_by_host,omitempty"`
}

// LocalSyncState caches the latest synced metadata on disk (never holds secrets).
type LocalSyncState struct {
	LastSyncAt    time.Time           `json:"last_sync_at,omitempty"`
	LastDirection string              `json:"last_direction,omitempty"`
	LastError     string              `json:"last_error,omitempty"`
	HasCanary     bool                `json:"has_canary"`
	Devices       []DeviceSnapshot    `json:"devices,omitempty"`
	Profiles      []RemoteProfileMeta `json:"profiles,omitempty"`
	Leases        []ProfileLease      `json:"leases,omitempty"`
	EnvDiffs      []EnvDiffItem       `json:"env_diffs,omitempty"`
	LastReport    *SyncReport         `json:"last_report,omitempty"`
}

type SyncOptions struct {
	Direction       string // "both" | "push" | "pull"
	ClaimActive     bool
	ForceApplyIDs   bool
}

type SyncReport struct {
	StartedAt        time.Time `json:"started_at"`
	FinishedAt       time.Time `json:"finished_at"`
	Direction        string    `json:"direction"`
	RepoFullName     string    `json:"repo_full_name"`
	DevicesCount     int       `json:"devices_count"`
	ProfilesPushed   []string  `json:"profiles_pushed,omitempty"`
	ProfilesPulled   []string  `json:"profiles_pulled,omitempty"`
	AppIDsApplied    []string  `json:"app_ids_applied,omitempty"`
	UpstreamSynced   string    `json:"upstream_synced,omitempty"` // "" | "pushed" | "pulled" | "unchanged" | "locked"
	CLICredsPushed   []string  `json:"cli_creds_pushed,omitempty"`
	CLICredsPulled   []string  `json:"cli_creds_pulled,omitempty"`
	RulesPushed      []string  `json:"rules_pushed,omitempty"`
	RulesPulled      []string  `json:"rules_pulled,omitempty"`
	LeasesCount      int       `json:"leases_count"`
	Warnings         []string  `json:"warnings,omitempty"`
	UpstreamConfig   *UpstreamVaultPayload `json:"-"`
}

type PendingDeviceFlow struct {
	DeviceCode      string    `json:"-"`
	UserCode        string    `json:"user_code"`
	VerificationURI string    `json:"verification_uri"`
	IntervalSec     int       `json:"interval_sec"`
	NextPollAt      time.Time `json:"next_poll_at,omitempty"`
	ExpiresAt       time.Time `json:"expires_at"`
}

// CloudStatus is the safe redacted view served by GET /api/cloud/status.
type CloudStatus struct {
	HostID          string                 `json:"host_id"`
	DeviceName      string                 `json:"device_name"`
	Auth            RedactedAuth           `json:"auth"`
	Config          config.CloudSyncConfig `json:"config"`
	VaultUnlocked   bool                   `json:"vault_unlocked"`
	VaultHasCanary  bool                   `json:"vault_has_canary"`
	Syncing         bool                   `json:"syncing"`
	GHCLIAvailable  bool                   `json:"gh_cli_available"`
	GHAccounts      []string               `json:"gh_accounts,omitempty"`
	LastSyncAt      time.Time              `json:"last_sync_at,omitempty"`
	LastError       string                 `json:"last_error,omitempty"`
	Devices         []DeviceSnapshot       `json:"devices"`
	Profiles        []RemoteProfileMeta    `json:"profiles"`
	Leases          []ProfileLease         `json:"leases"`
	EnvDiffs        []EnvDiffItem          `json:"env_diffs"`
	LastReport      *SyncReport            `json:"last_report,omitempty"`
	PendingFlow     *PendingDeviceFlow     `json:"pending_flow,omitempty"`
}

// CloudSummary is a lightweight redacted summary embedded in /api/status.
type CloudSummary struct {
	LoggedIn      bool      `json:"logged_in"`
	Login         string    `json:"login,omitempty"`
	RepoFullName  string    `json:"repo_full_name,omitempty"`
	VaultUnlocked bool      `json:"vault_unlocked"`
	DevicesCount   int       `json:"devices_count"`
	Conflicts      int       `json:"conflicts"`
	EgressMismatch bool      `json:"egress_mismatch,omitempty"`
	LastSyncAt     time.Time `json:"last_sync_at,omitempty"`
	LastError      string    `json:"last_error,omitempty"`
}
