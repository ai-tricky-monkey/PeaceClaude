package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/selfupdate"
	"peaceclaude/internal/version"
)

func cmdUpgrade(args []string) error {
	var checkOnly, yes, force, asJSON bool
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-h", "--help", "help":
			fmt.Print(`用法: peaceclaude upgrade [选项]    (别名: self-update)

选项:
  --check   仅检查是否有新版本，不下载或替换
  --yes     跳过确认提示，直接下载校验并升级
  --force   即使已是最新版本，也重新下载校验并覆盖安装当前版本
  --json    以 JSON 格式输出结果
`)
			return nil
		case "--check":
			checkOnly = true
		case "-y", "--yes":
			yes = true
		case "--force":
			force = true
		case "--json":
			asJSON = true
		default:
			return fmt.Errorf("未知参数: %s（运行 peaceclaude upgrade --help 查看用法）", args[i])
		}
	}

	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	env := selfupdate.EnvOptions{
		BaseDir:        config.BaseDir(),
		CurrentVersion: version.Version,
		CurrentCommit:  version.Commit,
		TargetBinary:   selfBinary(),
		CustomHome:     config.HasCustomHomeEnv(),
		ForceReinstall: force,
	}
	if ok, _ := launcher.DaemonHealth(cfg); ok {
		env.HTTPProxyURL = cfg.HTTPProxyURL()
	}
	if v := strings.TrimSpace(os.Getenv("PEACECLAUDE_UPDATES_API_URL")); v != "" {
		env.ReleasesAPIURL = v
	}
	if os.Getenv("PEACECLAUDE_ALLOW_INSECURE_TEST_UPDATES") == "1" {
		env.AllowInsecureTestURLs = true
	}
	if os.Getenv("PEACECLAUDE_SKIP_APP_REFRESH") == "1" {
		env.SkipAppRefresh = true
	}

	mgr := selfupdate.NewManager()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	st, err := mgr.Check(ctx, env)
	cancel()
	if err != nil {
		if asJSON {
			printJSON(map[string]any{"ok": false, "error": err.Error(), "status": st})
			return err
		}
		return err
	}

	if checkOnly || (!st.UpdateAvailable && !force) {
		if asJSON {
			printJSON(map[string]any{"ok": true, "status": st})
			return nil
		}
		if !st.UpdateAvailable {
			fmt.Printf("✔ 当前已是最新版本 PeaceClaude v%s（如需重新安装当前版本，请加 --force）\n", st.CurrentVersion)
			return nil
		}
		fmt.Printf("发现新版本: v%s → v%s\n", st.CurrentVersion, st.LatestVersion)
		if st.ReleaseURL != "" {
			fmt.Printf("发布页面: %s\n", st.ReleaseURL)
		}
		if st.AssetName != "" {
			fmt.Printf("对应安装包: %s (mode=%s)\n", st.AssetName, st.InstallMode)
		}
		if strings.TrimSpace(st.ReleaseNotes) != "" {
			fmt.Printf("\n更新摘要:\n%s\n", strings.TrimSpace(st.ReleaseNotes))
		}
		if st.ManualHint != "" {
			fmt.Printf("\n提示: %s\n", st.ManualHint)
		}
		return nil
	}

	if !yes {
		if !st.UpdateAvailable && force {
			fmt.Printf("即将重新安装当前版本 PeaceClaude v%s (%s)\n", st.LatestVersion, st.AssetName)
		} else {
			fmt.Printf("发现新版本 PeaceClaude v%s → v%s (%s)\n", st.CurrentVersion, st.LatestVersion, st.AssetName)
		}
		if st.InstallMode == "auto" {
			fmt.Print("是否立即下载、校验 SHA-256 并原子安装？[y/N]: ")
		} else {
			fmt.Print("是否立即下载并校验 SHA-256 安装包到本地 updates 目录？[y/N]: ")
		}
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		ans := strings.ToLower(strings.TrimSpace(line))
		if ans != "y" && ans != "yes" {
			fmt.Println("已取消升级。")
			return nil
		}
	}

	if !asJSON {
		fmt.Printf("→ 正在下载并校验 PeaceClaude v%s (%s)...\n", st.LatestVersion, st.AssetName)
	}
	actx, acancel := context.WithTimeout(context.Background(), 6*time.Minute)
	res, err := mgr.Apply(actx, env)
	acancel()
	if err != nil {
		if asJSON {
			printJSON(map[string]any{"ok": false, "result": res, "error": err.Error()})
		}
		return err
	}

	// Restart running daemon smoothly if applicable (skip in customHome sandboxes unless healthy under that home).
	if res.Action == "restart_required" && !config.HasCustomHomeEnv() {
		if ok, oldPID := launcher.DaemonHealth(cfg); ok {
			if !asJSON {
				fmt.Printf("→ 正在平滑重启后台安全网关（旧 PID %d）...\n", oldPID)
			}
			rres, rerr := launcher.RestartService(cfg, env.TargetBinary, true)
			if rerr == nil && rres.OK {
				res.Restarted = true
				res.Message = fmt.Sprintf("已升级至 PeaceClaude v%s 并平滑重启网关（PID %d → %d）", res.ToVersion, oldPID, rres.NewPID)
			} else if rerr != nil {
				res.Message = fmt.Sprintf("已替换至 PeaceClaude v%s，但重启网关失败: %v（请手动执行 peaceclaude service restart）", res.ToVersion, rerr)
			}
		}
	}

	if asJSON {
		printJSON(map[string]any{"ok": true, "result": res})
		return nil
	}
	fmt.Printf("✔ %s\n", res.Message)
	return nil
}
