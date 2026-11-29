package integrations

import (
	"fmt"
	"slices"
	"strings"

	"peaceclaude/internal/config"
)

// Status inspects all clients (read-only).
func Status(cfg *config.Config, opts EnvOptions) []ClientStatus {
	return []ClientStatus{
		InspectClaudeCLI(cfg, opts),
		InspectOrca(cfg, opts),
		InspectT3Code(cfg, opts),
	}
}

func Apply(cfg *config.Config, opts EnvOptions, client ClientID, ao ApplyOptions) ApplyResult {
	switch client {
	case ClientClaudeCLI:
		return ApplyClaudeCLI(cfg, opts)
	case ClientOrca:
		return ApplyOrca(cfg, opts, ao)
	case ClientT3Code:
		return ApplyT3Code(cfg, opts, ao)
	}
	return ApplyResult{Client: client, Message: fmt.Sprintf("未知客户端 %q", client)}
}

func Rollback(opts EnvOptions, client ClientID, restart bool) ApplyResult {
	return RollbackWithConfig(nil, opts, client, restart)
}

func RollbackWithConfig(cfg *config.Config, opts EnvOptions, client ClientID, restart bool) ApplyResult {
	switch client {
	case ClientClaudeCLI:
		return RollbackClaudeCLIWithConfig(cfg, opts)
	case ClientOrca:
		return RollbackOrcaWithConfig(cfg, opts, restart)
	case ClientT3Code:
		return RollbackT3CodeWithConfig(cfg, opts, restart)
	}
	return ApplyResult{Client: client, Message: fmt.Sprintf("未知客户端 %q", client)}
}

// SyncActiveProfile rebinds every integrated workbench to the active profile. It never kills a
// running app unless forceRestart is set; instead it reports NeedsRestart.
func SyncActiveProfile(cfg *config.Config, opts EnvOptions, forceRestart bool) []ApplyResult {
	return []ApplyResult{
		SyncOrcaProfile(cfg, opts, forceRestart),
		SyncT3CodeProfile(cfg, opts, forceRestart),
	}
}

// SyncClientProfile rebinds a single client workbench to the active profile.
func SyncClientProfile(cfg *config.Config, opts EnvOptions, client ClientID, forceRestart bool) ApplyResult {
	switch client {
	case ClientOrca:
		return SyncOrcaProfile(cfg, opts, forceRestart)
	case ClientT3Code:
		return SyncT3CodeProfile(cfg, opts, forceRestart)
	case ClientClaudeCLI:
		return ApplyResult{Client: ClientClaudeCLI, OK: true, Message: "Claude Code CLI 自动跟随当前档案，无需手动同步"}
	}
	return ApplyResult{Client: client, Message: fmt.Sprintf("未知客户端 %q", client)}
}

func Summarize(results []ApplyResult) string {
	var parts []string
	for _, r := range results {
		mark := "✔"
		if !r.OK {
			mark = "✖"
		}
		parts = append(parts, fmt.Sprintf("%s %s: %s", mark, r.Client, r.Message))
	}
	return strings.Join(parts, "\n")
}

// EnsurePacks enables the provider packs the given workbench providers depend on.
// It reports whether the config changed.
func EnsurePacks(cfg *config.Config, providers []string) bool {
	packs := slices.Clone(cfg.Shield.EnabledProviderPacks)
	have := map[string]bool{}
	for _, id := range packs {
		have[id] = true
	}
	changed := false
	for _, id := range RequiredPacksForProviders(providers) {
		if !have[id] {
			packs = append(packs, id)
			have[id] = true
			changed = true
		}
	}
	if changed {
		cfg.Shield.EnabledProviderPacks = packs
	}
	return changed
}
