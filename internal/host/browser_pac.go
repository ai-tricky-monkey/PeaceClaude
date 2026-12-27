package host

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/proxy"
)

const activeServicesCacheTTL = 15 * time.Second

var (
	activeServicesMu       sync.Mutex
	activeServicesCache    []string
	activeServicesCachedAt time.Time
)

type BrowserPACStatus struct {
	PACURL             string   `json:"pac_url"`
	SystemPACEnable    bool     `json:"system_pac_enabled"`
	CurrentPACURL      string   `json:"current_pac_url,omitempty"`
	ActiveServices     []string `json:"active_services,omitempty"`
	MatchesPeace       bool     `json:"matches_peaceclaude"`
	ExternallyDisabled bool     `json:"externally_disabled,omitempty"`
	Note               string   `json:"note"`
}

func PeacePACURL(cfg *config.Config) string {
	if cfg == nil {
		cfg = config.Default()
	}
	return cfg.ControlURL() + "/peaceclaude.pac"
}

// PeaceVersionedPACURL returns the PeaceGate PAC URL tagged with a deterministic
// content hash query parameter so OS proxy reconfiguration broadcasts cache-busting reloads.
func PeaceVersionedPACURL(cfg *config.Config) string {
	if cfg == nil {
		cfg = config.Default()
	}
	sum := sha256.Sum256([]byte(proxy.RenderPAC(cfg, "")))
	return PeacePACURL(cfg) + "?v=" + hex.EncodeToString(sum[:5])
}

// PeacePACURLs returns all supported PeaceGate PAC endpoint URLs (primary + alias).
func PeacePACURLs(cfg *config.Config) []string {
	if cfg == nil {
		cfg = config.Default()
	}
	base := cfg.ControlURL()
	return []string{
		base + "/peaceclaude.pac",
		base + "/peacegate.pac",
	}
}

func isPeacePACURL(cfg *config.Config, candidate string) bool {
	cand := strings.TrimSpace(candidate)
	if cand == "" {
		return false
	}
	for _, u := range PeacePACURLs(cfg) {
		if cand == u || strings.HasPrefix(cand, u+"?") {
			return true
		}
	}
	return false
}

func evaluateBrowserPACStatus(cfg *config.Config, st BrowserPACStatus) BrowserPACStatus {
	if st.PACURL == "" {
		st.PACURL = PeacePACURL(cfg)
	}
	st.MatchesPeace = st.SystemPACEnable && isPeacePACURL(cfg, st.CurrentPACURL)
	st.ExternallyDisabled = !st.MatchesPeace && cfg != nil && cfg.ShouldAutoEnableBrowserPAC()
	if st.Note != "" {
		return st
	}
	if st.MatchesPeace {
		if cfg != nil && cfg.Shield.ProxyAuthDomains {
			st.Note = "系统 PAC 已指向 PeaceClaude：Claude 与 Google/Apple 登录辅助域将走静态 IP 网关，其余网站保持本机正常网络直连。"
		} else {
			st.Note = "系统 PAC 已指向 PeaceClaude（严格仅 Claude 模式）：仅 Claude/Anthropic 域名与官方 IP 走静态 IP 网关，Google 登录与一切其余网站均走本机正常直连。"
		}
	} else if st.ExternallyDisabled {
		if st.SystemPACEnable && strings.TrimSpace(st.CurrentPACURL) != "" {
			st.Note = "检测到系统 PAC 已被外部程序（如飞连/代理软件）覆盖为 " + strings.TrimSpace(st.CurrentPACURL) + "；隔离浏览器与 Desktop 仍受保护，如需保护普通浏览器可一键恢复。"
		} else {
			st.Note = "检测到系统 PAC 已被外部程序（如飞连/企业安全客户端）关闭；隔离浏览器与 Desktop 仍受保护，如需保护普通浏览器可一键恢复。"
		}
	} else {
		st.Note = "普通浏览器目前未绑定 PeaceClaude PAC；默认严格仅将 Claude 相关域名路由至静态 IP，可在「网络与策略」或此处一键恢复开启。"
	}
	return st
}

func InspectBrowserPAC(cfg *config.Config) BrowserPACStatus {
	pacURL := PeacePACURL(cfg)
	st := BrowserPACStatus{
		PACURL: pacURL,
	}

	switch runtime.GOOS {
	case "windows":
		st = inspectWindowsPAC(cfg, st)
	case "linux":
		st = inspectLinuxPAC(cfg, st)
	default:
		if out, err := exec.Command("scutil", "--proxy").Output(); err == nil {
			for _, ln := range strings.Split(string(out), "\n") {
				k, v, ok := strings.Cut(strings.TrimSpace(ln), ":")
				if !ok {
					continue
				}
				k = strings.TrimSpace(k)
				v = strings.TrimSpace(v)
				switch k {
				case "ProxyAutoConfigEnable":
					st.SystemPACEnable = (v == "1")
				case "ProxyAutoConfigURLString":
					st.CurrentPACURL = v
				}
			}
		}
		st.ActiveServices = listActiveNetworkServices()
	}

	return evaluateBrowserPACStatus(cfg, st)
}

const winInternetSettingsKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`

func parseWindowsRegAutoConfigURL(out string) string {
	for _, ln := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(ln)
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) >= 3 && strings.EqualFold(fields[0], "AutoConfigURL") && strings.HasPrefix(strings.ToUpper(fields[1]), "REG_") {
			// Preserve remainder after the REG_* type token verbatim.
			idx := strings.Index(trimmed, fields[1])
			if idx >= 0 {
				val := strings.TrimSpace(trimmed[idx+len(fields[1]):])
				if val != "" {
					return val
				}
			}
		}
	}
	return ""
}

func isWindowsRegNotFoundErr(out string) bool {
	lower := strings.ToLower(out)
	return strings.Contains(lower, "unable to find") ||
		strings.Contains(out, "找不到") ||
		strings.Contains(lower, "not found")
}

func inspectWindowsPAC(_ *config.Config, st BrowserPACStatus) BrowserPACStatus {
	st.ActiveServices = []string{"Windows Internet Settings"}
	out, err := exec.Command("reg", "query", winInternetSettingsKey, "/v", "AutoConfigURL").Output()
	if err != nil {
		return st
	}
	val := parseWindowsRegAutoConfigURL(string(out))
	if val != "" {
		st.CurrentPACURL = val
		st.SystemPACEnable = strings.HasPrefix(strings.ToLower(val), "http")
	}
	return st
}

func inspectLinuxPAC(_ *config.Config, st BrowserPACStatus) BrowserPACStatus {
	if _, err := exec.LookPath("gsettings"); err != nil {
		st.Note = "当前 Linux 环境未检测到 GNOME gsettings，浏览器可在扩展设置或启动参数指定 PAC：" + st.PACURL
		return st
	}
	st.ActiveServices = []string{"GNOME System Proxy"}
	if modeOut, err := exec.Command("gsettings", "get", "org.gnome.system.proxy", "mode").Output(); err == nil {
		st.SystemPACEnable = strings.Contains(strings.TrimSpace(string(modeOut)), "auto")
	}
	if urlOut, err := exec.Command("gsettings", "get", "org.gnome.system.proxy", "autoconfig-url").Output(); err == nil {
		st.CurrentPACURL = strings.Trim(strings.TrimSpace(string(urlOut)), "'\"")
	}
	return st
}

func listActiveNetworkServices() []string {
	activeServicesMu.Lock()
	if time.Since(activeServicesCachedAt) < activeServicesCacheTTL && activeServicesCache != nil {
		cp := append([]string(nil), activeServicesCache...)
		activeServicesMu.Unlock()
		return cp
	}
	activeServicesMu.Unlock()

	return listActiveNetworkServicesFresh()
}

func listActiveNetworkServicesFresh() []string {
	out, err := exec.Command("networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return nil
	}
	var services []string
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "An asterisk") || strings.HasPrefix(line, "*") {
			continue
		}
		// Prefer standard desktop/laptop network interfaces; skip VPN virtual tunnels (e.g. Feilian/utun).
		lower := strings.ToLower(line)
		if strings.Contains(lower, "vpn") || strings.Contains(lower, "tailscale") || strings.Contains(lower, "clash") {
			continue
		}
		if info, err := exec.Command("networksetup", "-getinfo", line).Output(); err == nil {
			txt := string(info)
			if strings.Contains(txt, "IP address: ") && !strings.Contains(txt, "IP address: none") {
				services = append(services, line)
			}
		}
	}
	if len(services) == 0 {
		// Fallback to Wi-Fi if present even when offline.
		for _, raw := range strings.Split(string(out), "\n") {
			line := strings.TrimSpace(raw)
			if strings.EqualFold(line, "Wi-Fi") {
				services = append(services, line)
			}
		}
	}
	activeServicesMu.Lock()
	activeServicesCache = append([]string(nil), services...)
	activeServicesCachedAt = time.Now()
	activeServicesMu.Unlock()
	return services
}

func SetSystemBrowserPAC(cfg *config.Config, enabled bool, dryRun bool) (BrowserPACStatus, []string, error) {
	pacURL := PeaceVersionedPACURL(cfg)
	switch runtime.GOOS {
	case "windows":
		var cmds []string
		if enabled {
			cmds = append(cmds, fmt.Sprintf(`reg add %q /v AutoConfigURL /t REG_SZ /d %q /f`, winInternetSettingsKey, pacURL))
			if !dryRun {
				if out, err := exec.Command("reg", "add", winInternetSettingsKey, "/v", "AutoConfigURL", "/t", "REG_SZ", "/d", pacURL, "/f").CombinedOutput(); err != nil {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("Windows PAC 写入失败: %v (%s)", err, strings.TrimSpace(string(out)))
				}
				notifyWindowsProxyChanged()
			}
		} else {
			cmds = append(cmds, fmt.Sprintf(`reg delete %q /v AutoConfigURL /f`, winInternetSettingsKey))
			if !dryRun {
				if out, err := exec.Command("reg", "delete", winInternetSettingsKey, "/v", "AutoConfigURL", "/f").CombinedOutput(); err != nil && !isWindowsRegNotFoundErr(string(out)) {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("Windows PAC 清理失败: %v (%s)", err, strings.TrimSpace(string(out)))
				}
				notifyWindowsProxyChanged()
			}
		}
		return InspectBrowserPAC(cfg), cmds, nil

	case "linux":
		if _, err := exec.LookPath("gsettings"); err != nil {
			return InspectBrowserPAC(cfg), nil, fmt.Errorf("未检测到 GNOME gsettings，请手动设置系统或浏览器 PAC: %s", pacURL)
		}
		var cmds []string
		if enabled {
			cmds = append(cmds, fmt.Sprintf("gsettings set org.gnome.system.proxy autoconfig-url %q", pacURL))
			cmds = append(cmds, "gsettings set org.gnome.system.proxy mode 'auto'")
			if !dryRun {
				if out, err := exec.Command("gsettings", "set", "org.gnome.system.proxy", "autoconfig-url", pacURL).CombinedOutput(); err != nil {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("gsettings autoconfig-url: %v (%s)", err, strings.TrimSpace(string(out)))
				}
				if out, err := exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "auto").CombinedOutput(); err != nil {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("gsettings mode: %v (%s)", err, strings.TrimSpace(string(out)))
				}
			}
		} else {
			cmds = append(cmds, "gsettings set org.gnome.system.proxy mode 'none'")
			cmds = append(cmds, "gsettings reset org.gnome.system.proxy autoconfig-url")
			if !dryRun {
				_ = exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "none").Run()
				if cur := inspectLinuxPAC(cfg, BrowserPACStatus{PACURL: pacURL}); isPeacePACURL(cfg, cur.CurrentPACURL) {
					_ = exec.Command("gsettings", "reset", "org.gnome.system.proxy", "autoconfig-url").Run()
				}
			}
		}
		return InspectBrowserPAC(cfg), cmds, nil
	}

	services := listActiveNetworkServicesFresh()
	if len(services) == 0 {
		return InspectBrowserPAC(cfg), nil, fmt.Errorf("未检测到活跃的 macOS 网络服务（如 Wi-Fi / 以太网）")
	}
	var cmds []string
	for _, svc := range services {
		if enabled {
			cmds = append(cmds, fmt.Sprintf("networksetup -setautoproxyurl %q %q", svc, pacURL))
			cmds = append(cmds, fmt.Sprintf("networksetup -setautoproxystate %q on", svc))
			if !dryRun {
				if out, err := exec.Command("networksetup", "-setautoproxyurl", svc, pacURL).CombinedOutput(); err != nil {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("setautoproxyurl %s: %v (%s)", svc, err, strings.TrimSpace(string(out)))
				}
				if out, err := exec.Command("networksetup", "-setautoproxystate", svc, "on").CombinedOutput(); err != nil {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("setautoproxystate %s on: %v (%s)", svc, err, strings.TrimSpace(string(out)))
				}
			}
		} else {
			cmds = append(cmds, fmt.Sprintf("networksetup -setautoproxystate %q off", svc))
			if !dryRun {
				if out, err := exec.Command("networksetup", "-setautoproxystate", svc, "off").CombinedOutput(); err != nil {
					return InspectBrowserPAC(cfg), cmds, fmt.Errorf("setautoproxystate %s off: %v (%s)", svc, err, strings.TrimSpace(string(out)))
				}
			}
		}
	}
	return InspectBrowserPAC(cfg), cmds, nil
}

// RefreshSystemBrowserPAC updates the active system PAC URL to the latest content-hashed
// version when PeaceClaude PAC is currently enabled and the active URL differs.
func RefreshSystemBrowserPAC(cfg *config.Config) (bool, BrowserPACStatus, error) {
	st := InspectBrowserPAC(cfg)
	if !st.MatchesPeace {
		return false, st, nil
	}
	wantURL := PeaceVersionedPACURL(cfg)
	if st.CurrentPACURL == wantURL {
		return false, st, nil
	}
	nextSt, _, err := SetSystemBrowserPAC(cfg, true, false)
	return true, nextSt, err
}
