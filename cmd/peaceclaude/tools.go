package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/integrations"
	"peaceclaude/internal/launcher"
)

func localCLIToolsEnv(cfg *config.Config, daemonHealthy bool) clitools.EnvOptions {
	o := clitools.EnvOptions{}
	if cfg != nil && strings.TrimSpace(cfg.Binaries.ClaudeCLIPath) != "" {
		o.ClaudeCLIPath = strings.TrimSpace(cfg.Binaries.ClaudeCLIPath)
	}
	if cfg != nil && daemonHealthy {
		o.HTTPProxyURL = "http://" + cfg.HTTPProxyAddr()
	}
	return o.Resolved()
}

var resolveCLIToolsEnv = localCLIToolsEnv

func daemonRequestWithTimeout(method string, cfg *config.Config, path string, payload any, timeout time.Duration) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, cfg.ControlURL()+path, body)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法连接守护进程 (%s): %w", cfg.ControlURL(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		var errBody struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &errBody) == nil && strings.TrimSpace(errBody.Error) != "" {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, errBody.Error)
		}
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}

func cmdTools(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	sub := "status"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub, rest = args[0], args[1:]
	}

	fs := flag.NewFlagSet("tools", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "输出 JSON")
	check := fs.Bool("check", false, "联网检查远端最新版本")
	local := fs.Bool("local", false, "不经守护进程，直接在本地检测或升级")
	positional, err := parseFlagsAfterPositional(fs, rest)
	if err != nil {
		return err
	}

	healthy, _ := launcher.DaemonHealth(cfg)
	if *local {
		healthy = false
	}
	env := resolveCLIToolsEnv(cfg, healthy)
	intEnv := resolveIntegrateEnv()

	switch strings.ToLower(strings.TrimSpace(sub)) {
	case "status", "list", "check":
		forceCheck := *check || strings.EqualFold(strings.TrimSpace(sub), "check")
		var tools []clitools.ToolStatus
		var summary clitools.UpdateSummary

		if healthy {
			var raw []byte
			if forceCheck {
				raw, err = daemonRequestWithTimeout(http.MethodPost, cfg, "/api/cli-tools/check", map[string]any{}, 30*time.Second)
			} else {
				raw, err = daemonRequestWithTimeout(http.MethodGet, cfg, "/api/cli-tools", nil, 15*time.Second)
			}
			if err != nil {
				return err
			}
			var payload struct {
				Tools   []clitools.ToolStatus  `json:"tools"`
				Summary clitools.UpdateSummary `json:"summary"`
			}
			if uerr := json.Unmarshal(raw, &payload); uerr != nil {
				return uerr
			}
			tools, summary = payload.Tools, payload.Summary
		} else if forceCheck {
			mgr := clitools.NewManager()
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			tools, summary = mgr.CheckAll(ctx, env, true)
		} else {
			mgr := clitools.NewManager()
			tools, summary = mgr.CachedList(env)
		}

		if *asJSON {
			printJSON(map[string]any{"tools": tools, "summary": summary})
			return nil
		}
		printToolsStatus(tools, summary, forceCheck)
		return nil

	case "upgrade", "update":
		if len(positional) == 0 {
			return errors.New("用法: peaceclaude tools upgrade <claude-desktop|claude|codex|gemini|all> [--local] [--json]")
		}
		target := strings.TrimSpace(positional[0])
		isAll := strings.EqualFold(target, "all")
		var toolIDs []clitools.ToolID
		if isAll {
			toolIDs = append(toolIDs, clitools.AllTools...)
		} else if id, ok := clitools.ParseToolID(target); ok {
			toolIDs = []clitools.ToolID{id}
		} else {
			return fmt.Errorf("未知工具 %q（可选: claude-desktop, claude, codex, gemini, all）", target)
		}

		var results []clitools.UpgradeResult
		if healthy {
			apiTarget := target
			if !isAll {
				apiTarget = string(toolIDs[0])
			} else {
				apiTarget = "all"
			}
			reqTimeout := 5 * time.Minute
			if isAll || (len(toolIDs) == 1 && toolIDs[0] == clitools.ToolClaudeDesktop) {
				reqTimeout = 13 * time.Minute
			}
			raw, err := daemonRequestWithTimeout(http.MethodPost, cfg, "/api/cli-tools/upgrade", map[string]any{"tool": apiTarget}, reqTimeout)
			if err != nil {
				return err
			}
			var payload struct {
				Results []clitools.UpgradeResult `json:"results"`
			}
			if uerr := json.Unmarshal(raw, &payload); uerr != nil {
				return uerr
			}
			results = payload.Results
		} else {
			results = upgradeToolsLocally(cfg, env, intEnv, toolIDs, isAll)
		}

		if *asJSON {
			printJSON(map[string]any{"results": results})
		} else {
			printToolUpgradeResults(results)
		}
		for _, r := range results {
			if !r.OK {
				return errors.New("部分 CLI 升级未成功，请查看上方输出")
			}
		}
		return nil

	default:
		return fmt.Errorf("未知 tools 子命令 %q (可用: status|check|upgrade)", sub)
	}
}

func upgradeToolsLocally(cfg *config.Config, env clitools.EnvOptions, intEnv integrations.EnvOptions, targets []clitools.ToolID, isAll bool) []clitools.UpgradeResult {
	mgr := clitools.NewManager()
	results := make([]clitools.UpgradeResult, 0, len(targets))
	for _, id := range targets {
		if isAll {
			st := clitools.InspectTool(env, id)
			if !st.Installed {
				results = append(results, clitools.UpgradeResult{ID: id, Name: st.Name, OK: true, Message: "未安装，已跳过"})
				continue
			}
			if !st.CanUpgrade {
				results = append(results, clitools.UpgradeResult{ID: id, Name: st.Name, OK: true, Message: st.Note})
				continue
			}
		}

		var preHook func(clitools.EnvOptions) any
		var postHook func(clitools.EnvOptions, any, *clitools.UpgradeResult)
		if id == clitools.ToolClaude {
			preHook = func(clitools.EnvOptions) any {
				return integrations.InspectClaudeCLI(cfg, intEnv).Integrated
			}
			postHook = func(_ clitools.EnvOptions, state any, res *clitools.UpgradeResult) {
				was, _ := state.(bool)
				if !was {
					return
				}
				if !integrations.InspectClaudeCLI(cfg, intEnv).Integrated {
					applyRes := integrations.ApplyClaudeCLI(cfg, intEnv)
					if applyRes.OK {
						res.WrapperRestored = true
						res.Message += "（已自动恢复 PeaceClaude 静态 IP 包装器）"
					} else {
						res.OK = false
						res.Message += "（警告：恢复 PeaceClaude 包装器失败：" + applyRes.Message + "）"
					}
				}
			}
		}
		res, err := mgr.Upgrade(context.Background(), env, id, preHook, postHook)
		if err != nil {
			results = append(results, clitools.UpgradeResult{ID: id, Name: string(id), OK: false, Message: err.Error()})
			continue
		}
		results = append(results, res)
	}
	return results
}

func printToolsStatus(tools []clitools.ToolStatus, summary clitools.UpdateSummary, checkedRemote bool) {
	fmt.Printf("本机 AI CLI 版本与更新状态（可升级: %d）\n", summary.AvailableCount)
	for _, st := range tools {
		ver := st.CurrentVersion
		if !st.Installed {
			ver = "未安装"
		} else if ver == "" {
			ver = "已安装(版本未知)"
		}
		state := "未检查"
		if st.UpdateAvailable {
			state = fmt.Sprintf("可升级 -> %s", st.LatestVersion)
		} else if st.LatestVersion != "" {
			if st.Installed {
				state = fmt.Sprintf("已是最新 (%s)", st.LatestVersion)
			} else {
				state = fmt.Sprintf("远端最新 %s", st.LatestVersion)
			}
		} else if st.CheckError != "" {
			state = "检查失败"
		}
		fmt.Printf("  %-15s %-12s %-18s [%s] %s\n", st.Name, ver, state, st.InstallMethod, nonEmpty(st.ResolvedPath, st.BinaryPath))
		if st.WrapperPath != "" {
			fmt.Printf("  %-15s 包装器: %s\n", "", st.WrapperPath)
		}
		if st.Note != "" {
			fmt.Printf("  %-15s 说明: %s\n", "", st.Note)
		}
		if st.CheckError != "" {
			fmt.Printf("  %-15s 远端检查异常: %s\n", "", st.CheckError)
		}
	}
	if !checkedRemote && summary.CheckedAt == "" {
		fmt.Fprintln(os.Stderr, "提示: 可运行 `peaceclaude tools status --check` 实时查询远端最新版本。")
	}
}

func printToolUpgradeResults(results []clitools.UpgradeResult) {
	for _, r := range results {
		mark := "✔"
		if !r.OK {
			mark = "✖"
		}
		fmt.Printf("%s %-15s %s\n", mark, r.Name, r.Message)
		if r.OutputTail != "" {
			for _, line := range strings.Split(r.OutputTail, "\n") {
				if strings.TrimSpace(line) != "" {
					fmt.Printf("    %s\n", line)
				}
			}
		}
	}
}
