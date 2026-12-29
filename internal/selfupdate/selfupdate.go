package selfupdate

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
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
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultRepo           = "ai-tricky-monkey/PeaceClaude"
	DefaultReleasesAPIURL = "https://api.github.com/repos/ai-tricky-monkey/PeaceClaude/releases/latest"
	DefaultCheckInterval  = 6 * time.Hour
	DefaultSnoozeDuration = 24 * time.Hour

	maxAPIResponseBytes    = 2 * 1024 * 1024
	maxChecksumBytes       = 256 * 1024
	maxDownloadBytes       = 256 * 1024 * 1024
	maxExtractedBinarySize = 128 * 1024 * 1024
	maxReleaseNotesRunes   = 8000
)

var allowedAssetHosts = map[string]bool{
	"github.com":                           true,
	"objects.githubusercontent.com":        true,
	"release-assets.githubusercontent.com": true,
	"github-releases.githubusercontent.com": true,
}

var allowedAPIHosts = map[string]bool{
	"api.github.com": true,
}

// EnvOptions makes platform, paths, proxy, and GitHub endpoints injectable for tests.
type EnvOptions struct {
	BaseDir               string
	CurrentVersion        string
	CurrentCommit         string
	GOOS                  string
	GOARCH                string
	TargetBinary          string
	HTTPProxyURL          string
	ReleasesAPIURL        string
	Repo                  string
	CustomHome            bool
	ForceReinstall        bool
	AllowInsecureTestURLs bool
	SkipAppRefresh        bool
	HTTPClient            *http.Client
	RefreshAppFn          func(ctx context.Context, newBin string) error
	Now                   func() time.Time
}

func (o EnvOptions) resolved() EnvOptions {
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	if o.GOARCH == "" {
		o.GOARCH = runtime.GOARCH
	}
	if o.Repo == "" {
		o.Repo = DefaultRepo
	}
	if o.ReleasesAPIURL == "" {
		o.ReleasesAPIURL = DefaultReleasesAPIURL
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.BaseDir == "" {
		home, _ := os.UserHomeDir()
		if home != "" {
			o.BaseDir = filepath.Join(home, ".peaceclaude")
		}
	}
	return o
}

// Progress reports live progress of an in-flight self-update.
type Progress struct {
	Running         bool      `json:"running"`
	Stage           string    `json:"stage,omitempty"` // idle | checking | downloading | verifying | installing | refreshing_app | restarting | downloaded | completed | failed
	Message         string    `json:"message,omitempty"`
	DownloadedBytes int64     `json:"downloaded_bytes,omitempty"`
	TotalBytes      int64     `json:"total_bytes,omitempty"`
	Percent         int       `json:"percent,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

// ApplyResult records the outcome of the latest Apply attempt.
type ApplyResult struct {
	OK             bool      `json:"ok"`
	Upgraded       bool      `json:"upgraded"`
	Action         string    `json:"action,omitempty"` // up_to_date | restart_required | manual_download | manual_install | failed
	FromVersion    string    `json:"from_version,omitempty"`
	ToVersion      string    `json:"to_version,omitempty"`
	TargetBinary   string    `json:"target_binary,omitempty"`
	DownloadedPath string    `json:"downloaded_path,omitempty"`
	AppRefreshed   bool      `json:"app_refreshed,omitempty"`
	Restarted      bool      `json:"restarted,omitempty"`
	Message        string    `json:"message,omitempty"`
	Error          string    `json:"error,omitempty"`
	FinishedAt     time.Time `json:"finished_at,omitempty"`
}

// persistedState is stored on disk at <baseDir>/state/selfupdate.json.
type persistedState struct {
	LatestVersion   string       `json:"latest_version,omitempty"`
	ReleaseName     string       `json:"release_name,omitempty"`
	ReleaseURL      string       `json:"release_url,omitempty"`
	ReleaseNotes    string       `json:"release_notes,omitempty"`
	PublishedAt     string       `json:"published_at,omitempty"`
	AssetName       string       `json:"asset_name,omitempty"`
	AssetSize       int64        `json:"asset_size,omitempty"`
	AssetURL        string       `json:"asset_url,omitempty"`
	ChecksumURL     string       `json:"checksum_url,omitempty"`
	CheckedAt       time.Time    `json:"checked_at,omitempty"`
	Source          string       `json:"source,omitempty"`
	LastError       string       `json:"last_error,omitempty"`
	IgnoredVersion  string       `json:"ignored_version,omitempty"`
	SnoozedUntil    time.Time    `json:"snoozed_until,omitempty"`
	LastResult      *ApplyResult `json:"last_result,omitempty"`
}

// Status is the full response payload for /api/self-update.
type Status struct {
	CurrentVersion  string       `json:"current_version"`
	CurrentCommit   string       `json:"current_commit,omitempty"`
	LatestVersion   string       `json:"latest_version,omitempty"`
	UpdateAvailable bool         `json:"update_available"`
	ShouldNotify    bool         `json:"should_notify"`
	IgnoredVersion  string       `json:"ignored_version,omitempty"`
	SnoozedUntil    time.Time    `json:"snoozed_until,omitempty"`
	Snoozed         bool         `json:"snoozed"`
	ReleaseName     string       `json:"release_name,omitempty"`
	ReleaseURL      string       `json:"release_url,omitempty"`
	ReleaseNotes    string       `json:"release_notes,omitempty"`
	PublishedAt     string       `json:"published_at,omitempty"`
	AssetName       string       `json:"asset_name,omitempty"`
	AssetSize       int64        `json:"asset_size,omitempty"`
	AssetURL        string       `json:"asset_url,omitempty"`
	ChecksumURL     string       `json:"checksum_url,omitempty"`
	InstallMode     string       `json:"install_mode"` // auto | manual_download | manual_install | unsupported
	TargetBinary    string       `json:"target_binary,omitempty"`
	CanAutoInstall  bool         `json:"can_auto_install"`
	ManualHint      string       `json:"manual_hint,omitempty"`
	CheckedAt       time.Time    `json:"checked_at,omitempty"`
	Source          string       `json:"source,omitempty"`
	LastError       string       `json:"last_error,omitempty"`
	Progress        Progress     `json:"progress"`
	LastResult      *ApplyResult `json:"last_result,omitempty"`
}

// Summary is the lightweight payload included in /api/status.
type Summary struct {
	CurrentVersion  string    `json:"current_version"`
	LatestVersion   string    `json:"latest_version,omitempty"`
	UpdateAvailable bool      `json:"update_available"`
	ShouldNotify    bool      `json:"should_notify"`
	IgnoredVersion  string    `json:"ignored_version,omitempty"`
	Snoozed         bool      `json:"snoozed"`
	InstallMode     string    `json:"install_mode"`
	CanAutoInstall  bool      `json:"can_auto_install"`
	Running         bool      `json:"running"`
	Stage           string    `json:"stage,omitempty"`
	Percent         int       `json:"percent,omitempty"`
	CheckedAt       time.Time `json:"checked_at,omitempty"`
}

type githubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	HTMLURL     string        `json:"html_url"`
	Body        string        `json:"body"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Manager coordinates checking, persisting, dismissing, downloading, verifying,
// and atomically applying PeaceClaude self-updates.
type Manager struct {
	mu       sync.RWMutex
	applyMu  sync.Mutex
	loaded   bool
	state    persistedState
	progress Progress
}

func NewManager() *Manager {
	return &Manager{}
}

func statePath(baseDir string) string {
	return filepath.Join(baseDir, "state", "selfupdate.json")
}

func UpdatesDir(baseDir string) string {
	return filepath.Join(baseDir, "updates")
}

func (m *Manager) loadLocked(baseDir string) {
	if m.loaded || strings.TrimSpace(baseDir) == "" {
		return
	}
	m.loaded = true
	raw, err := os.ReadFile(statePath(baseDir))
	if err != nil {
		return
	}
	var st persistedState
	if err := json.Unmarshal(raw, &st); err != nil {
		return
	}
	m.state = st
}

func (m *Manager) saveLocked(baseDir string) error {
	if strings.TrimSpace(baseDir) == "" {
		return nil
	}
	p := statePath(baseDir)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(m.state, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmpFile, err := os.CreateTemp(filepath.Dir(p), "selfupdate.json.*.tmp")
	if err != nil {
		return err
	}
	tmp := tmpFile.Name()
	if _, err := tmpFile.Write(raw); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// NormalizeVersion strips leading 'v'/'V' and surrounding whitespace.
func NormalizeVersion(v string) string {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	return strings.TrimSpace(s)
}

type parsedSemver struct {
	nums   [3]int
	pre    string
	isDev  bool
	valid  bool
}

func parseSemver(raw string) parsedSemver {
	s := NormalizeVersion(raw)
	if s == "" || strings.EqualFold(s, "dev") || strings.EqualFold(s, "local") {
		return parsedSemver{isDev: true}
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return parsedSemver{}
	}
	var out parsedSemver
	out.pre = pre
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return parsedSemver{}
		}
		out.nums[i] = n
	}
	out.valid = true
	return out
}

// CompareVersions compares two semantic versions.
// Returns -1 if a < b, 0 if equal, 1 if a > b.
func CompareVersions(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	if !pa.valid || !pb.valid {
		na, nb := NormalizeVersion(a), NormalizeVersion(b)
		if na == nb {
			return 0
		}
		if na < nb {
			return -1
		}
		return 1
	}
	for i := 0; i < 3; i++ {
		if pa.nums[i] < pb.nums[i] {
			return -1
		}
		if pa.nums[i] > pb.nums[i] {
			return 1
		}
	}
	if pa.pre == pb.pre {
		return 0
	}
	if pa.pre == "" {
		return 1
	}
	if pb.pre == "" {
		return -1
	}
	return comparePrerelease(pa.pre, pb.pre)
}

func comparePrerelease(a, b string) int {
	ap := strings.Split(a, ".")
	bp := strings.Split(b, ".")
	n := len(ap)
	if len(bp) < n {
		n = len(bp)
	}
	for i := 0; i < n; i++ {
		if ap[i] == bp[i] {
			continue
		}
		ai, aerr := strconv.Atoi(ap[i])
		bi, berr := strconv.Atoi(bp[i])
		switch {
		case aerr == nil && berr == nil:
			if ai < bi {
				return -1
			}
			return 1
		case aerr == nil:
			return -1
		case berr == nil:
			return 1
		default:
			if ap[i] < bp[i] {
				return -1
			}
			return 1
		}
	}
	if len(ap) < len(bp) {
		return -1
	}
	if len(ap) > len(bp) {
		return 1
	}
	return 0
}

// IsNewerVersion returns true only when current and latest are valid semvers and latest > current.
func IsNewerVersion(current, latest string) bool {
	pc := parseSemver(current)
	pl := parseSemver(latest)
	if !pc.valid || !pl.valid {
		return false
	}
	return CompareVersions(current, latest) < 0
}

// ExpectedAssetName returns the canonical Release archive name and default install mode.
func ExpectedAssetName(ver, goos, goarch string) (assetName, installMode string, err error) {
	v := NormalizeVersion(ver)
	if v == "" {
		return "", "unsupported", errors.New("目标版本号为空")
	}
	switch goos {
	case "darwin":
		return fmt.Sprintf("peaceclaude-v%s-macos-universal.tar.gz", v), "auto", nil
	case "linux":
		switch goarch {
		case "amd64", "arm64":
			return fmt.Sprintf("PeaceClaude-v%s-linux-%s.tar.gz", v, goarch), "auto", nil
		default:
			return "", "unsupported", fmt.Errorf("暂不支持自动映射 Linux 架构: %s", goarch)
		}
	case "windows":
		switch goarch {
		case "amd64", "arm64":
			return fmt.Sprintf("PeaceClaude-v%s-windows-%s.zip", v, goarch), "manual_download", nil
		default:
			return "", "unsupported", fmt.Errorf("暂不支持自动映射 Windows 架构: %s", goarch)
		}
	default:
		return "", "unsupported", fmt.Errorf("暂不支持当前系统: %s/%s", goos, goarch)
	}
}

func resolveTargetBinary(o EnvOptions) string {
	if strings.TrimSpace(o.TargetBinary) != "" {
		p := strings.TrimSpace(o.TargetBinary)
		if real, err := filepath.EvalSymlinks(p); err == nil {
			return real
		}
		return p
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		return real
	}
	return exe
}

func isDirWritable(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	f, err := os.CreateTemp(dir, ".peaceclaude-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func resolveInstallMode(o EnvOptions, ver string) (assetName, installMode, targetBin, manualHint string) {
	targetBin = resolveTargetBinary(o)
	name, mode, err := ExpectedAssetName(ver, o.GOOS, o.GOARCH)
	if err != nil {
		return "", "unsupported", targetBin, err.Error()
	}
	assetName = name
	installMode = mode

	if mode == "manual_download" {
		if o.GOOS == "windows" {
			manualHint = "点击下载并完成 SHA-256 校验后，打开下载目录解压 zip，退出正在运行的 PeaceClaude 后替换 peaceclaude.exe 即可。"
		}
		return assetName, installMode, targetBin, manualHint
	}

	if targetBin == "" || !isDirWritable(filepath.Dir(targetBin)) {
		installMode = "manual_install"
		if o.GOOS == "linux" {
			manualHint = fmt.Sprintf("当前程序位于只读目录 (%s)，下载并校验归档后请执行 sudo install -m 755 <解压后的 peaceclaude> %s，或下载最新 .deb 使用 sudo dpkg -i 升级。", targetBin, targetBin)
		} else {
			manualHint = fmt.Sprintf("当前程序目录不可写 (%s)，下载并校验归档后请手动替换并重启。", targetBin)
		}
	}
	return assetName, installMode, targetBin, manualHint
}

func (m *Manager) buildStatusLocked(o EnvOptions) Status {
	now := o.Now()
	curVer := NormalizeVersion(o.CurrentVersion)
	if curVer == "" {
		curVer = strings.TrimSpace(o.CurrentVersion)
	}
	st := Status{
		CurrentVersion: curVer,
		CurrentCommit:  strings.TrimSpace(o.CurrentCommit),
		LatestVersion:  NormalizeVersion(m.state.LatestVersion),
		IgnoredVersion: NormalizeVersion(m.state.IgnoredVersion),
		SnoozedUntil:   m.state.SnoozedUntil,
		ReleaseName:    m.state.ReleaseName,
		ReleaseURL:     m.state.ReleaseURL,
		ReleaseNotes:   m.state.ReleaseNotes,
		PublishedAt:    m.state.PublishedAt,
		AssetName:      m.state.AssetName,
		AssetSize:      m.state.AssetSize,
		AssetURL:       m.state.AssetURL,
		ChecksumURL:    m.state.ChecksumURL,
		CheckedAt:      m.state.CheckedAt,
		Source:         m.state.Source,
		LastError:      m.state.LastError,
		Progress:       m.progress,
	}
	if m.state.LastResult != nil {
		cp := *m.state.LastResult
		st.LastResult = &cp
	}

	if st.LatestVersion != "" && IsNewerVersion(curVer, st.LatestVersion) {
		st.UpdateAvailable = true
	}
	if !st.SnoozedUntil.IsZero() && now.Before(st.SnoozedUntil) {
		st.Snoozed = true
	}
	ignored := st.IgnoredVersion != "" && st.LatestVersion != "" && CompareVersions(st.IgnoredVersion, st.LatestVersion) == 0
	st.ShouldNotify = st.UpdateAvailable && !ignored && !st.Snoozed

	verForMode := st.LatestVersion
	if verForMode == "" {
		verForMode = curVer
	}
	if verForMode == "" || !parseSemver(verForMode).valid {
		verForMode = "0.0.0"
	}
	assetName, mode, targetBin, hint := resolveInstallMode(o, verForMode)
	if st.AssetName == "" {
		st.AssetName = assetName
	}
	st.InstallMode = mode
	st.TargetBinary = targetBin
	st.CanAutoInstall = mode == "auto"
	st.ManualHint = hint
	return st
}

// Status returns the current cached status without making network calls.
func (m *Manager) Status(env EnvOptions) Status {
	o := env.resolved()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadLocked(o.BaseDir)
	return m.buildStatusLocked(o)
}

// Summary returns a lightweight snapshot suitable for /api/status polling.
func (m *Manager) Summary(env EnvOptions) Summary {
	st := m.Status(env)
	return Summary{
		CurrentVersion:  st.CurrentVersion,
		LatestVersion:   st.LatestVersion,
		UpdateAvailable: st.UpdateAvailable,
		ShouldNotify:    st.ShouldNotify,
		IgnoredVersion:  st.IgnoredVersion,
		Snoozed:         st.Snoozed,
		InstallMode:     st.InstallMode,
		CanAutoInstall:  st.CanAutoInstall,
		Running:         st.Progress.Running,
		Stage:           st.Progress.Stage,
		Percent:         st.Progress.Percent,
		CheckedAt:       st.CheckedAt,
	}
}

// Dismiss handles user snooze/ignore/clear actions and persists them.
func (m *Manager) Dismiss(env EnvOptions, action, version string) (Status, error) {
	o := env.resolved()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadLocked(o.BaseDir)
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "snooze":
		m.state.SnoozedUntil = o.Now().UTC().Add(DefaultSnoozeDuration)
	case "ignore":
		target := NormalizeVersion(version)
		if target == "" {
			target = NormalizeVersion(m.state.LatestVersion)
		}
		if target == "" {
			return m.buildStatusLocked(o), errors.New("当前没有可忽略的新版本号")
		}
		m.state.IgnoredVersion = target
	case "clear":
		m.state.IgnoredVersion = ""
		m.state.SnoozedUntil = time.Time{}
	default:
		return m.buildStatusLocked(o), fmt.Errorf("未知操作 %q（支持 snooze | ignore | clear）", action)
	}
	if err := m.saveLocked(o.BaseDir); err != nil {
		return m.buildStatusLocked(o), err
	}
	return m.buildStatusLocked(o), nil
}

// SetProgress updates the live progress snapshot (used by daemon restart transition).
func (m *Manager) SetProgress(stage, message string, running bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.progress.Running = running
	m.progress.Stage = stage
	m.progress.Message = message
	if running && stage == "restarting" {
		m.progress.Percent = 100
	}
	m.progress.UpdatedAt = time.Now().UTC()
}

// MarkRestarted updates last_result after handoff to TriggerSelfRestart.
func (m *Manager) MarkRestarted(env EnvOptions) {
	o := env.resolved()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadLocked(o.BaseDir)
	if m.state.LastResult != nil {
		m.state.LastResult.Restarted = true
		m.state.LastResult.Message = fmt.Sprintf("已替换并校验 v%s，正在平滑重启安全网关…", m.state.LastResult.ToVersion)
		_ = m.saveLocked(o.BaseDir)
	}
}

func (m *Manager) setProgressDetail(stage, message string, running bool, downloaded, total int64) {
	pct := 0
	if total > 0 {
		pct = int((downloaded * 100) / total)
		if pct > 100 {
			pct = 100
		}
		if pct < 0 {
			pct = 0
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.progress = Progress{
		Running:         running,
		Stage:           stage,
		Message:         message,
		DownloadedBytes: downloaded,
		TotalBytes:      total,
		Percent:         pct,
		UpdatedAt:       time.Now().UTC(),
	}
}

func validateReleaseAPIURL(raw string, o EnvOptions) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("无效的更新检查地址: %w", err)
	}
	if o.AllowInsecureTestURLs {
		if (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
			return u, nil
		}
		return nil, fmt.Errorf("测试更新地址非法: %s", raw)
	}
	if u.Scheme != "https" || !allowedAPIHosts[strings.ToLower(u.Hostname())] {
		return nil, fmt.Errorf("拒绝访问非官方更新 API 域名: %s", u.Host)
	}
	return u, nil
}

func validateAssetURL(raw string, o EnvOptions) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("无效的下载地址: %w", err)
	}
	if o.AllowInsecureTestURLs {
		if (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
			return u, nil
		}
		return nil, fmt.Errorf("测试下载地址非法: %s", raw)
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "https" || !allowedAssetHosts[host] {
		return nil, fmt.Errorf("拒绝从非官方域名下载安装包: %s", u.Host)
	}
	if host == "github.com" {
		wantPrefix := "/" + strings.ToLower(o.Repo) + "/releases/download/"
		if !strings.HasPrefix(strings.ToLower(u.Path), wantPrefix) {
			return nil, fmt.Errorf("拒绝非本仓库 Release 资产路径: %s", u.Path)
		}
	}
	return u, nil
}

func makeHTTPClient(o EnvOptions, useProxy bool, timeout time.Duration, isAsset bool) *http.Client {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	if useProxy && strings.TrimSpace(o.HTTPProxyURL) != "" {
		if pu, err := url.Parse(strings.TrimSpace(o.HTTPProxyURL)); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 6 {
				return errors.New("下载重定向次数过多")
			}
			if isAsset {
				_, err := validateAssetURL(req.URL.String(), o)
				return err
			}
			_, err := validateReleaseAPIURL(req.URL.String(), o)
			return err
		},
	}
}

func (m *Manager) doGetWithFallback(ctx context.Context, rawURL string, o EnvOptions, isAsset bool, timeout time.Duration, accept string) (*http.Response, string, error) {
	attempts := []struct {
		useProxy bool
		source   string
	}{
		{useProxy: false, source: "github-direct"},
	}
	if o.HTTPClient == nil && strings.TrimSpace(o.HTTPProxyURL) != "" {
		attempts = append(attempts, struct {
			useProxy bool
			source   string
		}{useProxy: true, source: "github-proxy"})
	}

	var lastErr error
	for _, a := range attempts {
		client := makeHTTPClient(o, a.useProxy, timeout, isAsset)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("User-Agent", "PeaceClaude/"+NormalizeVersion(o.CurrentVersion))
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusOK {
			return resp, a.source, nil
		}
		bodySnippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()
		lastErr = fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(bodySnippet)))
		// Do not retry 404/403 rate-limit errors needlessly if no proxy helps; retry on 5xx or network failure.
		if resp.StatusCode == http.StatusNotFound {
			break
		}
	}
	return nil, "", lastErr
}

func truncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "\n…（更多说明请前往 GitHub Release 查看）"
}

// Check queries GitHub Releases latest metadata (direct first, proxy fallback),
// persists the result, and returns the updated Status.
func (m *Manager) Check(ctx context.Context, env EnvOptions) (Status, error) {
	o := env.resolved()
	if _, err := validateReleaseAPIURL(o.ReleasesAPIURL, o); err != nil {
		return m.recordCheckError(o, err), err
	}

	resp, source, err := m.doGetWithFallback(ctx, o.ReleasesAPIURL, o, false, 15*time.Second, "application/vnd.github+json")
	if err != nil {
		friendly := fmt.Errorf("检查更新失败（网络或 GitHub API 暂不可用）: %w", err)
		return m.recordCheckError(o, friendly), friendly
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes))
	if err != nil {
		friendly := fmt.Errorf("读取更新响应失败: %w", err)
		return m.recordCheckError(o, friendly), friendly
	}

	var rel githubRelease
	if err := json.Unmarshal(raw, &rel); err != nil {
		friendly := fmt.Errorf("解析 GitHub Release 响应失败: %w", err)
		return m.recordCheckError(o, friendly), friendly
	}
	latestVer := NormalizeVersion(rel.TagName)
	if latestVer == "" || !parseSemver(latestVer).valid {
		friendly := fmt.Errorf("远端 Release 标签版本格式无效: %q", rel.TagName)
		return m.recordCheckError(o, friendly), friendly
	}

	wantAsset, _, assetErr := ExpectedAssetName(latestVer, o.GOOS, o.GOARCH)
	var assetURL, checksumURL string
	var assetSize int64
	for _, a := range rel.Assets {
		if a.Name == "SHA256SUMS.txt" {
			checksumURL = a.BrowserDownloadURL
		}
		if assetErr == nil && a.Name == wantAsset {
			assetURL = a.BrowserDownloadURL
			assetSize = a.Size
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadLocked(o.BaseDir)
	m.state.LatestVersion = latestVer
	m.state.ReleaseName = strings.TrimSpace(rel.Name)
	m.state.ReleaseURL = strings.TrimSpace(rel.HTMLURL)
	m.state.ReleaseNotes = truncateRunes(rel.Body, maxReleaseNotesRunes)
	m.state.PublishedAt = strings.TrimSpace(rel.PublishedAt)
	m.state.AssetName = wantAsset
	m.state.AssetSize = assetSize
	m.state.AssetURL = strings.TrimSpace(assetURL)
	m.state.ChecksumURL = strings.TrimSpace(checksumURL)
	m.state.CheckedAt = o.Now().UTC()
	m.state.Source = source
	m.state.LastError = ""
	if saveErr := m.saveLocked(o.BaseDir); saveErr != nil {
		m.state.LastError = saveErr.Error()
	}
	return m.buildStatusLocked(o), nil
}

func (m *Manager) recordCheckError(o EnvOptions, err error) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loadLocked(o.BaseDir)
	m.state.CheckedAt = o.Now().UTC()
	m.state.LastError = err.Error()
	_ = m.saveLocked(o.BaseDir)
	return m.buildStatusLocked(o)
}

func parseSHA256Sums(content, targetName string) (string, error) {
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		name = filepath.Base(name)
		if name == targetName {
			if len(sum) != 64 {
				return "", fmt.Errorf("SHA256SUMS.txt 中 %s 的摘要长度异常", targetName)
			}
			if _, err := hex.DecodeString(sum); err != nil {
				return "", fmt.Errorf("SHA256SUMS.txt 中 %s 的摘要格式非法", targetName)
			}
			return sum, nil
		}
	}
	return "", fmt.Errorf("SHA256SUMS.txt 中未找到 %s 的校验值", targetName)
}

type progressWriter struct {
	w        io.Writer
	total    int64
	written  int64
	lastEmit time.Time
	onTick   func(downloaded, total int64)
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	n, err := pw.w.Write(p)
	pw.written += int64(n)
	if pw.onTick != nil && (time.Since(pw.lastEmit) >= 120*time.Millisecond || (pw.total > 0 && pw.written >= pw.total)) {
		pw.lastEmit = time.Now()
		pw.onTick(pw.written, pw.total)
	}
	return n, err
}

func (m *Manager) finishApply(o EnvOptions, res ApplyResult, stage string) ApplyResult {
	res.FinishedAt = o.Now().UTC()
	m.mu.Lock()
	m.loadLocked(o.BaseDir)
	cp := res
	m.state.LastResult = &cp
	if res.OK {
		m.state.LastError = ""
		m.state.SnoozedUntil = time.Time{}
	} else {
		m.state.LastError = res.Error
	}
	_ = m.saveLocked(o.BaseDir)
	m.progress = Progress{
		Running:   false,
		Stage:     stage,
		Message:   res.Message,
		Percent:   map[bool]int{true: 100, false: 0}[res.OK],
		UpdatedAt: res.FinishedAt,
	}
	m.mu.Unlock()
	return res
}

// Apply checks the latest release, validates URLs and SHA256SUMS.txt, downloads the archive,
// and either saves it for manual installation (Windows / read-only dir) or atomically replaces
// the executable with self-check and automatic rollback on failure.
func (m *Manager) Apply(ctx context.Context, env EnvOptions) (ApplyResult, error) {
	if !m.applyMu.TryLock() {
		return ApplyResult{OK: false, Action: "failed", Error: "已有升级任务正在进行中"}, errors.New("已有升级任务正在进行中")
	}
	defer m.applyMu.Unlock()

	o := env.resolved()
	fromVer := NormalizeVersion(o.CurrentVersion)
	m.setProgressDetail("checking", "正在向 GitHub Releases 检查最新版本…", true, 0, 0)

	st, err := m.Check(ctx, o)
	if err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if !st.UpdateAvailable && !o.ForceReinstall {
		msg := fmt.Sprintf("当前已是最新版本 v%s，无需更新", st.CurrentVersion)
		res := ApplyResult{OK: true, Upgraded: false, Action: "up_to_date", FromVersion: fromVer, ToVersion: st.LatestVersion, Message: msg}
		return m.finishApply(o, res, "completed"), nil
	}
	isReinstall := o.ForceReinstall && !st.UpdateAvailable
	if st.InstallMode == "unsupported" {
		err := errors.New(st.ManualHint)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if st.AssetURL == "" {
		err := fmt.Errorf("未在 v%s Release 中找到适配当前系统的安装包 %s", st.LatestVersion, st.AssetName)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if st.ChecksumURL == "" {
		err := fmt.Errorf("v%s Release 缺少 SHA256SUMS.txt 校验文件，已拒绝不安全升级", st.LatestVersion)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if _, err := validateAssetURL(st.AssetURL, o); err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if _, err := validateAssetURL(st.ChecksumURL, o); err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}

	m.setProgressDetail("verifying", "正在获取官方 SHA256SUMS.txt 校验清单…", true, 0, 0)
	sumResp, _, err := m.doGetWithFallback(ctx, st.ChecksumURL, o, true, 20*time.Second, "")
	if err != nil {
		err = fmt.Errorf("下载校验文件 SHA256SUMS.txt 失败: %w", err)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	sumBytes, err := io.ReadAll(io.LimitReader(sumResp.Body, maxChecksumBytes))
	_ = sumResp.Body.Close()
	if err != nil {
		err = fmt.Errorf("读取校验文件失败: %w", err)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	wantSHA, err := parseSHA256Sums(string(sumBytes), st.AssetName)
	if err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}

	updatesDir := UpdatesDir(o.BaseDir)
	if err := os.MkdirAll(updatesDir, 0o700); err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	workDir, err := os.MkdirTemp(updatesDir, ".work-*")
	if err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	defer os.RemoveAll(workDir)

	archivePath := filepath.Join(workDir, st.AssetName)
	m.setProgressDetail("downloading", fmt.Sprintf("正在下载 %s…", st.AssetName), true, 0, st.AssetSize)
	dlResp, _, err := m.doGetWithFallback(ctx, st.AssetURL, o, true, 5*time.Minute, "")
	if err != nil {
		err = fmt.Errorf("下载更新包失败: %w", err)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	total := st.AssetSize
	if dlResp.ContentLength > 0 {
		total = dlResp.ContentLength
	}
	outFile, err := os.OpenFile(archivePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		_ = dlResp.Body.Close()
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	h := sha256.New()
	pw := &progressWriter{
		w:     io.MultiWriter(outFile, h),
		total: total,
		onTick: func(downloaded, tot int64) {
			m.setProgressDetail("downloading", fmt.Sprintf("正在下载 %s…", st.AssetName), true, downloaded, tot)
		},
	}
	written, copyErr := io.Copy(pw, io.LimitReader(dlResp.Body, maxDownloadBytes+1))
	_ = dlResp.Body.Close()
	_ = outFile.Close()
	if copyErr != nil {
		err = fmt.Errorf("写入更新包失败: %w", copyErr)
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if written > maxDownloadBytes {
		err = errors.New("下载文件超过 256MB 安全上限，已中止")
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}

	m.setProgressDetail("verifying", "正在校验安装包 SHA-256 哈希…", true, written, written)
	gotSHA := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(gotSHA, wantSHA) {
		err = fmt.Errorf("SHA-256 校验失败（期望 %s，实得 %s），已丢弃下载文件", wantSHA[:12], gotSHA[:12])
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}

	if st.InstallMode == "manual_download" || st.InstallMode == "manual_install" {
		dstPath := filepath.Join(updatesDir, st.AssetName)
		if err := moveOrCopyFile(archivePath, dstPath, 0o600); err != nil {
			res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
			return m.finishApply(o, res, "failed"), err
		}
		msg := fmt.Sprintf("已下载并通过 SHA-256 校验：%s。%s", dstPath, st.ManualHint)
		res := ApplyResult{
			OK:             true,
			Upgraded:       false,
			Action:         st.InstallMode,
			FromVersion:    fromVer,
			ToVersion:      st.LatestVersion,
			TargetBinary:   st.TargetBinary,
			DownloadedPath: dstPath,
			Message:        msg,
		}
		return m.finishApply(o, res, "downloaded"), nil
	}

	// Automatic installation path (macOS / writable Linux binary).
	m.setProgressDetail("installing", "正在解压并自检新版本二进制…", true, written, written)
	stagedBin := filepath.Join(workDir, "peaceclaude")
	if err := extractBinaryFromTarGz(archivePath, stagedBin); err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}
	if o.GOOS == "darwin" {
		if xattr, lerr := exec.LookPath("xattr"); lerr == nil {
			_ = exec.CommandContext(ctx, xattr, "-d", "com.apple.quarantine", stagedBin).Run()
		}
	}
	if err := smokeTestBinary(ctx, stagedBin, st.LatestVersion); err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}

	targetBin := st.TargetBinary
	bakPath, err := replaceBinaryAtomically(stagedBin, targetBin)
	if err != nil {
		res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
		return m.finishApply(o, res, "failed"), err
	}

	// Maintain CLI alias symlinks alongside targetBin.
	ensureAliasSymlinks(filepath.Dir(targetBin))

	// On macOS, sync companion ~/.local/bin/peaceclaude if it exists, writable, and differs from targetBin.
	var companionBak, companionBin string
	if o.GOOS == "darwin" && !o.CustomHome {
		if home, herr := os.UserHomeDir(); herr == nil && home != "" {
			cand := filepath.Join(home, ".local", "bin", "peaceclaude")
			if candReal, rerr := filepath.EvalSymlinks(cand); rerr == nil && candReal != targetBin && isDirWritable(filepath.Dir(candReal)) {
				if cbak, cerr := replaceBinaryAtomically(stagedBin, candReal); cerr == nil {
					companionBin = candReal
					companionBak = cbak
					ensureAliasSymlinks(filepath.Dir(candReal))
				}
			}
		}
	}

	// Refresh PeaceClaude.app using the freshly installed binary so Info.plist version updates.
	appRefreshed := false
	if o.GOOS == "darwin" && !o.SkipAppRefresh {
		if o.RefreshAppFn != nil {
			m.setProgressDetail("refreshing_app", "正在刷新 PeaceClaude.app 启动器版本…", true, written, written)
			if err := o.RefreshAppFn(ctx, targetBin); err != nil {
				_ = restoreBackup(bakPath, targetBin)
				if companionBak != "" && companionBin != "" {
					_ = restoreBackup(companionBak, companionBin)
				}
				err = fmt.Errorf("刷新 PeaceClaude.app 失败，已自动回滚到 v%s: %w", fromVer, err)
				res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
				return m.finishApply(o, res, "failed"), err
			}
			appRefreshed = true
		} else if !o.CustomHome {
			m.setProgressDetail("refreshing_app", "正在刷新 PeaceClaude.app 启动器版本…", true, written, written)
			refreshed, err := refreshInstalledAppBundles(ctx, targetBin)
			if err != nil {
				_ = restoreBackup(bakPath, targetBin)
				if companionBak != "" && companionBin != "" {
					_ = restoreBackup(companionBak, companionBin)
				}
				err = fmt.Errorf("刷新 PeaceClaude.app 失败，已自动回滚到 v%s: %w", fromVer, err)
				res := ApplyResult{OK: false, Action: "failed", FromVersion: fromVer, ToVersion: st.LatestVersion, Error: err.Error(), Message: err.Error()}
				return m.finishApply(o, res, "failed"), err
			}
			appRefreshed = refreshed
		}
	}

	_ = os.Remove(bakPath)
	if companionBak != "" {
		_ = os.Remove(companionBak)
	}

	msg := fmt.Sprintf("已验证并替换至 PeaceClaude v%s，等待平滑重启生效", st.LatestVersion)
	if isReinstall {
		msg = fmt.Sprintf("已重新安装 PeaceClaude v%s，等待平滑重启生效", st.LatestVersion)
	}
	res := ApplyResult{
		OK:           true,
		Upgraded:     true,
		Action:       "restart_required",
		FromVersion:  fromVer,
		ToVersion:    st.LatestVersion,
		TargetBinary: targetBin,
		AppRefreshed: appRefreshed,
		Message:      msg,
	}
	return m.finishApply(o, res, "restarting"), nil
}

func extractBinaryFromTarGz(archivePath, dstPath string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("打开更新压缩包失败: %w", err)
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("解压 gzip 失败: %w", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 tar 归档失败: %w", err)
		}
		clean := filepath.ToSlash(filepath.Clean(hdr.Name))
		if strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "..") || strings.Contains(clean, "/../") {
			return fmt.Errorf("归档包含非法路径，已拒绝: %s", hdr.Name)
		}
		parts := strings.Split(clean, "/")
		if len(parts) == 2 && parts[1] == "peaceclaude" && hdr.Typeflag == tar.TypeReg {
			if hdr.Size <= 0 || hdr.Size > maxExtractedBinarySize {
				return fmt.Errorf("归档中 peaceclaude 二进制体积异常 (%d bytes)", hdr.Size)
			}
			out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			n, copyErr := io.Copy(out, io.LimitReader(tr, maxExtractedBinarySize+1))
			_ = out.Close()
			if copyErr != nil {
				return fmt.Errorf("提取 peaceclaude 二进制失败: %w", copyErr)
			}
			if n > maxExtractedBinarySize {
				_ = os.Remove(dstPath)
				return errors.New("解压后二进制超过 128MB 安全上限，已中止")
			}
			return os.Chmod(dstPath, 0o755)
		}
	}
	return errors.New("更新压缩包中未找到 peaceclaude 可执行文件")
}

func smokeTestBinary(ctx context.Context, binPath, expectedVer string) error {
	tctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, binPath, "version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("新版本二进制自检失败: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	got := strings.TrimSpace(string(out))
	want := NormalizeVersion(expectedVer)
	if !strings.Contains(got, want) {
		return fmt.Errorf("新版本二进制自检版本号不匹配（期望包含 %s，实得 %q）", want, got)
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return os.Chmod(dst, mode)
}

func moveOrCopyFile(src, dst string, mode os.FileMode) error {
	if err := os.Rename(src, dst); err == nil {
		return os.Chmod(dst, mode)
	}
	if err := copyFile(src, dst, mode); err != nil {
		return err
	}
	_ = os.Remove(src)
	return nil
}

func replaceBinaryAtomically(stagedBin, targetBin string) (string, error) {
	dir := filepath.Dir(targetBin)
	info, err := os.Stat(targetBin)
	mode := os.FileMode(0o755)
	if err == nil {
		mode = info.Mode().Perm()
		if mode&0o111 == 0 {
			mode = 0o755
		}
	}
	tmpNew := filepath.Join(dir, fmt.Sprintf(".%s.new.%d", filepath.Base(targetBin), os.Getpid()))
	if err := copyFile(stagedBin, tmpNew, mode); err != nil {
		return "", fmt.Errorf("写入新二进制临时文件失败: %w", err)
	}
	bakPath := targetBin + ".bak"
	_ = os.Remove(bakPath)
	if err == nil {
		if berr := copyFile(targetBin, bakPath, mode); berr != nil {
			_ = os.Remove(tmpNew)
			return "", fmt.Errorf("备份旧二进制失败: %w", berr)
		}
	}
	if err := os.Rename(tmpNew, targetBin); err != nil {
		_ = os.Remove(tmpNew)
		_ = os.Remove(bakPath)
		return "", fmt.Errorf("原子替换二进制失败: %w", err)
	}
	return bakPath, nil
}

func restoreBackup(bakPath, targetBin string) error {
	if bakPath == "" {
		return nil
	}
	if _, err := os.Stat(bakPath); err != nil {
		return err
	}
	return os.Rename(bakPath, targetBin)
}

func ensureAliasSymlinks(dir string) {
	mainBin := filepath.Join(dir, "peaceclaude")
	if _, err := os.Stat(mainBin); err != nil {
		return
	}
	for _, alias := range []string{"pclaude", "peacegate", "pgate"} {
		linkPath := filepath.Join(dir, alias)
		if info, err := os.Lstat(linkPath); err == nil {
			if info.Mode()&os.ModeSymlink == 0 {
				continue
			}
			_ = os.Remove(linkPath)
		}
		_ = os.Symlink("peaceclaude", linkPath)
	}
}

func refreshInstalledAppBundles(ctx context.Context, newBin string) (bool, error) {
	home, _ := os.UserHomeDir()
	candidates := []string{"/Applications"}
	if home != "" {
		candidates = append(candidates, filepath.Join(home, "Applications"))
	}
	refreshed := false
	for _, parent := range candidates {
		appPath := filepath.Join(parent, "PeaceClaude.app")
		if info, err := os.Stat(appPath); err != nil || !info.IsDir() {
			continue
		}
		if !isDirWritable(parent) {
			continue
		}
		tctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		out, err := exec.CommandContext(tctx, newBin, "app", "install", "--dir", parent).CombinedOutput()
		cancel()
		if err != nil {
			return refreshed, fmt.Errorf("%s: %w (%s)", appPath, err, strings.TrimSpace(string(out)))
		}
		refreshed = true
	}
	return refreshed, nil
}
