//go:build !darwin

package host

func defaultHostsFilePath() string          { return "/etc/hosts" }
func readListeningSocketsText() string      { return "" }
func listSystemRootCertLabels() []string    { return nil }
func readHostLanguages() []string           { return nil }
func readHostLocale() string                { return "" }

func inspectDesktopSignature(appPath string) DesktopSignatureStatus {
	return DesktopSignatureStatus{
		AppPath:   appPath,
		Supported: false,
		Detail:    "当前系统暂不支持 macOS codesign 签名校验",
	}
}
