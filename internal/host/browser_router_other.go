//go:build !darwin

package host

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

func browserRouterSupported() bool             { return false }
func DiscoverInstalledBrowsers() []InstalledBrowser { return nil }
func DetectSystemDefaultBrowser() string       { return "" }
func SetMacOSDefaultBrowser(string) error      { return errors.New("当前系统暂不支持一键切换默认浏览器") }
func OpenDefaultBrowserSystemSettings() error  { return errors.New("当前系统暂不支持打开 macOS 默认浏览器设置") }

func OpenInFallbackBrowser(_ InstalledBrowser, rawURL string) error {
	cleanURL := strings.TrimSpace(rawURL)
	if !strings.HasPrefix(strings.ToLower(cleanURL), "http://") && !strings.HasPrefix(strings.ToLower(cleanURL), "https://") {
		return errors.New("仅允许转发 http/https 链接")
	}
	if runtime.GOOS == "windows" {
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", cleanURL).Start()
	}
	return exec.Command("xdg-open", cleanURL).Start()
}
