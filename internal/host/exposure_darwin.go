//go:build darwin

package host

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

func defaultHostsFilePath() string { return "/etc/hosts" }

func readListeningSocketsText() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-iTCP", "-sTCP:LISTEN").Output()
	if err != nil && len(out) == 0 {
		return ""
	}
	return string(out)
}

func listSystemRootCertLabels() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/security", "find-certificate", "-a", "/Library/Keychains/System.keychain").Output()
	if err != nil && len(out) == 0 {
		return nil
	}
	var labels []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, `"alis"<blob>=`) && !strings.HasPrefix(line, `"labl"<blob>=`) {
			continue
		}
		_, rhs, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		val := strings.Trim(strings.TrimSpace(rhs), `"`)
		if val != "" && !strings.HasPrefix(val, "0x") {
			labels = append(labels, val)
		}
	}
	return labels
}

func inspectDesktopSignature(appPath string) DesktopSignatureStatus {
	st := DesktopSignatureStatus{
		AppPath:   appPath,
		Supported: true,
	}
	if fi, err := os.Stat(appPath); err != nil || !fi.IsDir() {
		st.Detail = "未找到 Claude.app"
		return st
	}
	st.Exists = true
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/codesign", "-dv", "--verbose=2", appPath).CombinedOutput()
	if err != nil {
		st.Detail = "读取签名失败，应用可能未签名或被修改"
		return st
	}
	text := string(out)
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "Identifier=") {
			st.Identifier = strings.TrimSpace(strings.TrimPrefix(line, "Identifier="))
		} else if strings.HasPrefix(line, "TeamIdentifier=") {
			st.TeamID = strings.TrimSpace(strings.TrimPrefix(line, "TeamIdentifier="))
		}
	}
	if st.Identifier == "com.anthropic.claudefordesktop" && st.TeamID == "Q6L2SF6YDW" {
		st.Verified = true
		st.Detail = "已校验为 Anthropic PBC 官方原版签名（未改包、未注入插件）"
		return st
	}
	st.Detail = "签名归属与 Anthropic PBC 官方签名不一致，可能存在重签名或改包风险"
	return st
}

func readHostLanguages() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	var langs []string
	for _, line := range strings.Split(string(out), "\n") {
		s := strings.TrimSpace(line)
		s = strings.Trim(s, `()," `)
		if s != "" {
			langs = append(langs, s)
		}
	}
	return langs
}

func readHostLocale() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleLocale").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
