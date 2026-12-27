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
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
)

func cmdRouteURL(args []string) error {
	fs := flag.NewFlagSet("route-url", flag.ContinueOnError)
	profName := fs.String("profile", "", "指定隔离档案名")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 {
		return errors.New("用法: peaceclaude route-url [--profile P] <url>")
	}
	rawURL := strings.TrimSpace(fs.Arg(0))
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	if p := strings.TrimSpace(*profName); p != "" {
		cfg.ActiveProfile = p
	}

	// Prefer the running daemon so routing history stays centralized.
	if ok, _ := launcher.DaemonHealth(cfg); ok {
		payload := map[string]string{"url": rawURL, "profile": cfg.ActiveProfile}
		b, _ := json.Marshal(payload)
		req, rerr := http.NewRequest(http.MethodPost, cfg.ControlURL()+"/api/router/dispatch", bytes.NewReader(b))
		if rerr == nil {
			req.Header.Set("Content-Type", "application/json")
			client := &http.Client{Timeout: 5 * time.Second}
			resp, derr := client.Do(req)
			if derr == nil {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					return nil
				}
			}
		}
	}

	fallback := host.ResolveFallbackBrowser(cfg, host.DiscoverInstalledBrowsers(), host.DetectSystemDefaultBrowser())
	dec := host.DecideBrowserRoute(cfg, rawURL, fallback)
	switch dec.Target {
	case "isolated_browser":
		_, err := launcher.LaunchLoginBrowserDetailed(context.Background(), cfg, selfBinary(), dec.Profile, dec.URL, false)
		return err
	case "fallback_browser":
		fb := host.InstalledBrowser{
			BundleID: dec.FallbackBundle,
			Name:     dec.FallbackName,
			AppPath:  dec.FallbackApp,
		}
		return host.OpenInFallbackBrowser(fb, dec.URL)
	case "peaceclaude_ui":
		fb := host.InstalledBrowser{
			BundleID: dec.FallbackBundle,
			Name:     dec.FallbackName,
			AppPath:  dec.FallbackApp,
		}
		return host.OpenInFallbackBrowser(fb, dec.URL)
	default:
		return errors.New(dec.Reason)
	}
}

func cmdRouter(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	sub := "status"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		rest = args[1:]
	}
	fs := flag.NewFlagSet("router", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "输出 JSON")
	profName := fs.String("profile", "", "指定隔离档案名")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	switch sub {
	case "status":
		if ok, _ := launcher.DaemonHealth(cfg); ok {
			raw, err := daemonGet(cfg, "/api/router/status")
			if err == nil {
				if *asJSON {
					fmt.Println(strings.TrimSpace(string(raw)))
					return nil
				}
				var st host.BrowserRouterStatus
				if json.Unmarshal(raw, &st) == nil {
					printRouterStatus(st)
					return nil
				}
			}
		}
		st := host.InspectBrowserRouterStatus(cfg, nil)
		if *asJSON {
			printJSON(st)
			return nil
		}
		printRouterStatus(st)
		return nil
	case "test":
		if fs.NArg() < 1 {
			return errors.New("用法: peaceclaude router test <url> [--profile P] [--json]")
		}
		routeCfg := *cfg
		if p := strings.TrimSpace(*profName); p != "" {
			routeCfg.ActiveProfile = p
		}
		fb := host.ResolveFallbackBrowser(&routeCfg, host.DiscoverInstalledBrowsers(), host.DetectSystemDefaultBrowser())
		dec := host.DecideBrowserRoute(&routeCfg, fs.Arg(0), fb)
		dec.URL = dec.SanitizedURL
		if *asJSON {
			printJSON(dec)
			return nil
		}
		fmt.Printf("脱敏 URL: %s\n判定目标: %s\n原因:     %s\n", dec.SanitizedURL, dec.Target, dec.Reason)
		if dec.Target == "fallback_browser" && dec.FallbackName != "" {
			fmt.Printf("转交应用: %s (%s)\n", dec.FallbackName, dec.FallbackBundle)
		}
		return nil
	case "dispatch":
		if fs.NArg() < 1 {
			return errors.New("用法: peaceclaude router dispatch <url> [--profile P]")
		}
		var dArgs []string
		if p := strings.TrimSpace(*profName); p != "" {
			dArgs = append(dArgs, "--profile", p)
		}
		dArgs = append(dArgs, fs.Arg(0))
		return cmdRouteURL(dArgs)
	case "set-default":
		if config.HasCustomHomeEnv() {
			return errors.New("沙盒隔离环境禁止修改真实 macOS 默认浏览器")
		}
		if err := host.SetMacOSDefaultBrowser(host.PeaceClaudeBundleID); err != nil {
			return err
		}
		fmt.Println("✔ 已请求将系统默认浏览器切换为 PeaceClaude；如弹出系统确认框请点击「使用 PeaceClaude」。")
		return nil
	case "restore-default":
		if config.HasCustomHomeEnv() {
			return errors.New("沙盒隔离环境禁止修改真实 macOS 默认浏览器")
		}
		fb := host.ResolveFallbackBrowser(cfg, host.DiscoverInstalledBrowsers(), host.DetectSystemDefaultBrowser())
		if fb.BundleID == "" || strings.EqualFold(fb.BundleID, host.PeaceClaudeBundleID) {
			fb = host.InstalledBrowser{BundleID: "com.apple.Safari", Name: "Safari"}
		}
		if err := host.SetMacOSDefaultBrowser(fb.BundleID); err != nil {
			return err
		}
		fmt.Printf("✔ 已请求将系统默认浏览器还原为 %s (%s)\n", fb.Name, fb.BundleID)
		return nil
	case "open-settings":
		return host.OpenDefaultBrowserSystemSettings()
	case "set-fallback":
		if fs.NArg() < 1 {
			return errors.New("用法: peaceclaude router set-fallback <bundle-id>")
		}
		bid := strings.TrimSpace(fs.Arg(0))
		if strings.EqualFold(bid, host.PeaceClaudeBundleID) {
			return errors.New("安全拒绝：日常转交浏览器不能设置为 PeaceClaude 自身")
		}
		if ok, _ := launcher.DaemonHealth(cfg); ok {
			raw, err := daemonPost(cfg, "/api/router/config", map[string]any{"fallback_browser_bundle": bid})
			if err != nil {
				return err
			}
			fmt.Println(strings.TrimSpace(string(raw)))
			return nil
		}
		cfg.BrowserRouter.FallbackBrowserBundle = bid
		for _, b := range host.DiscoverInstalledBrowsers() {
			if strings.EqualFold(b.BundleID, bid) {
				cfg.BrowserRouter.FallbackBrowserBundle = b.BundleID
				cfg.BrowserRouter.FallbackBrowserName = b.Name
				cfg.BrowserRouter.FallbackBrowserApp = b.AppPath
				break
			}
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("✔ 已将日常转交浏览器设为 %s\n", bid)
		return nil
	default:
		return fmt.Errorf("未知 router 子命令 %q (可用: status | test | dispatch | set-default | restore-default | open-settings | set-fallback)", sub)
	}
}

func printRouterStatus(st host.BrowserRouterStatus) {
	defLabel := st.CurrentDefaultName
	if defLabel == "" {
		defLabel = st.CurrentDefaultBundle
	}
	if defLabel == "" {
		defLabel = "未识别"
	}
	fmt.Printf("智能浏览器路由支持: %t\n", st.Supported)
	fmt.Printf("当前系统默认浏览器: %s (PeaceClaude=%t)\n", defLabel, st.IsSystemDefault)
	fmt.Printf("日常链接转交目标:   %s (%s)\n", st.Fallback.Name, st.Fallback.BundleID)
	fmt.Printf("CLI 自动隔离打开:   %t\n", st.CLIAutoIsolatedBrowser)
	fmt.Printf("第三方 OAuth 回调:  %t\n", st.RouteAuthDomains)
	if len(st.RecentRoutes) > 0 {
		fmt.Printf("最近路由记录 (%d 条):\n", len(st.RecentRoutes))
		for _, r := range st.RecentRoutes {
			fmt.Printf("  - [%s] %s → %s (%s)\n", r.Timestamp.Format("15:04:05"), r.SanitizedURL, r.TargetLabel, r.Reason)
		}
	}
}
