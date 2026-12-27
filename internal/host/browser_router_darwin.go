//go:build darwin

package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func browserRouterSupported() bool { return true }

var macBrowserAppNames = []string{
	"Dia.app",
	"Arc.app",
	"Google Chrome.app",
	"Brave Browser.app",
	"Microsoft Edge.app",
	"Firefox.app",
	"Zen.app",
	"Vivaldi.app",
	"Opera.app",
	"Orion.app",
	"Safari.app",
}

func readPlistField(plistPath, key string) string {
	out, err := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print :"+key, plistPath).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// DiscoverInstalledBrowsers scans standard macOS application folders for non-PeaceClaude browsers.
func DiscoverInstalledBrowsers() []InstalledBrowser {
	home, _ := os.UserHomeDir()
	roots := []string{"/Applications", filepath.Join(home, "Applications"), "/System/Applications"}
	seen := map[string]bool{}
	var out []InstalledBrowser
	for _, root := range roots {
		for _, appName := range macBrowserAppNames {
			appPath := filepath.Join(root, appName)
			plistPath := filepath.Join(appPath, "Contents", "Info.plist")
			if _, err := os.Stat(plistPath); err != nil {
				continue
			}
			bundleID := readPlistField(plistPath, "CFBundleIdentifier")
			if bundleID == "" || strings.EqualFold(bundleID, PeaceClaudeBundleID) || seen[strings.ToLower(bundleID)] {
				continue
			}
			name := readPlistField(plistPath, "CFBundleDisplayName")
			if name == "" {
				name = readPlistField(plistPath, "CFBundleName")
			}
			if name == "" {
				name = strings.TrimSuffix(appName, ".app")
			}
			seen[strings.ToLower(bundleID)] = true
			out = append(out, InstalledBrowser{
				BundleID: bundleID,
				Name:     name,
				AppPath:  appPath,
			})
		}
	}
	return out
}

// DetectSystemDefaultBrowser returns the bundle ID currently registered as the macOS https handler.
func DetectSystemDefaultBrowser() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	plistPath := filepath.Join(home, "Library", "Preferences", "com.apple.LaunchServices", "com.apple.launchservices.secure.plist")
	raw, err := exec.Command("plutil", "-convert", "json", "-o", "-", plistPath).Output()
	if err != nil || len(raw) == 0 {
		return ""
	}
	var doc struct {
		LSHandlers []struct {
			LSHandlerURLScheme string `json:"LSHandlerURLScheme"`
			LSHandlerRoleAll   string `json:"LSHandlerRoleAll"`
		} `json:"LSHandlers"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return ""
	}
	for _, h := range doc.LSHandlers {
		if strings.EqualFold(h.LSHandlerURLScheme, "https") && strings.TrimSpace(h.LSHandlerRoleAll) != "" {
			return strings.TrimSpace(h.LSHandlerRoleAll)
		}
	}
	return ""
}

// OpenInFallbackBrowser explicitly opens rawURL in target using `open -b` / `open -a`
// (never bare `open <url>`) to guarantee zero recursion when PeaceClaude is default browser.
func OpenInFallbackBrowser(target InstalledBrowser, rawURL string) error {
	cleanURL := strings.TrimSpace(rawURL)
	if !strings.HasPrefix(strings.ToLower(cleanURL), "http://") && !strings.HasPrefix(strings.ToLower(cleanURL), "https://") {
		return errors.New("仅允许转发 http/https 链接")
	}
	bid := strings.TrimSpace(target.BundleID)
	appPath := strings.TrimSpace(target.AppPath)
	if strings.EqualFold(bid, PeaceClaudeBundleID) {
		return errors.New("安全拒绝：日常转交浏览器不能设置为 PeaceClaude 自身")
	}
	var cmd *exec.Cmd
	switch {
	case bid != "":
		cmd = exec.Command("/usr/bin/open", "-b", bid, cleanURL)
	case appPath != "":
		cmd = exec.Command("/usr/bin/open", "-a", appPath, cleanURL)
	default:
		return errors.New("未找到可用的日常转交浏览器")
	}
	return cmd.Start()
}

// SetMacOSDefaultBrowser requests macOS LaunchServices to switch http/https default handlers.
// macOS may display a native confirmation dialog ("Use PeaceClaude?").
func SetMacOSDefaultBrowser(bundleID string) error {
	bid := strings.TrimSpace(bundleID)
	if bid == "" {
		return errors.New("bundle_id 不能为空")
	}
	swiftCode := fmt.Sprintf(`
import CoreServices
import Foundation
let bid = %q as CFString
let s1 = LSSetDefaultHandlerForURLScheme("http" as CFString, bid)
let s2 = LSSetDefaultHandlerForURLScheme("https" as CFString, bid)
if s1 != noErr && s2 != noErr {
  fputs("LSSetDefaultHandlerForURLScheme failed: \(s1)/\(s2)\n", stderr)
  exit(1)
}
`, bid)
	if swiftBin, err := exec.LookPath("swift"); err == nil {
		cmd := exec.Command(swiftBin, "-")
		cmd.Stdin = strings.NewReader(swiftCode)
		if out, rerr := cmd.CombinedOutput(); rerr != nil {
			return fmt.Errorf("设置默认浏览器失败: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}
	return errors.New("未找到 swift 命令，请点击「打开系统设置」手动切换默认浏览器")
}

// OpenDefaultBrowserSystemSettings opens macOS Desktop & Dock settings where Default web browser lives.
func OpenDefaultBrowserSystemSettings() error {
	return exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.Desktop-Settings.extension").Start()
}
