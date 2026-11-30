package launcher

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/multiprofile"
	"peaceclaude/internal/profile"
)

// ProductCLIOptions customizes product CLI resolution and dry-run output for tests.
type ProductCLIOptions struct {
	HomeDir            string
	BinaryPathOverride string
	Out                io.Writer
}

func resolveProductBinary(product, homeDir string, cfg *config.Config, opts ProductCLIOptions) (string, error) {
	if p := strings.TrimSpace(opts.BinaryPathOverride); p != "" {
		return p, nil
	}
	switch product {
	case "codex", "gemini":
		env := clitools.EnvOptions{HomeDir: homeDir}.Resolved()
		st := clitools.InspectTool(env, clitools.ToolID(product))
		if cand := strings.TrimSpace(st.BinaryPath); cand != "" {
			return cand, nil
		}
		if cand := strings.TrimSpace(st.ResolvedPath); cand != "" {
			return cand, nil
		}
		if p, err := exec.LookPath(product); err == nil {
			return p, nil
		}
		return "", fmt.Errorf("未检测到本机 %s CLI，请先安装或检查 PATH", product)
	case "antigravity":
		cands := []string{
			filepath.Join(homeDir, ".local", "bin", "agy"),
			"/opt/homebrew/bin/agy",
			"/usr/local/bin/agy",
		}
		for _, c := range cands {
			if fi, err := os.Stat(c); err == nil && !fi.IsDir() && fi.Mode().Perm()&0o111 != 0 {
				return c, nil
			}
		}
		if p, err := exec.LookPath("agy"); err == nil {
			return p, nil
		}
		return "", fmt.Errorf("未检测到本机 Antigravity CLI (agy)，请确认已安装 ~/.local/bin/agy")
	default:
		_ = cfg
		return "", fmt.Errorf("产品 %s 不支持通过 PeaceClaude 直接启动 CLI", product)
	}
}

func buildProductIsolatedEnv(cfg *config.Config, gate egress.GateSnapshot, prof multiprofile.ProductProfile, isoEnv map[string]string, origHome, cliBin string, baseEnv []string) []string {
	dropKeys := map[string]bool{
		"HTTP_PROXY": true, "HTTPS_PROXY": true, "ALL_PROXY": true, "NO_PROXY": true,
		"http_proxy": true, "https_proxy": true, "all_proxy": true, "no_proxy": true,
		"SOCKS_PROXY": true, "socks_proxy": true,
		"TZ": true, "LANG": true, "LC_ALL": true, "LC_CTYPE": true,
		"LANGUAGE": true, "LC_TIME": true, "LC_NUMERIC": true, "LC_MONETARY": true, "LC_MESSAGES": true,
		"DISABLE_TELEMETRY": true, "DISABLE_ERROR_REPORTING": true,
	}
	for k := range isoEnv {
		dropKeys[k] = true
	}

	out := make([]string, 0, len(baseEnv)+24)
	var curPATH string
	for _, kv := range baseEnv {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if k == "PATH" {
			curPATH = v
			continue
		}
		if dropKeys[k] {
			continue
		}
		out = append(out, kv)
	}

	binDir := filepath.Dir(cliBin)
	if binDir != "" && binDir != "." {
		if curPATH == "" {
			curPATH = binDir
		} else if !strings.Contains(curPATH, binDir) {
			curPATH = binDir + string(os.PathListSeparator) + curPATH
		}
	}
	if curPATH != "" {
		out = append(out, "PATH="+curPATH)
	}

	tz := strings.TrimSpace(gate.EffectiveTimezone)
	if tz == "" && cfg != nil {
		tz = strings.TrimSpace(cfg.Identity.Timezone)
	}
	if tz == "" {
		tz = "America/Denver"
	}
	locale := "en_US.UTF-8"
	if cfg != nil && strings.TrimSpace(cfg.Identity.Locale) != "" {
		locale = strings.TrimSpace(cfg.Identity.Locale)
	}
	noProxy := profile.BuildNoProxy(cfg)

	overrides := map[string]string{
		"HTTP_PROXY":                  cfg.HTTPProxyURL(),
		"HTTPS_PROXY":                 cfg.HTTPProxyURL(),
		"ALL_PROXY":                   cfg.SOCKS5ProxyURL(),
		"NO_PROXY":                    noProxy,
		"http_proxy":                  cfg.HTTPProxyURL(),
		"https_proxy":                 cfg.HTTPProxyURL(),
		"all_proxy":                   cfg.SOCKS5ProxyURL(),
		"no_proxy":                    noProxy,
		"TZ":                          tz,
		"LANG":                        locale,
		"LC_ALL":                      locale,
		"LC_CTYPE":                    locale,
		"LANGUAGE":                    "en_US:en",
		"PEACEGATE_ACTIVE":            "1",
		"PEACEGATE_PRODUCT":           prof.Product,
		"PEACEGATE_PRODUCT_PROFILE":   prof.Name,
		"PEACEGATE_EGRESS_IP":         gate.LastGood.EgressIP,
		"PEACECLAUDE_ACTIVE":          "1",
	}
	if cfg != nil && cfg.Shield.TelemetryShield {
		overrides["DISABLE_TELEMETRY"] = "1"
		overrides["DISABLE_ERROR_REPORTING"] = "1"
	}
	for k, v := range isoEnv {
		overrides[k] = v
	}
	if prof.Product == "antigravity" && prof.IsIsolated && origHome != "" {
		overrides["PEACEGATE_ORIGINAL_HOME"] = origHome
	}
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	return out
}

// LaunchProductCLI launches claude / codex / gemini / antigravity under PeaceGate's
// fail-closed static-IP proxy and selected product profile isolation.
func LaunchProductCLI(ctx context.Context, cfg *config.Config, selfBin, product, profileName string, args []string, printOnly bool) error {
	return LaunchProductCLIWithOptions(ctx, cfg, selfBin, product, profileName, args, printOnly, ProductCLIOptions{})
}

// LaunchProductCLIWithOptions is the dependency-injectable implementation of LaunchProductCLI.
func LaunchProductCLIWithOptions(ctx context.Context, cfg *config.Config, selfBin, product, profileName string, args []string, printOnly bool, opts ProductCLIOptions) error {
	if cfg == nil {
		cfg = config.Default()
	}
	prod, ok := multiprofile.ParseProduct(product)
	if !ok {
		return fmt.Errorf("未知 AI 产品 %q（可选: claude | codex | gemini | antigravity）", product)
	}
	if prod == "claude" {
		return LaunchCLI(ctx, cfg, selfBin, profileName, args, printOnly)
	}
	if prod == "cursor" {
		return fmt.Errorf("Cursor 为 IDE / Agent 工作台，请在 PeaceClaude「AI 产品与工作台」中开启静态 IP 域包或接入 Orca / T3 Code")
	}

	homeDir := strings.TrimSpace(opts.HomeDir)
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	prof, isoEnv, err := multiprofile.ActiveIsolationEnv(cfg, homeDir, prod, profileName)
	if err != nil {
		return err
	}
	var gate egress.GateSnapshot
	if printOnly {
		if ok, _ := DaemonHealth(cfg); ok {
			if snap, gerr := FetchGateSnapshot(ctx, cfg, false); gerr == nil {
				gate = snap
			}
		}
		if gate.EffectiveTimezone == "" {
			gate.EffectiveTimezone = cfg.Identity.Timezone
		}
		if gate.LastGood.EgressIP == "" {
			gate.LastGood.EgressIP = cfg.Egress.ExpectedIP
		}
	} else {
		var perr error
		gate, perr = Preflight(ctx, cfg, selfBin, false)
		if perr != nil {
			return perr
		}
	}
	cliBin, err := resolveProductBinary(prod, homeDir, cfg, opts)
	if err != nil {
		return err
	}
	env := buildProductIsolatedEnv(cfg, gate, prof, isoEnv, homeDir, cliBin, os.Environ())

	if printOnly {
		w := opts.Out
		if w == nil {
			w = os.Stdout
		}
		isoDesc := "原生默认目录（未覆盖隔离环境变量）"
		if prof.IsIsolated && prof.EnvVar != "" {
			isoDesc = fmt.Sprintf("%s=%s", prof.EnvVar, prof.EnvValue)
		}
		fmt.Fprintf(w, "product: %s\n", prof.Product)
		fmt.Fprintf(w, "binary:  %s\n", cliBin)
		fmt.Fprintf(w, "profile: %s (%s)\n", prof.Name, prof.Path)
		fmt.Fprintf(w, "iso_env: %s\n", isoDesc)
		fmt.Fprintf(w, "proxy:   %s (socks5: %s)\n", cfg.HTTPProxyURL(), cfg.SOCKS5ProxyURL())
		fmt.Fprintf(w, "egress:  %s (%s · TZ=%s · LANG=%s)\n", gate.LastGood.EgressIP, gate.LastGood.Country, gate.EffectiveTimezone, cfg.Identity.Language)
		fmt.Fprintf(w, "args:    %v\n", args)
		return nil
	}

	argv := append([]string{cliBin}, args...)
	if err := execReplaceOrRun(cliBin, argv, env); err != nil {
		cmd := exec.Command(cliBin, args...)
		cmd.Env = env
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	return nil
}
