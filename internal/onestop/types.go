// Package onestop orchestrates one-stop detection, official signed desktop app
// installation, CLI installation, provider packs, isolation directories, privacy
// hardening, smart browser routing, and workbench integration for AI products.
package onestop

import "strings"

const (
	ProductClaude      = "claude"
	ProductCodex       = "codex"
	ProductAntigravity = "antigravity"
	ProductCursor      = "cursor"
)

// AllProducts defines the canonical display and execution order.
var AllProducts = []string{ProductClaude, ProductCodex, ProductAntigravity, ProductCursor}

// ParseProduct normalizes user aliases into a canonical onestop product ID.
func ParseProduct(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))) {
	case "claude", "claude-code", "anthropic":
		return ProductClaude, true
	case "codex", "openai", "gpt", "chatgpt", "openai-codex":
		return ProductCodex, true
	case "antigravity", "agy", "google-antigravity":
		return ProductAntigravity, true
	case "cursor", "grok-build":
		return ProductCursor, true
	default:
		return "", false
	}
}

// Options controls which stages are included in a one-stop setup job.
type Options struct {
	InstallDesktop      bool `json:"install_desktop"`
	InstallCLI          bool `json:"install_cli"`
	EnablePack          bool `json:"enable_pack"`
	SetupIsolation      bool `json:"setup_isolation"`
	ApplyPrivacy        bool `json:"apply_privacy"`
	EnableBrowserRouter bool `json:"enable_browser_router"`
	WireWorkbenches     bool `json:"wire_workbenches"`
}

// DefaultOptions returns the recommended all-on option set.
func DefaultOptions() Options {
	return Options{
		InstallDesktop:      true,
		InstallCLI:          true,
		EnablePack:          true,
		SetupIsolation:      true,
		ApplyPrivacy:        true,
		EnableBrowserRouter: true,
		WireWorkbenches:     true,
	}
}

// DesktopStatus describes a locally detected official AI desktop application.
type DesktopStatus struct {
	Installed         bool   `json:"installed"`
	Version           string `json:"version,omitempty"`
	Path              string `json:"path,omitempty"`
	AppName           string `json:"app_name"`
	Supported         bool   `json:"supported"`
	UnsupportedReason string `json:"unsupported_reason,omitempty"`
	OfficialURL       string `json:"official_url"`
	TeamID            string `json:"team_id,omitempty"`
}

// ProductConfigState reflects PeaceClaude-side configuration readiness for a product.
type ProductConfigState struct {
	PackID         string `json:"pack_id"`
	PackEnabled    bool   `json:"pack_enabled"`
	IsolationReady bool   `json:"isolation_ready"`
	PrivacyReady   bool   `json:"privacy_ready"`
	RouterReady    bool   `json:"router_ready"`
}

// CatalogItem summarizes one AI product in the one-stop setup modal and matrix badges.
type CatalogItem struct {
	ID                       string `json:"id"`
	Name                     string `json:"name"`
	Subtitle                 string `json:"subtitle"`
	PackID                   string `json:"pack_id"`
	PackEnabled              bool   `json:"pack_enabled"`
	PackRequired             bool   `json:"pack_required"`
	DesktopAppName           string `json:"desktop_app_name"`
	DesktopInstalled         bool   `json:"desktop_installed"`
	DesktopVersion           string `json:"desktop_version,omitempty"`
	DesktopPath              string `json:"desktop_path,omitempty"`
	DesktopSupported         bool   `json:"desktop_supported"`
	DesktopUnsupportedReason string `json:"desktop_unsupported_reason,omitempty"`
	HasCLI                   bool   `json:"has_cli"`
	CLIInstalled             bool   `json:"cli_installed"`
	CLIVersion               string `json:"cli_version,omitempty"`
	CLICommand               string `json:"cli_command,omitempty"`
	CLIPackage               string `json:"cli_package,omitempty"`
	IsolationReady           bool   `json:"isolation_ready"`
	PrivacyReady             bool   `json:"privacy_ready"`
	RouterReady              bool   `json:"router_ready"`
	Ready                    bool   `json:"ready"`
	OfficialDownloadURL      string `json:"official_download_url"`
}

type StepStatus string

const (
	StepPending     StepStatus = "pending"
	StepRunning     StepStatus = "running"
	StepDone        StepStatus = "done"
	StepSkipped     StepStatus = "skipped"
	StepNeedsAction StepStatus = "needs_action"
	StepFailed      StepStatus = "failed"
)

// SetupStep represents a single step executed inside a one-stop setup job.
type SetupStep struct {
	ID          string     `json:"id"`
	Product     string     `json:"product,omitempty"`
	ProductName string     `json:"product_name,omitempty"`
	Kind        string     `json:"kind"` // enable_pack | desktop | cli | isolation | privacy | cli_wrapper | browser_router | workbenches
	Title       string     `json:"title"`
	Status      StepStatus `json:"status"`
	Detail      string     `json:"detail,omitempty"`
	Percent     int        `json:"percent"`
	DurationMs  int64      `json:"duration_ms,omitempty"`
	Error       string     `json:"error,omitempty"`
	ActionURL   string     `json:"action_url,omitempty"`
	ActionLabel string     `json:"action_label,omitempty"`
}

// LogEntry records one sanitized chronological event during a job.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"` // info | ok | warn | error
	Message   string `json:"message"`
}

// StartRequest specifies which products and stages to run.
type StartRequest struct {
	Products []string `json:"products"`
	Options  *Options `json:"options,omitempty"`
}

// JobSnapshot is the full serializable state returned by /api/onestop/status.
type JobSnapshot struct {
	ID          string      `json:"id,omitempty"`
	Status      string      `json:"status"` // idle | running | done | partial | failed | canceled
	Products    []string    `json:"products"`
	Options     Options     `json:"options"`
	StartedAt   string      `json:"started_at,omitempty"`
	FinishedAt  string      `json:"finished_at,omitempty"`
	Percent     int         `json:"percent"`
	CurrentStep string      `json:"current_step,omitempty"`
	Summary     string      `json:"summary,omitempty"`
	Steps       []SetupStep `json:"steps"`
	Logs        []LogEntry  `json:"logs"`
}

// InstallResult holds the outcome of a desktop app or CLI installation attempt.
type InstallResult struct {
	Installed bool
	Skipped   bool
	Version   string
	Path      string
	Source    string
	Message   string
}
