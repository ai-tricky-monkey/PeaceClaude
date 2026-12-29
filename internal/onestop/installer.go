package onestop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"peaceclaude/internal/clitools"
)

const (
	DefaultClaudeReleasesURL   = "https://downloads.claude.ai/releases/darwin/universal/RELEASES.json"
	DefaultChatGPTCaskURL      = "https://formulae.brew.sh/api/cask/chatgpt.json"
	DefaultAntigravityCaskURL  = "https://formulae.brew.sh/api/cask/antigravity.json"
	DefaultCursorDownloadBase  = "https://www.cursor.com/api/download"
	defaultNPMRegistryURL      = "https://registry.npmjs.org"
	maxInstallerBytes          = 2 * 1024 * 1024 * 1024 // 2 GiB safety limit
	defaultManifestHTTPTimeout = 20 * time.Second
	defaultDownloadTimeout     = 15 * time.Minute
)

// InstallerEnv makes paths, platform, HTTP clients, manifest sources, and commands injectable for tests.
type InstallerEnv struct {
	HomeDir                string
	AppsDir                string
	PathEnv                string
	GOOS                   string
	GOARCH                 string
	HTTPProxyURL           string
	HTTPClient             *http.Client
	SkipCodesignVerify     bool
	ClaudeManifestURL      string
	ChatGPTManifestURL     string
	AntigravityManifestURL string
	CursorManifestURL      string
	NPMRegistryURL         string
	RunCmdFn               func(ctx context.Context, name string, args []string, env []string) ([]byte, error)
}

func (e InstallerEnv) resolved() InstallerEnv {
	if e.GOOS == "" {
		e.GOOS = runtime.GOOS
	}
	if e.GOARCH == "" {
		e.GOARCH = runtime.GOARCH
	}
	realHome, _ := os.UserHomeDir()
	if strings.TrimSpace(e.HomeDir) == "" {
		e.HomeDir = realHome
	}
	if strings.TrimSpace(e.PathEnv) == "" {
		e.PathEnv = os.Getenv("PATH")
	}
	if strings.TrimSpace(e.AppsDir) == "" {
		if e.GOOS == "darwin" {
			// Sandbox guard: never touch real /Applications when HomeDir points to a temp directory.
			if realHome != "" && e.HomeDir != "" && filepath.Clean(e.HomeDir) != filepath.Clean(realHome) {
				e.AppsDir = filepath.Join(e.HomeDir, "Applications")
			} else {
				e.AppsDir = "/Applications"
			}
		} else if e.HomeDir != "" {
			e.AppsDir = filepath.Join(e.HomeDir, "Applications")
		}
	}
	if strings.TrimSpace(e.ClaudeManifestURL) == "" {
		e.ClaudeManifestURL = DefaultClaudeReleasesURL
	}
	if strings.TrimSpace(e.ChatGPTManifestURL) == "" {
		e.ChatGPTManifestURL = DefaultChatGPTCaskURL
	}
	if strings.TrimSpace(e.AntigravityManifestURL) == "" {
		e.AntigravityManifestURL = DefaultAntigravityCaskURL
	}
	if strings.TrimSpace(e.CursorManifestURL) == "" {
		plat := "darwin-arm64"
		if e.GOARCH == "amd64" {
			plat = "darwin-x64"
		}
		e.CursorManifestURL = DefaultCursorDownloadBase + "?platform=" + plat + "&releaseTrack=stable"
	}
	if strings.TrimSpace(e.NPMRegistryURL) == "" {
		e.NPMRegistryURL = defaultNPMRegistryURL
	}
	return e
}

type productSpec struct {
	ID              string
	Name            string
	Subtitle        string
	PackID          string
	PackRequired    bool
	AppName         string
	AltAppNames     []string
	BundleID        string
	TeamID          string
	AllowedHost     string
	AllowedPrefix   string
	OfficialURL     string
	CLIToolID       clitools.ToolID
	CLICommand      string
	CLIPackage      string
	ARM64OnlyDarwin bool
}

var productSpecs = map[string]productSpec{
	ProductClaude: {
		ID:            ProductClaude,
		Name:          "Claude",
		Subtitle:      "Claude Desktop + Claude Code CLI + 隐私防采集矩阵",
		PackID:        "claude",
		PackRequired:  true,
		AppName:       "Claude.app",
		BundleID:      "com.anthropic.claudefordesktop",
		TeamID:        "Q6L2SF6YDW",
		AllowedHost:   "downloads.claude.ai",
		OfficialURL:   "https://claude.ai/download",
		CLIToolID:     clitools.ToolClaude,
		CLICommand:    "claude",
		CLIPackage:    "@anthropic-ai/claude-code",
	},
	ProductCodex: {
		ID:              ProductCodex,
		Name:            "GPT · Codex",
		Subtitle:        "ChatGPT Desktop (Apple Silicon) + Codex CLI + CODEX_HOME 隔离",
		PackID:          "openai",
		AppName:         "ChatGPT.app",
		BundleID:        "com.openai.codex",
		TeamID:          "2DC432GLL2",
		AllowedHost:     "persistent.oaistatic.com",
		OfficialURL:     "https://chatgpt.com/download",
		CLIToolID:       clitools.ToolCodex,
		CLICommand:      "codex",
		CLIPackage:      "@openai/codex",
		ARM64OnlyDarwin: true,
	},
	ProductAntigravity: {
		ID:            ProductAntigravity,
		Name:          "Antigravity",
		Subtitle:      "Google Antigravity 桌面端 + antigravity 安全域包（登录页保持直连）",
		PackID:        "antigravity",
		AppName:       "Antigravity.app",
		BundleID:      "com.google.antigravity",
		TeamID:        "EQHXZ8M8AV",
		AllowedHost:   "storage.googleapis.com",
		AllowedPrefix: "/antigravity-public/",
		OfficialURL:   "https://antigravity.google/releases",
	},
	ProductCursor: {
		ID:          ProductCursor,
		Name:        "Cursor",
		Subtitle:    "Cursor / Grok Build 桌面编辑器 + cursor 安全域包",
		PackID:      "cursor",
		AppName:     "Cursor.app",
		AltAppNames: []string{"Grok Build.app"},
		BundleID:    "com.todesktop.230313mzl4w4u92",
		TeamID:      "VDXQ22DGB9",
		AllowedHost: "downloads.cursor.com",
		OfficialURL: "https://www.cursor.com/downloads",
	},
}

func (e InstallerEnv) manifestURLFor(id string) string {
	switch id {
	case ProductClaude:
		return e.ClaudeManifestURL
	case ProductCodex:
		return e.ChatGPTManifestURL
	case ProductAntigravity:
		return e.AntigravityManifestURL
	case ProductCursor:
		return e.CursorManifestURL
	default:
		return ""
	}
}

func (e InstallerEnv) appSearchDirs() []string {
	var dirs []string
	if strings.TrimSpace(e.AppsDir) != "" {
		dirs = append(dirs, e.AppsDir)
	}
	if e.GOOS == "darwin" {
		realHome, _ := os.UserHomeDir()
		if realHome != "" && e.HomeDir != "" && filepath.Clean(e.HomeDir) == filepath.Clean(realHome) {
			userApps := filepath.Join(e.HomeDir, "Applications")
			if !strings.EqualFold(filepath.Clean(userApps), filepath.Clean(e.AppsDir)) {
				dirs = append(dirs, userApps)
			}
		}
	}
	return dirs
}

func readPlistField(plistPath, key string) string {
	out, err := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print :"+key, plistPath).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func findInstalledApp(e InstallerEnv, spec productSpec) (path, version, foundName string) {
	names := append([]string{spec.AppName}, spec.AltAppNames...)
	for _, dir := range e.appSearchDirs() {
		for _, name := range names {
			cand := filepath.Join(dir, name)
			plist := filepath.Join(cand, "Contents", "Info.plist")
			if _, err := os.Stat(plist); err != nil {
				continue
			}
			bid := readPlistField(plist, "CFBundleIdentifier")
			if bid != "" && !strings.EqualFold(bid, spec.BundleID) {
				continue
			}
			ver := readPlistField(plist, "CFBundleShortVersionString")
			if ver == "" {
				ver = readPlistField(plist, "CFBundleVersion")
			}
			if norm := clitools.ExtractVersion(ver); norm != "" {
				ver = norm
			}
			return cand, ver, name
		}
	}
	return "", "", ""
}

// InspectDesktop checks local installation state and platform support for one product.
func InspectDesktop(env InstallerEnv, productID string) DesktopStatus {
	e := env.resolved()
	spec, ok := productSpecs[productID]
	if !ok {
		return DesktopStatus{Supported: false, UnsupportedReason: "未知产品: " + productID}
	}
	st := DesktopStatus{
		AppName:     spec.AppName,
		Supported:   true,
		OfficialURL: spec.OfficialURL,
		TeamID:      spec.TeamID,
	}
	if e.GOOS != "darwin" {
		st.Supported = false
		st.UnsupportedReason = "桌面端一键签名直装当前仅支持 macOS；请前往官网下载对应系统安装包，其余域包与隔离配置仍可自动完成。"
	} else if spec.ARM64OnlyDarwin && e.GOARCH != "arm64" {
		st.Supported = false
		st.UnsupportedReason = "OpenAI 官方仅提供 Apple Silicon (M 系列) 版 ChatGPT Desktop，将为您继续安装 Codex CLI 与域包配置。"
	}
	if path, ver, foundName := findInstalledApp(e, spec); path != "" {
		st.Installed = true
		st.Path = path
		st.Version = ver
		st.AppName = foundName
	}
	return st
}

// InspectDesktopQuick is a lightweight alias for products overview badges.
func InspectDesktopQuick(env InstallerEnv, productID string) DesktopStatus {
	return InspectDesktop(env, productID)
}

func validateDownloadURL(manifestURL, downloadURL string, spec productSpec) error {
	du, err := url.Parse(strings.TrimSpace(downloadURL))
	if err != nil || du.Host == "" {
		return errors.New("官方清单返回了无效的下载地址")
	}
	mu, _ := url.Parse(strings.TrimSpace(manifestURL))
	isOfficialManifest := mu == nil ||
		strings.EqualFold(mu.Host, "downloads.claude.ai") ||
		strings.EqualFold(mu.Host, "formulae.brew.sh") ||
		strings.EqualFold(mu.Host, "www.cursor.com") ||
		strings.EqualFold(mu.Host, "cursor.com")

	if isOfficialManifest {
		if !strings.EqualFold(du.Scheme, "https") {
			return fmt.Errorf("安全拒绝：下载地址必须使用 HTTPS (%s)", du.String())
		}
		if !strings.EqualFold(du.Host, spec.AllowedHost) {
			return fmt.Errorf("安全拒绝：下载地址 host (%s) 不在官方白名单 (%s) 内", du.Host, spec.AllowedHost)
		}
		if spec.AllowedPrefix != "" && !strings.HasPrefix(du.Path, spec.AllowedPrefix) {
			return fmt.Errorf("安全拒绝：下载地址路径 (%s) 不在官方前缀 (%s) 内", du.Path, spec.AllowedPrefix)
		}
		return nil
	}

	// Custom mock endpoint in tests: restrict download URL strictly to the same host.
	if !strings.EqualFold(du.Scheme, "http") && !strings.EqualFold(du.Scheme, "https") {
		return fmt.Errorf("安全拒绝：测试下载地址协议非法 (%s)", du.Scheme)
	}
	if !strings.EqualFold(du.Host, mu.Host) {
		return fmt.Errorf("安全拒绝：测试下载地址 host (%s) 与清单源 (%s) 不一致", du.Host, mu.Host)
	}
	return nil
}

func httpClientFor(e InstallerEnv, useProxy bool, timeout time.Duration) *http.Client {
	if e.HTTPClient != nil {
		return e.HTTPClient
	}
	tr := &http.Transport{Proxy: nil}
	if useProxy && e.HTTPProxyURL != "" {
		if pu, err := url.Parse(e.HTTPProxyURL); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{Timeout: timeout, Transport: tr}
}

func fetchJSON(ctx context.Context, e InstallerEnv, targetURL string) ([]byte, error) {
	do := func(useProxy bool) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "PeaceClaude-OneStop/0.5")
		req.Header.Set("Accept", "application/json")
		resp, err := httpClientFor(e, useProxy, defaultManifestHTTPTimeout).Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("请求清单失败 HTTP %d", resp.StatusCode)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	}
	raw, err := do(false)
	if err == nil {
		return raw, nil
	}
	if e.HTTPProxyURL != "" && e.HTTPClient == nil {
		if rawP, errP := do(true); errP == nil {
			return rawP, nil
		}
	}
	return nil, err
}

type resolvedArtifact struct {
	Version string
	URL     string
	SHA256  string
	Source  string
}

func normalizeSHA256(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	if len(v) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(v); err != nil {
		return ""
	}
	return v
}

func parseClaudeManifest(raw []byte, manifestURL string, spec productSpec) (resolvedArtifact, error) {
	var doc struct {
		CurrentRelease string `json:"currentRelease"`
		Releases       []struct {
			Version  string `json:"version"`
			UpdateTo struct {
				Version string `json:"version"`
				URL     string `json:"url"`
			} `json:"updateTo"`
		} `json:"releases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return resolvedArtifact{}, fmt.Errorf("解析 Claude 官方清单失败: %w", err)
	}
	want := clitools.ExtractVersion(doc.CurrentRelease)
	var dlURL string
	for _, r := range doc.Releases {
		rv := clitools.ExtractVersion(r.Version)
		if rv == "" {
			rv = clitools.ExtractVersion(r.UpdateTo.Version)
		}
		if want != "" && rv == want && strings.TrimSpace(r.UpdateTo.URL) != "" {
			dlURL = strings.TrimSpace(r.UpdateTo.URL)
			break
		}
	}
	if dlURL == "" && len(doc.Releases) > 0 {
		dlURL = strings.TrimSpace(doc.Releases[0].UpdateTo.URL)
	}
	if dlURL == "" {
		return resolvedArtifact{}, errors.New("Claude 官方清单缺少下载链接")
	}
	if err := validateDownloadURL(manifestURL, dlURL, spec); err != nil {
		return resolvedArtifact{}, err
	}
	return resolvedArtifact{Version: want, URL: dlURL, Source: "downloads.claude.ai"}, nil
}

func parseBrewCaskManifest(raw []byte, manifestURL, goarch string, spec productSpec) (resolvedArtifact, error) {
	var doc struct {
		Version    string `json:"version"`
		URL        string `json:"url"`
		SHA256     string `json:"sha256"`
		Variations map[string]struct {
			URL    string `json:"url"`
			SHA256 string `json:"sha256"`
		} `json:"variations"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return resolvedArtifact{}, fmt.Errorf("解析 %s 清单失败: %w", spec.Name, err)
	}
	dlURL := strings.TrimSpace(doc.URL)
	sha := normalizeSHA256(doc.SHA256)
	if goarch == "amd64" && len(doc.Variations) > 0 {
		for _, k := range []string{"sequoia", "sonoma", "tahoe", "ventura", "monterey", "big_sur", "golden_gate"} {
			if v, ok := doc.Variations[k]; ok && strings.TrimSpace(v.URL) != "" && strings.Contains(v.URL, "x64") {
				dlURL = strings.TrimSpace(v.URL)
				if s := normalizeSHA256(v.SHA256); s != "" {
					sha = s
				}
				break
			}
		}
	}
	if dlURL == "" {
		return resolvedArtifact{}, fmt.Errorf("%s 官方清单缺少下载链接", spec.Name)
	}
	if err := validateDownloadURL(manifestURL, dlURL, spec); err != nil {
		return resolvedArtifact{}, err
	}
	ver := doc.Version
	if idx := strings.Index(ver, ","); idx > 0 {
		ver = ver[:idx]
	}
	if norm := clitools.ExtractVersion(ver); norm != "" {
		ver = norm
	}
	return resolvedArtifact{Version: ver, URL: dlURL, SHA256: sha, Source: spec.AllowedHost}, nil
}

func parseCursorManifest(raw []byte, manifestURL string, spec productSpec) (resolvedArtifact, error) {
	var doc struct {
		DownloadURL string `json:"downloadUrl"`
		Version     string `json:"version"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return resolvedArtifact{}, fmt.Errorf("解析 Cursor 官方清单失败: %w", err)
	}
	dlURL := strings.TrimSpace(doc.DownloadURL)
	if dlURL == "" {
		return resolvedArtifact{}, errors.New("Cursor 官方清单缺少 downloadUrl")
	}
	if err := validateDownloadURL(manifestURL, dlURL, spec); err != nil {
		return resolvedArtifact{}, err
	}
	return resolvedArtifact{
		Version: clitools.ExtractVersion(doc.Version),
		URL:     dlURL,
		Source:  "downloads.cursor.com",
	}, nil
}

func resolveOfficialArtifact(ctx context.Context, e InstallerEnv, spec productSpec) (resolvedArtifact, error) {
	mURL := e.manifestURLFor(spec.ID)
	raw, err := fetchJSON(ctx, e, mURL)
	if err != nil {
		return resolvedArtifact{}, err
	}
	switch spec.ID {
	case ProductClaude:
		return parseClaudeManifest(raw, mURL, spec)
	case ProductCodex, ProductAntigravity:
		return parseBrewCaskManifest(raw, mURL, e.GOARCH, spec)
	case ProductCursor:
		return parseCursorManifest(raw, mURL, spec)
	default:
		return resolvedArtifact{}, fmt.Errorf("暂不支持解析 %s 清单", spec.ID)
	}
}

func downloadWithProgress(ctx context.Context, e InstallerEnv, targetURL, destPath, wantSHA256 string, useProxy bool, emit func(pct int, msg string)) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "PeaceClaude-OneStop/0.5")
	resp, err := httpClientFor(e, useProxy, defaultDownloadTimeout).Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("下载失败 HTTP %d", resp.StatusCode)
	}
	total := resp.ContentLength
	if total > maxInstallerBytes {
		return 0, fmt.Errorf("安装包体积超出安全限制（%d bytes）", total)
	}
	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}
	h := sha256.New()
	buf := make([]byte, 256*1024)
	var written int64
	lastEmit := time.Time{}
	report := func(force bool) {
		if emit == nil {
			return
		}
		now := time.Now()
		if !force && now.Sub(lastEmit) < 400*time.Millisecond {
			return
		}
		lastEmit = now
		mbDone := float64(written) / (1024 * 1024)
		if total > 0 {
			pct := int(float64(written) * 75 / float64(total))
			if pct > 75 {
				pct = 75
			}
			mbTotal := float64(total) / (1024 * 1024)
			emit(5+pct, fmt.Sprintf("正在下载官方安装包 %d%% (%.1f / %.1f MB)…", int(float64(written)*100/float64(total)), mbDone, mbTotal))
		} else {
			emit(25, fmt.Sprintf("正在下载官方安装包 (%.1f MB)…", mbDone))
		}
	}
	report(true)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if written+int64(n) > maxInstallerBytes {
				_ = f.Close()
				return written, errors.New("下载内容超出最大体积上限")
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				_ = f.Close()
				return written, werr
			}
			_, _ = h.Write(buf[:n])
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
	if total > 0 && written != total {
		return written, fmt.Errorf("安装包下载不完整（实际 %d 字节，预期 %d 字节）", written, total)
	}
	if wantSHA256 != "" {
		if emit != nil {
			emit(82, "正在校验安装包 SHA-256 哈希…")
		}
		got := hex.EncodeToString(h.Sum(nil))
		if !strings.EqualFold(got, wantSHA256) {
			_ = os.Remove(destPath)
			return written, fmt.Errorf("SHA-256 校验失败（实际 %s…，预期 %s…）", got[:12], wantSHA256[:12])
		}
	}
	report(true)
	return written, nil
}

func findAppBundleInDir(root string, spec productSpec) (string, string, error) {
	names := append([]string{spec.AppName}, spec.AltAppNames...)
	for _, n := range names {
		cand := filepath.Join(root, n)
		if fi, err := os.Stat(cand); err == nil && fi.IsDir() {
			return cand, n, nil
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", "", err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".app") {
			for _, n := range names {
				if strings.EqualFold(e.Name(), n) {
					return filepath.Join(root, e.Name()), e.Name(), nil
				}
			}
		}
		for _, n := range names {
			nested := filepath.Join(root, e.Name(), n)
			if fi, err := os.Stat(nested); err == nil && fi.IsDir() {
				return nested, n, nil
			}
		}
	}
	return "", "", fmt.Errorf("安装包解压/挂载后未找到 %s", spec.AppName)
}

var mountPointRe = regexp.MustCompile(`(?s)<key>mount-point</key>\s*<string>([^<]+)</string>`)

func extractAppFromDMG(ctx context.Context, dmgPath, stageDir string, spec productSpec) (string, string, error) {
	attachOut, err := exec.CommandContext(ctx, "/usr/bin/hdiutil", "attach", "-nobrowse", "-readonly", "-plist", dmgPath).CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("挂载 DMG 失败: %s", clitools.SanitizeOutput(string(attachOut), 280))
	}
	m := mountPointRe.FindStringSubmatch(string(attachOut))
	if len(m) < 2 || strings.TrimSpace(m[1]) == "" {
		return "", "", errors.New("无法解析 DMG 挂载点路径")
	}
	mountPoint := strings.TrimSpace(m[1])
	defer func() {
		dctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = exec.CommandContext(dctx, "/usr/bin/hdiutil", "detach", "-force", mountPoint).Run()
	}()

	srcApp, foundName, err := findAppBundleInDir(mountPoint, spec)
	if err != nil {
		return "", "", err
	}
	dstApp := filepath.Join(stageDir, foundName)
	if out, err := exec.CommandContext(ctx, "/usr/bin/ditto", srcApp, dstApp).CombinedOutput(); err != nil {
		return "", "", fmt.Errorf("复制 %s 失败: %s", foundName, clitools.SanitizeOutput(string(out), 280))
	}
	return dstApp, foundName, nil
}

func verifyAppSignature(ctx context.Context, appPath string, spec productSpec, skipCodesign bool) (string, error) {
	plist := filepath.Join(appPath, "Contents", "Info.plist")
	if _, err := os.Stat(plist); err != nil {
		return "", fmt.Errorf("安装包缺少 Info.plist: %w", err)
	}
	bid := readPlistField(plist, "CFBundleIdentifier")
	if !strings.EqualFold(bid, spec.BundleID) {
		return "", fmt.Errorf("Bundle ID 校验失败（实际 %q，预期 %q）", bid, spec.BundleID)
	}
	ver := readPlistField(plist, "CFBundleShortVersionString")
	if ver == "" {
		ver = readPlistField(plist, "CFBundleVersion")
	}
	if norm := clitools.ExtractVersion(ver); norm != "" {
		ver = norm
	}
	if skipCodesign {
		return ver, nil
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/codesign", "--verify", "--deep", "--strict", appPath).CombinedOutput(); err != nil {
		return "", fmt.Errorf("官方代码签名校验失败: %s", clitools.SanitizeOutput(string(out), 320))
	}
	dvOut, err := exec.CommandContext(ctx, "/usr/bin/codesign", "-dv", "--verbose=2", appPath).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("读取代码签名信息失败: %s", clitools.SanitizeOutput(string(dvOut), 320))
	}
	if spec.TeamID != "" && !strings.Contains(string(dvOut), "TeamIdentifier="+spec.TeamID) {
		return "", fmt.Errorf("代码签名归属不匹配：预期 TeamID %s", spec.TeamID)
	}
	return ver, nil
}

// InstallDesktopApp downloads, verifies, extracts, and atomically installs an official AI desktop app.
func InstallDesktopApp(ctx context.Context, env InstallerEnv, productID string, emit func(pct int, msg string)) (InstallResult, error) {
	e := env.resolved()
	spec, ok := productSpecs[productID]
	if !ok {
		return InstallResult{}, fmt.Errorf("未知产品: %s", productID)
	}
	cur := InspectDesktop(e, productID)
	if cur.Installed {
		return InstallResult{
			Installed: true,
			Skipped:   true,
			Version:   cur.Version,
			Path:      cur.Path,
			Message:   fmt.Sprintf("已检测到 %s%s，已跳过下载", cur.AppName, formatVerSuffix(cur.Version)),
		}, nil
	}
	if !cur.Supported {
		return InstallResult{
			Skipped: true,
			Message: cur.UnsupportedReason,
		}, nil
	}

	report := func(pct int, msg string) {
		if emit != nil {
			emit(pct, msg)
		}
	}

	report(3, fmt.Sprintf("正在查询 %s 官方最新版下载地址…", spec.Name))
	art, err := resolveOfficialArtifact(ctx, e, spec)
	if err != nil {
		return InstallResult{}, err
	}

	if err := os.MkdirAll(e.AppsDir, 0o755); err != nil {
		return InstallResult{}, fmt.Errorf("无法创建应用目录 %s: %w", e.AppsDir, err)
	}
	stageDir, err := os.MkdirTemp(e.AppsDir, ".peaceclaude-onestop-*")
	if err != nil {
		return InstallResult{}, fmt.Errorf("无权限写入 %s（请检查目录权限）: %w", e.AppsDir, err)
	}
	defer os.RemoveAll(stageDir)

	parsedURL, _ := url.Parse(art.URL)
	lowerPath := strings.ToLower(parsedURL.Path)
	isDMG := strings.HasSuffix(lowerPath, ".dmg")
	ext := ".zip"
	if isDMG {
		ext = ".dmg"
	}
	archivePath := filepath.Join(stageDir, "installer"+ext)

	if _, err := downloadWithProgress(ctx, e, art.URL, archivePath, art.SHA256, false, report); err != nil {
		if e.HTTPProxyURL != "" && e.HTTPClient == nil {
			report(10, "直连下载失败，正在切换静态代理重试…")
			if _, errP := downloadWithProgress(ctx, e, art.URL, archivePath, art.SHA256, true, report); errP != nil {
				return InstallResult{}, errP
			}
		} else {
			return InstallResult{}, err
		}
	}

	var stagedApp, foundName string
	if isDMG {
		report(86, "正在挂载并提取 DMG 中的应用包…")
		stagedApp, foundName, err = extractAppFromDMG(ctx, archivePath, stageDir, spec)
	} else {
		report(86, "正在解压官方安装包…")
		extractDir := filepath.Join(stageDir, "extracted")
		if merr := os.MkdirAll(extractDir, 0o755); merr != nil {
			return InstallResult{}, merr
		}
		if out, uerr := exec.CommandContext(ctx, "/usr/bin/ditto", "-xk", archivePath, extractDir).CombinedOutput(); uerr != nil {
			return InstallResult{}, fmt.Errorf("解压安装包失败: %s", clitools.SanitizeOutput(string(out), 280))
		}
		stagedApp, foundName, err = findAppBundleInDir(extractDir, spec)
	}
	if err != nil {
		return InstallResult{}, err
	}

	report(92, fmt.Sprintf("正在校验 %s 官方代码签名…", foundName))
	ver, err := verifyAppSignature(ctx, stagedApp, spec, e.SkipCodesignVerify)
	if err != nil {
		return InstallResult{}, err
	}
	if ver == "" {
		ver = art.Version
	}

	dstPath := filepath.Join(e.AppsDir, foundName)
	report(96, fmt.Sprintf("正在安装到 %s…", dstPath))
	if _, err := os.Stat(dstPath); err == nil {
		return InstallResult{
			Installed: true,
			Skipped:   true,
			Version:   ver,
			Path:      dstPath,
			Message:   fmt.Sprintf("目标位置已存在 %s，已保留现有版本", dstPath),
		}, nil
	}
	if err := os.Rename(stagedApp, dstPath); err != nil {
		return InstallResult{}, fmt.Errorf("移动应用到 %s 失败: %w", dstPath, err)
	}
	_ = exec.CommandContext(ctx, "/usr/bin/xattr", "-dr", "com.apple.quarantine", dstPath).Run()
	_ = exec.CommandContext(ctx, "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister", "-f", dstPath).Run()

	return InstallResult{
		Installed: true,
		Skipped:   false,
		Version:   ver,
		Path:      dstPath,
		Source:    art.Source,
		Message:   fmt.Sprintf("已从 %s 安装 %s%s（官方签名校验通过）", art.Source, foundName, formatVerSuffix(ver)),
	}, nil
}

func formatVerSuffix(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "v") {
		return " " + v
	}
	return " v" + v
}

func locateNPM(e InstallerEnv) string {
	var dirs []string
	if e.PathEnv != "" {
		dirs = append(dirs, filepath.SplitList(e.PathEnv)...)
	}
	if e.HomeDir != "" {
		dirs = append(dirs, filepath.Join(e.HomeDir, ".local", "bin"))
		nvmDir := filepath.Join(e.HomeDir, ".nvm", "versions", "node")
		if entries, err := os.ReadDir(nvmDir); err == nil {
			names := make([]string, 0, len(entries))
			for _, ent := range entries {
				if ent.IsDir() {
					names = append(names, ent.Name())
				}
			}
			sort.Sort(sort.Reverse(sort.StringSlice(names)))
			for _, n := range names {
				dirs = append(dirs, filepath.Join(nvmDir, n, "bin"))
			}
		}
	}
	dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
	for _, d := range dirs {
		cand := filepath.Join(d, "npm")
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return cand
		}
	}
	return ""
}

func runCommand(ctx context.Context, e InstallerEnv, name string, args []string, extraEnv []string) ([]byte, error) {
	if e.RunCmdFn != nil {
		return e.RunCmdFn(ctx, name, args, extraEnv)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	return cmd.CombinedOutput()
}

// InstallProductCLI installs the companion npm CLI into ~/.local (never nvm prefix).
func InstallProductCLI(ctx context.Context, env InstallerEnv, productID string, emit func(pct int, msg string)) (InstallResult, error) {
	e := env.resolved()
	spec, ok := productSpecs[productID]
	if !ok {
		return InstallResult{}, fmt.Errorf("未知产品: %s", productID)
	}
	if spec.CLIToolID == "" || spec.CLIPackage == "" {
		return InstallResult{Skipped: true, Message: fmt.Sprintf("%s 无需独立安装 npm CLI", spec.Name)}, nil
	}

	toolEnv := clitools.EnvOptions{
		HomeDir: e.HomeDir,
		PathEnv: e.PathEnv,
	}
	cur := clitools.InspectTool(toolEnv, spec.CLIToolID)
	if cur.Installed {
		return InstallResult{
			Installed: true,
			Skipped:   true,
			Version:   cur.CurrentVersion,
			Path:      cur.ResolvedPath,
			Message:   fmt.Sprintf("已检测到 %s%s，已跳过安装", spec.CLICommand, formatVerSuffix(cur.CurrentVersion)),
		}, nil
	}

	npmPath := locateNPM(e)
	if npmPath == "" {
		return InstallResult{}, errors.New("未检测到 npm / Node.js，请先安装 Node.js（如 brew install node）后重试")
	}
	prefix := filepath.Join(e.HomeDir, ".local")
	if err := os.MkdirAll(prefix, 0o755); err != nil {
		return InstallResult{}, err
	}
	args := []string{"install", "-g", spec.CLIPackage, "--prefix", prefix, "--registry", e.NPMRegistryURL}
	if emit != nil {
		emit(25, fmt.Sprintf("正在通过 npm 安装 %s 到 ~/.local …", spec.CLIPackage))
	}
	out, err := runCommand(ctx, e, npmPath, args, nil)
	if err != nil && e.HTTPProxyURL != "" {
		if emit != nil {
			emit(55, "直连 npm 失败，正在切换静态代理重试…")
		}
		proxyEnv := []string{
			"HTTP_PROXY=" + e.HTTPProxyURL,
			"HTTPS_PROXY=" + e.HTTPProxyURL,
			"http_proxy=" + e.HTTPProxyURL,
			"https_proxy=" + e.HTTPProxyURL,
		}
		out, err = runCommand(ctx, e, npmPath, args, proxyEnv)
	}
	if err != nil {
		return InstallResult{}, fmt.Errorf("安装 %s 失败: %s", spec.CLIPackage, clitools.SanitizeOutput(string(out), 300))
	}
	binPath := filepath.Join(prefix, "bin", spec.CLICommand)
	if emit != nil {
		emit(92, fmt.Sprintf("正在校验 %s 命令…", spec.CLICommand))
	}
	after := clitools.InspectTool(clitools.EnvOptions{
		HomeDir:      e.HomeDir,
		PathEnv:      filepath.Join(prefix, "bin") + string(os.PathListSeparator) + e.PathEnv,
		ExtraBinDirs: []string{filepath.Join(prefix, "bin")},
	}, spec.CLIToolID)
	ver := after.CurrentVersion
	return InstallResult{
		Installed: true,
		Skipped:   false,
		Version:   ver,
		Path:      binPath,
		Source:    e.NPMRegistryURL,
		Message:   fmt.Sprintf("已安装 %s%s 至 %s", spec.CLICommand, formatVerSuffix(ver), binPath),
	}, nil
}

// LaunchDesktopApp opens an already-installed official desktop app resolved strictly
// from the product whitelist and trusted application directories (never arbitrary paths).
func LaunchDesktopApp(ctx context.Context, env InstallerEnv, productID string) (DesktopStatus, error) {
	id, ok := ParseProduct(productID)
	if !ok {
		return DesktopStatus{}, fmt.Errorf("不支持的 AI 产品: %s（支持 claude / codex / antigravity / cursor）", productID)
	}
	if id == ProductClaude {
		return DesktopStatus{}, errors.New("Claude Desktop 请通过隔离启动接口 /api/launch/desktop 启动，以启用账号隔离与防串号护航")
	}
	e := env.resolved()
	st := InspectDesktop(e, id)
	if !st.Installed || strings.TrimSpace(st.Path) == "" {
		appName := st.AppName
		if appName == "" {
			appName = id
		}
		return st, fmt.Errorf("尚未检测到已安装的 %s，请先执行一站式安装", appName)
	}
	if e.GOOS != "darwin" {
		return st, errors.New("当前系统暂不支持通过 open -a 自动拉起桌面端应用")
	}
	out, err := runCommand(ctx, e, "open", []string{"-a", st.Path}, nil)
	if err != nil {
		msg := strings.TrimSpace(clitools.SanitizeOutput(string(out), 240))
		if msg != "" {
			return st, fmt.Errorf("启动 %s 失败: %s", st.AppName, msg)
		}
		return st, fmt.Errorf("启动 %s 失败: %w", st.AppName, err)
	}
	return st, nil
}
