package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/policy"
)

func localEnvOpts() integrations.EnvOptions {
	o := integrations.EnvOptions{}
	r := o.Resolved()
	if _, err := os.Stat(r.PeaceBinPath); err != nil {
		o.PeaceBinPath = selfBinary()
	}
	return o
}

var resolveIntegrateEnv = localEnvOpts

func recordSyncedConfig(cfg *config.Config, results []integrations.ApplyResult) error {
	set := map[string]bool{}
	for _, c := range cfg.Integrations.SyncedClients {
		set[c] = true
	}
	changed := false
	for _, r := range results {
		if r.OK && r.Changed && !set[string(r.Client)] {
			set[string(r.Client)] = true
			cfg.Integrations.SyncedClients = append(cfg.Integrations.SyncedClients, string(r.Client))
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return config.Save(cfg)
}

func removeSyncedConfig(cfg *config.Config, clients ...integrations.ClientID) error {
	if len(clients) == 0 {
		return nil
	}
	drop := map[string]bool{}
	for _, c := range clients {
		drop[string(c)] = true
	}
	kept := make([]string, 0, len(cfg.Integrations.SyncedClients))
	changed := false
	for _, c := range cfg.Integrations.SyncedClients {
		if drop[c] {
			changed = true
			continue
		}
		kept = append(kept, c)
	}
	if !changed {
		return nil
	}
	cfg.Integrations.SyncedClients = kept
	return config.Save(cfg)
}

func parseFlagsAfterPositional(fs *flag.FlagSet, rest []string) ([]string, error) {
	var positional []string
	for len(rest) > 0 {
		if err := fs.Parse(rest); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	return positional, nil
}

func cmdProviders(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	sub := "list"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub, rest = args[0], args[1:]
	}
	fs := flag.NewFlagSet("providers", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "输出 JSON")
	positional, err := parseFlagsAfterPositional(fs, rest)
	if err != nil {
		return err
	}
	switch sub {
	case "list", "status":
	case "enable", "disable":
		if len(positional) == 0 {
			return fmt.Errorf("用法: peaceclaude providers %s <claude|openai|antigravity|gemini|cursor>", sub)
		}
		id := strings.ToLower(strings.TrimSpace(positional[0]))
		if !policy.IsValidProviderPack(id) {
			return fmt.Errorf("未知安全域包 %q", id)
		}
		if id == "claude" && sub == "disable" {
			return errors.New("claude 是必选安全域包，不能关闭")
		}
		set := policy.EnabledPackSet(cfg)
		set[id] = sub == "enable"
		var list []string
		for _, p := range policy.ProviderPacks() {
			if set[p.ID] {
				list = append(list, p.ID)
			}
		}
		if ok, _ := launcher.DaemonHealth(cfg); ok {
			if _, err := daemonPost(cfg, "/api/providers/update", map[string]any{"enabled_provider_packs": list}); err != nil {
				return err
			}
		} else {
			cfg.Shield.EnabledProviderPacks = list
			if err := config.Save(cfg); err != nil {
				return err
			}
		}
		if cfg, err = config.Load(); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未知 providers 子命令 %q (可用: list|enable|disable)", sub)
	}
	enabled := policy.EnabledPackSet(cfg)
	if *asJSON {
		type view struct {
			policy.ProviderPack
			Enabled bool `json:"enabled"`
		}
		var out []view
		for _, p := range policy.ProviderPacks() {
			out = append(out, view{p, enabled[p.ID]})
		}
		printJSON(out)
		return nil
	}
	fmt.Println("多 AI 安全域包（命中域名全部经静态 IP 门禁，Fail-Closed）:")
	for _, p := range policy.ProviderPacks() {
		mark := "○"
		if enabled[p.ID] {
			mark = "●"
		}
		req := ""
		if p.Required {
			req = " [必选]"
		}
		fmt.Printf("  %s %-12s %s%s\n      %s\n", mark, p.ID, p.Name, req, strings.Join(p.Domains, ", "))
	}
	return nil
}

func cmdIntegrate(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	sub := "status"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub, rest = args[0], args[1:]
	}
	fs := flag.NewFlagSet("integrate", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "输出 JSON")
	providers := fs.String("providers", "", "接入的 AI 提供方，逗号分隔: claude,antigravity,cursor,codex（默认全部）")
	noRestart := fs.Bool("no-restart", false, "应用正在运行时不优雅重启（将提示先手动退出）")
	forceRestart := fs.Bool("force-restart", false, "sync 时允许优雅重启正在运行的应用")
	local := fs.Bool("local", false, "不经守护进程，直接在本地执行")
	// allow flags after the positional target (e.g. `integrate rollback orca --no-restart`)
	positional, err := parseFlagsAfterPositional(fs, rest)
	if err != nil {
		return err
	}
	var plist []string
	if strings.TrimSpace(*providers) != "" {
		plist = strings.Split(*providers, ",")
	}
	healthy, _ := launcher.DaemonHealth(cfg)
	if *local {
		healthy = false
	}
	env := resolveIntegrateEnv()

	var results []integrations.ApplyResult
	switch sub {
	case "status", "list":
		activeProfile := cfg.ActiveProfile
		var clients []integrations.ClientStatus
		if healthy {
			if raw, err := daemonGet(cfg, "/api/integrations"); err == nil {
				var payload struct {
					ActiveProfile string                      `json:"active_profile"`
					Clients       []integrations.ClientStatus `json:"clients"`
				}
				if uerr := json.Unmarshal(raw, &payload); uerr == nil && len(payload.Clients) > 0 {
					if payload.ActiveProfile != "" {
						activeProfile = payload.ActiveProfile
					}
					clients = payload.Clients
				}
			}
		}
		if clients == nil {
			clients = integrations.Status(cfg, env)
		}
		if *asJSON {
			printJSON(map[string]any{"active_profile": activeProfile, "clients": clients})
			return nil
		}
		fmt.Printf("PeaceClaude 工作台接入状态（当前档案: %s）\n", activeProfile)
		for _, c := range clients {
			fmt.Printf("  %-14s %-15s %s\n", c.Name, c.Status, c.Summary)
			if len(c.Providers) > 0 {
				fmt.Printf("  %-14s %-15s 已接入: %s%s\n", "", "", strings.Join(c.Providers, ", "), map[bool]string{true: "（运行中）", false: ""}[c.Running])
			}
			for _, cs := range c.Caches {
				fmt.Printf("  %-14s %-15s %s: %s / %s / %d 模型\n", "", "", cs.ID, cs.Status, cs.Auth, cs.Models)
			}
		}
		return nil
	case "apply", "orca", "t3code", "t3", "claude-cli", "claude_cli", "claude", "all":
		target := sub
		if sub == "apply" {
			if len(positional) == 0 {
				return errors.New("用法: peaceclaude integrate <orca|t3code|claude-cli|all> [--providers ...] [--no-restart]")
			}
			target = positional[0]
		}
		if healthy {
			raw, err := daemonPost(cfg, "/api/integrations/apply", map[string]any{
				"client": target, "providers": plist, "restart_app": !*noRestart,
			})
			if err != nil {
				return err
			}
			return printDaemonResults(raw, *asJSON)
		}
		norm, err := integrations.NormalizeProviders(plist)
		if err != nil {
			return err
		}
		var clients []integrations.ClientID
		if strings.EqualFold(strings.TrimSpace(target), "all") {
			clients = integrations.AllClients
		} else if id, ok := integrations.ParseClient(target); ok {
			clients = []integrations.ClientID{id}
		} else {
			return fmt.Errorf("未知接入目标 %q", target)
		}
		for _, c := range clients {
			results = append(results, integrations.Apply(cfg, env, c, integrations.ApplyOptions{Providers: norm, RestartApp: !*noRestart}))
		}
		anySucceeded := false
		for _, r := range results {
			if r.OK {
				anySucceeded = true
				break
			}
		}
		if anySucceeded {
			packsChanged := integrations.EnsurePacks(cfg, norm)
			if err := recordSyncedConfig(cfg, results); err != nil {
				return err
			}
			// If SyncedClients was unchanged (e.g. already synced) but packsChanged, persist EnabledProviderPacks.
			if packsChanged {
				if err := config.Save(cfg); err != nil {
					return err
				}
			}
		}
		fmt.Fprintln(os.Stderr, "提示: 守护进程未运行，已直接写入配置；请运行 `peaceclaude service start` 让域包生效。")
	case "sync":
		target := ""
		if len(positional) > 0 {
			target = strings.TrimSpace(positional[0])
		}
		isAll := target == "" || strings.EqualFold(target, "all")
		var singleID integrations.ClientID
		if !isAll {
			var ok bool
			singleID, ok = integrations.ParseClient(target)
			if !ok {
				return fmt.Errorf("未知同步目标 %q", target)
			}
		}
		if healthy {
			payload := map[string]any{"restart_app": *forceRestart}
			if !isAll {
				payload["client"] = string(singleID)
			} else if target != "" {
				payload["client"] = "all"
			}
			raw, err := daemonPost(cfg, "/api/integrations/sync-profile", payload)
			if err != nil {
				return err
			}
			return printDaemonResults(raw, *asJSON)
		}
		if isAll {
			results = integrations.SyncActiveProfile(cfg, env, *forceRestart)
		} else {
			results = []integrations.ApplyResult{integrations.SyncClientProfile(cfg, env, singleID, *forceRestart)}
		}
	case "rollback":
		if len(positional) == 0 {
			return errors.New("用法: peaceclaude integrate rollback <orca|t3code|claude-cli|all> [--no-restart]")
		}
		target := strings.TrimSpace(positional[0])
		isAll := strings.EqualFold(target, "all")
		var singleID integrations.ClientID
		if !isAll {
			var ok bool
			singleID, ok = integrations.ParseClient(target)
			if !ok {
				return fmt.Errorf("未知回滚目标 %q", positional[0])
			}
		}
		if healthy {
			apiClient := target
			if !isAll {
				apiClient = string(singleID)
			} else {
				apiClient = "all"
			}
			raw, err := daemonPost(cfg, "/api/integrations/rollback", map[string]any{
				"client":      apiClient,
				"restart_app": !*noRestart,
			})
			if err != nil {
				return err
			}
			return printDaemonResults(raw, *asJSON)
		}
		if isAll {
			for _, c := range integrations.AllClients {
				if integrations.LatestBackupDir(c) == "" {
					results = append(results, integrations.ApplyResult{Client: c, OK: true, Message: "无备份可回滚，已跳过"})
					continue
				}
				results = append(results, integrations.RollbackWithConfig(cfg, env, c, !*noRestart))
			}
		} else {
			results = append(results, integrations.RollbackWithConfig(cfg, env, singleID, !*noRestart))
		}
		statuses := integrations.Status(cfg, env)
		integratedByClient := map[integrations.ClientID]bool{}
		for _, st := range statuses {
			integratedByClient[st.ID] = st.Integrated
		}
		var rolledBack []integrations.ClientID
		for _, r := range results {
			if r.OK && !integratedByClient[r.Client] {
				rolledBack = append(rolledBack, r.Client)
			}
		}
		if err := removeSyncedConfig(cfg, rolledBack...); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未知 integrate 子命令 %q (可用: status|orca|t3code|claude-cli|all|sync|rollback)", sub)
	}
	return reportResults(results, *asJSON)
}

func printDaemonResults(raw []byte, asJSON bool) error {
	var payload struct {
		Results []integrations.ApplyResult `json:"results"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	return reportResults(payload.Results, asJSON)
}

func reportResults(results []integrations.ApplyResult, asJSON bool) error {
	if asJSON {
		printJSON(map[string]any{"results": results})
	} else {
		for _, r := range results {
			mark := "✔"
			if !r.OK {
				mark = "✖"
			}
			fmt.Printf("%s %-11s %s\n", mark, r.Client, r.Message)
			if r.BackupDir != "" {
				fmt.Printf("  备份: %s\n", r.BackupDir)
			}
			for _, w := range r.Warnings {
				fmt.Printf("  ⚠ %s\n", w)
			}
		}
	}
	for _, r := range results {
		if !r.OK {
			return errors.New("部分接入未成功，详见上方说明（原有配置未被破坏，可重试或回滚）")
		}
	}
	return nil
}
