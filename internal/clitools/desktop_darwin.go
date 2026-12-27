//go:build darwin

package clitools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	claudeDesktopBundleID = "com.anthropic.claudefordesktop"
	claudeDesktopTeamID   = "Q6L2SF6YDW"
	officialDownloadHost  = "downloads.claude.ai"
	maxDesktopZipBytes    = 2 * 1024 * 1024 * 1024 // 2 GiB safety cap
)

// resolveClaudeDesktopAppPath returns the target Claude.app bundle path while protecting
// the real /Applications/Claude.app from unit tests that pass a temporary HomeDir.
func resolveClaudeDesktopAppPath(o EnvOptions) string {
	if p := strings.TrimSpace(o.ClaudeDesktopAppPath); p != "" {
		return filepath.Clean(p)
	}
	realHome, err := os.UserHomeDir()
	if err == nil && o.HomeDir != "" && filepath.Clean(o.HomeDir) != filepath.Clean(realHome) {
		return filepath.Join(o.HomeDir, "Applications", "Claude.app")
	}
	return "/Applications/Claude.app"
}

func readPlistValue(plistPath, key string) string {
	out, err := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print :"+key, plistPath).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func isDirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".peaceclaude-wcheck-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func inspectClaudeDesktop(o EnvOptions, spec toolSpec) ToolStatus {
	appPath := resolveClaudeDesktopAppPath(o)
	st := ToolStatus{
		ID:            spec.ID,
		Name:          spec.Name,
		Command:       spec.Command,
		PackageName:   spec.PackageName,
		InstallMethod: MethodNone,
	}
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if _, err := os.Stat(plistPath); err != nil {
		st.Note = fmt.Sprintf("未检测到 Claude Desktop (%s)", appPath)
		return st
	}
	ver := readPlistValue(plistPath, "CFBundleShortVersionString")
	if ver == "" {
		ver = readPlistValue(plistPath, "CFBundleVersion")
	}
	st.Installed = true
	st.InstallMethod = MethodAppBundle
	st.BinaryPath = appPath
	st.ResolvedPath = appPath
	st.CurrentVersion = ExtractVersion(ver)
	if st.CurrentVersion == "" {
		st.CurrentVersion = ver
	}
	parentDir := filepath.Dir(appPath)
	if isDirWritable(parentDir) {
		st.CanUpgrade = true
		st.UpgradeCommand = "官方签名校验直装 (downloads.claude.ai → " + appPath + ")"
		st.Note = "下载并校验 Anthropic 官方签名后，优雅退出旧版、原子替换并自动重启原隔离窗口"
	} else {
		st.CanUpgrade = false
		st.Note = fmt.Sprintf("当前用户对 %s 无写入权限，暂无法自动替换升级", parentDir)
	}
	return st
}

type desktopReleasesDoc struct {
	CurrentRelease string `json:"currentRelease"`
	Releases       []struct {
		Version  string `json:"version"`
		UpdateTo struct {
			Name    string `json:"name"`
			Version string `json:"version"`
			URL     string `json:"url"`
		} `json:"updateTo"`
	} `json:"releases"`
}

func validateDesktopDownloadURL(releasesURL, downloadURL string) error {
	du, err := url.Parse(strings.TrimSpace(downloadURL))
	if err != nil || du.Host == "" {
		return errors.New("更新清单中的下载地址无效")
	}
	ru, _ := url.Parse(strings.TrimSpace(releasesURL))
	usingOfficial := ru == nil || strings.EqualFold(ru.Host, officialDownloadHost)
	if usingOfficial {
		if !strings.EqualFold(du.Scheme, "https") || !strings.EqualFold(du.Host, officialDownloadHost) {
			return fmt.Errorf("安全拒绝：下载地址 %s 不在官方域名 %s 白名单内", du.String(), officialDownloadHost)
		}
		return nil
	}
	// Custom mock releases endpoint (unit tests): restrict download URL to same host.
	if !strings.EqualFold(du.Host, ru.Host) {
		return fmt.Errorf("安全拒绝：测试清单下载地址 host (%s) 与清单源 (%s) 不一致", du.Host, ru.Host)
	}
	return nil
}

func parseDesktopReleases(raw []byte, releasesURL string) (ver, dlURL string, err error) {
	var doc desktopReleasesDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return "", "", fmt.Errorf("解析 Claude Desktop 更新清单失败: %w", err)
	}
	want := ExtractVersion(doc.CurrentRelease)
	if !IsValidSemver(want) {
		return "", "", errors.New("Claude Desktop 更新清单缺少有效 currentRelease 版本号")
	}
	for _, r := range doc.Releases {
		rv := ExtractVersion(r.Version)
		if rv == "" {
			rv = ExtractVersion(r.UpdateTo.Version)
		}
		if rv == want && strings.TrimSpace(r.UpdateTo.URL) != "" {
			dlURL = strings.TrimSpace(r.UpdateTo.URL)
			break
		}
	}
	if dlURL == "" && len(doc.Releases) > 0 {
		dlURL = strings.TrimSpace(doc.Releases[0].UpdateTo.URL)
	}
	if dlURL == "" {
		return "", "", errors.New("Claude Desktop 更新清单缺少安装包下载地址")
	}
	if err := validateDesktopDownloadURL(releasesURL, dlURL); err != nil {
		return "", "", err
	}
	return want, dlURL, nil
}

func checkLatestClaudeDesktop(ctx context.Context, o EnvOptions) (latest, dlURL, source, errMsg string) {
	o = o.Resolved()
	raw, err := fetchBody(ctx, o, o.ClaudeDesktopReleasesURL, false)
	if err == nil {
		v, u, perr := parseDesktopReleases(raw, o.ClaudeDesktopReleasesURL)
		if perr == nil {
			return v, u, "downloads.claude.ai", ""
		}
		return "", "", "", perr.Error()
	}
	if o.HTTPProxyURL != "" && o.HTTPClient == nil {
		rawP, errP := fetchBody(ctx, o, o.ClaudeDesktopReleasesURL, true)
		if errP == nil {
			v, u, perr := parseDesktopReleases(rawP, o.ClaudeDesktopReleasesURL)
			if perr == nil {
				return v, u, "downloads.claude.ai(proxy)", ""
			}
			return "", "", "", perr.Error()
		}
		err = errP
	}
	return "", "", "", SanitizeOutput(err.Error(), 240)
}

func downloadClientFor(o EnvOptions, useProxy bool) *http.Client {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	tr := &http.Transport{
		Proxy: nil,
	}
	if useProxy && o.HTTPProxyURL != "" {
		if pu, err := url.Parse(o.HTTPProxyURL); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{
		Timeout:   o.DesktopUpgradeTimeout,
		Transport: tr,
	}
}

func downloadFileWithProgress(ctx context.Context, o EnvOptions, targetURL, destPath string, useProxy bool, progressFn func(string)) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "PeaceClaude-DesktopUpdater/0.3")
	resp, err := downloadClientFor(o, useProxy).Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("下载失败 HTTP %d", resp.StatusCode)
	}
	expected := resp.ContentLength
	if expected > maxDesktopZipBytes {
		return 0, fmt.Errorf("安装包体积异常（%d bytes）", expected)
	}
	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}
	buf := make([]byte, 256*1024)
	var written int64
	lastReport := time.Time{}
	report := func(force bool) {
		if progressFn == nil {
			return
		}
		now := time.Now()
		if !force && now.Sub(lastReport) < 500*time.Millisecond {
			return
		}
		lastReport = now
		mbDone := float64(written) / (1024 * 1024)
		if expected > 0 {
			pct := int(float64(written) * 100 / float64(expected))
			if pct > 100 {
				pct = 100
			}
			mbTotal := float64(expected) / (1024 * 1024)
			progressFn(fmt.Sprintf("正在下载官方包 %d%% (%.1f / %.1f MB)…", pct, mbDone, mbTotal))
		} else {
			progressFn(fmt.Sprintf("正在下载官方包 (%.1f MB)…", mbDone))
		}
	}
	report(true)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if written+int64(n) > maxDesktopZipBytes {
				_ = f.Close()
				return written, errors.New("安装包超出最大允许体积")
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				_ = f.Close()
				return written, werr
			}
			written += int64(n)
			report(false)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = f.Close()
			return written, rerr
		}
	}
	if err := f.Close(); err != nil {
		return written, err
	}
	if expected > 0 && written != expected {
		return written, fmt.Errorf("安装包下载不完整（实际 %d 字节，预期 %d 字节）", written, expected)
	}
	report(true)
	return written, nil
}

func findExtractedClaudeApp(root string) (string, error) {
	direct := filepath.Join(root, "Claude.app")
	if fi, err := os.Stat(direct); err == nil && fi.IsDir() {
		return direct, nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if strings.EqualFold(e.Name(), "Claude.app") {
			return filepath.Join(root, e.Name()), nil
		}
		nested := filepath.Join(root, e.Name(), "Claude.app")
		if fi, err := os.Stat(nested); err == nil && fi.IsDir() {
			return nested, nil
		}
	}
	return "", errors.New("解压后未找到 Claude.app")
}

func verifyClaudeDesktopBundle(ctx context.Context, appPath string, skipCodesign bool) (string, error) {
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if _, err := os.Stat(plistPath); err != nil {
		return "", fmt.Errorf("缺少 Info.plist: %w", err)
	}
	bid := readPlistValue(plistPath, "CFBundleIdentifier")
	if bid != claudeDesktopBundleID {
		return "", fmt.Errorf("Bundle ID 校验失败（实际 %q，预期 %q）", bid, claudeDesktopBundleID)
	}
	ver := ExtractVersion(readPlistValue(plistPath, "CFBundleShortVersionString"))
	if ver == "" {
		ver = ExtractVersion(readPlistValue(plistPath, "CFBundleVersion"))
	}
	if !IsValidSemver(ver) {
		return "", fmt.Errorf("安装包版本号无效: %q", ver)
	}
	if skipCodesign {
		return ver, nil
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/codesign", "--verify", "--deep", "--strict", appPath).CombinedOutput(); err != nil {
		return "", fmt.Errorf("Anthropic 代码签名校验失败: %s", SanitizeOutput(string(out), 320))
	}
	dvOut, err := exec.CommandContext(ctx, "/usr/bin/codesign", "-dv", "--verbose=2", appPath).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("读取签名信息失败: %s", SanitizeOutput(string(dvOut), 320))
	}
	dvStr := string(dvOut)
	if !strings.Contains(dvStr, "Identifier="+claudeDesktopBundleID) || !strings.Contains(dvStr, "TeamIdentifier="+claudeDesktopTeamID) {
		return "", errors.New("代码签名归属校验失败：非 Anthropic PBC 官方签名 (TeamID Q6L2SF6YDW)")
	}
	return ver, nil
}

func upgradeClaudeDesktop(
	ctx context.Context,
	o EnvOptions,
	progressFn func(string),
	preSwapFn func(EnvOptions) (any, error),
) (UpgradeResult, any) {
	start := time.Now()
	o = o.Resolved()
	spec := toolSpecs[ToolClaudeDesktop]
	pre := inspectClaudeDesktop(o, spec)
	appPath := resolveClaudeDesktopAppPath(o)
	res := UpgradeResult{
		ID:          ToolClaudeDesktop,
		Name:        spec.Name,
		FromVersion: pre.CurrentVersion,
		Command:     pre.UpgradeCommand,
	}
	emit := func(msg string) {
		if progressFn != nil {
			progressFn(msg)
		}
	}
	fail := func(msg string) (UpgradeResult, any) {
		res.OK = false
		res.Message = msg
		res.DurationMs = time.Since(start).Milliseconds()
		return res, nil
	}

	if !pre.Installed {
		return fail(pre.Note)
	}
	if !pre.CanUpgrade {
		return fail(pre.Note)
	}

	uctx, cancel := context.WithTimeout(ctx, o.DesktopUpgradeTimeout)
	defer cancel()

	emit("正在查询官方最新桌面版清单…")
	latestVer, dlURL, src, errMsg := checkLatestClaudeDesktop(uctx, o)
	if errMsg != "" {
		return fail("查询 Claude Desktop 最新版本失败: " + errMsg)
	}
	if pre.CurrentVersion != "" && CompareSemver(pre.CurrentVersion, latestVer) >= 0 {
		res.OK = true
		res.ToVersion = pre.CurrentVersion
		res.Message = fmt.Sprintf("Claude Desktop 已是最新版本 %s", pre.CurrentVersion)
		res.DurationMs = time.Since(start).Milliseconds()
		return res, nil
	}

	parentDir := filepath.Dir(appPath)
	stageDir, err := os.MkdirTemp(parentDir, ".peaceclaude-desktop-update-*")
	if err != nil {
		return fail(fmt.Sprintf("创建临时升级目录失败 (%s): %v", parentDir, err))
	}
	defer os.RemoveAll(stageDir)

	zipPath := filepath.Join(stageDir, "Claude.zip")
	if _, err := downloadFileWithProgress(uctx, o, dlURL, zipPath, false, emit); err != nil {
		if o.HTTPProxyURL != "" && o.HTTPClient == nil {
			emit("直连下载失败，正在切换静态代理重试…")
			if _, errP := downloadFileWithProgress(uctx, o, dlURL, zipPath, true, emit); errP != nil {
				return fail("下载官方安装包失败: " + SanitizeOutput(errP.Error(), 240))
			}
		} else {
			return fail("下载官方安装包失败: " + SanitizeOutput(err.Error(), 240))
		}
	}

	emit("正在解压安装包…")
	extractDir := filepath.Join(stageDir, "extracted")
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return fail("创建解压目录失败: " + err.Error())
	}
	if out, err := exec.CommandContext(uctx, "/usr/bin/ditto", "-xk", zipPath, extractDir).CombinedOutput(); err != nil {
		return fail("解压安装包失败: " + SanitizeOutput(string(out), 280))
	}

	extractedApp, err := findExtractedClaudeApp(extractDir)
	if err != nil {
		return fail(err.Error())
	}

	emit("正在校验 Anthropic 官方代码签名…")
	newVer, err := verifyClaudeDesktopBundle(uctx, extractedApp, o.SkipCodesignVerify)
	if err != nil {
		return fail(err.Error())
	}
	if pre.CurrentVersion != "" && CompareSemver(pre.CurrentVersion, newVer) > 0 {
		return fail(fmt.Sprintf("安全拒绝降级安装：包内版本 %s 低于当前版本 %s", newVer, pre.CurrentVersion))
	}

	var swapState any
	if preSwapFn != nil {
		emit("正在优雅退出旧版 Claude Desktop…")
		var perr error
		swapState, perr = preSwapFn(o)
		if perr != nil {
			res.OK = false
			res.Message = "准备替换旧版时失败: " + perr.Error()
			res.DurationMs = time.Since(start).Milliseconds()
			return res, swapState
		}
	}

	emit(fmt.Sprintf("正在原子替换 %s…", appPath))
	backupPath := filepath.Join(stageDir, "Claude.old.app")
	if err := os.Rename(appPath, backupPath); err != nil {
		res.OK = false
		res.Message = fmt.Sprintf("备份旧版应用失败 (%s): %v", appPath, err)
		res.DurationMs = time.Since(start).Milliseconds()
		return res, swapState
	}
	if err := os.Rename(extractedApp, appPath); err != nil {
		// Immediate rollback to keep the user's app intact.
		_ = os.Rename(backupPath, appPath)
		res.OK = false
		res.Message = fmt.Sprintf("替换新版应用失败（已自动回滚旧版）: %v", err)
		res.DurationMs = time.Since(start).Milliseconds()
		return res, swapState
	}
	_ = os.RemoveAll(backupPath)
	_ = exec.CommandContext(uctx, "/usr/bin/xattr", "-dr", "com.apple.quarantine", appPath).Run()

	res.OK = true
	res.Upgraded = true
	res.ToVersion = newVer
	res.OutputTail = fmt.Sprintf("source=%s\nurl=%s\napp=%s\nfrom=%s\nto=%s", src, dlURL, appPath, pre.CurrentVersion, newVer)
	res.Message = fmt.Sprintf("Claude Desktop 已从 %s 无缝升级到 %s（官方签名已校验）", pre.CurrentVersion, newVer)
	res.DurationMs = time.Since(start).Milliseconds()
	return res, swapState
}
