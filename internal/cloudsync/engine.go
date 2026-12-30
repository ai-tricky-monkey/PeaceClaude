package cloudsync

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

type Manager struct {
	mu              sync.RWMutex
	pollMu          sync.Mutex
	refreshMu       sync.Mutex
	nowFn           func() time.Time
	baseDir         string
	client          *GitHubClient
	customClient    bool
	kdfIterations   int
	auth            *AuthState
	vaultKey        []byte
	vaultSalt       []byte
	vaultIter       int
	state           *LocalSyncState
	pendingFlow     *PendingDeviceFlow
	pendingClientID string
	syncing         bool
}

func (m *Manager) now() time.Time {
	m.mu.RLock()
	fn := m.nowFn
	m.mu.RUnlock()
	if fn != nil {
		return fn()
	}
	return time.Now()
}

// SetNowFunc overrides the clock (tests only).
func (m *Manager) SetNowFunc(fn func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nowFn = fn
}

// CancelDeviceFlow clears any in-progress GitHub Device Flow state.
func (m *Manager) CancelDeviceFlow() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pendingFlow = nil
	m.pendingClientID = ""
}

func NewManager() *Manager {
	m := &Manager{
		kdfIterations: DefaultKDFIterations,
		state:         &LocalSyncState{},
	}
	m.Reload()
	return m
}

// SetGitHubClient injects a custom/mock GitHubClient (used in tests).
func (m *Manager) SetGitHubClient(c *GitHubClient) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.client = c
	m.customClient = (c != nil)
}

// SetKDFIterations overrides PBKDF2 iterations (tests only; production keeps DefaultKDFIterations).
func (m *Manager) SetKDFIterations(iter int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if iter >= MinKDFIterations && iter <= MaxKDFIterations {
		m.kdfIterations = iter
	}
}

func (m *Manager) effectiveKDFIterLocked() int {
	if m.kdfIterations >= MinKDFIterations && m.kdfIterations <= MaxKDFIterations {
		return m.kdfIterations
	}
	return DefaultKDFIterations
}

func (m *Manager) ensureLoadedLocked() {
	curBase := config.BaseDir()
	if m.baseDir == curBase {
		return
	}
	m.baseDir = curBase
	m.auth = nil
	m.vaultKey = nil
	m.vaultSalt = nil
	m.vaultIter = 0
	m.pendingFlow = nil
	m.pendingClientID = ""
	if a, err := LoadAuth(); err == nil && a != nil {
		m.auth = a
		if a.VaultPersisted && a.VaultKeyB64 != "" {
			if k, err := base64.StdEncoding.DecodeString(a.VaultKeyB64); err == nil && len(k) == aesKeySize {
				m.vaultKey = k
				m.vaultIter = a.VaultKDFIter
				if a.VaultSaltB64 != "" {
					m.vaultSalt, _ = base64.StdEncoding.DecodeString(a.VaultSaltB64)
				}
			}
		}
	}
	m.state = LoadSyncState()
	if m.state == nil {
		m.state = &LocalSyncState{}
	}
}

func (m *Manager) Reload() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.baseDir = ""
	m.ensureLoadedLocked()
}

func (m *Manager) clientFor(cfg *config.Config) *GitHubClient {
	m.mu.RLock()
	if m.customClient && m.client != nil {
		c := m.client
		m.mu.RUnlock()
		return c
	}
	m.mu.RUnlock()
	proxyURL := ""
	if cfg != nil && cfg.CloudSync.ShouldUseProxyForGitHub() {
		proxyURL = cfg.HTTPProxyURL()
	}
	return NewGitHubClient(DefaultGitHubAPIBase, DefaultGitHubOAuthBase, proxyURL)
}

func (m *Manager) Status(cfg *config.Config) CloudStatus {
	m.mu.RLock()
	baseChanged := (m.baseDir != config.BaseDir())
	m.mu.RUnlock()
	if baseChanged {
		m.Reload()
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	var csCfg config.CloudSyncConfig
	if cfg != nil {
		csCfg = cfg.CloudSync
	}
	var pending *PendingDeviceFlow
	now := time.Now()
	if m.nowFn != nil {
		now = m.nowFn()
	}
	if m.pendingFlow != nil && now.Before(m.pendingFlow.ExpiresAt) {
		cp := *m.pendingFlow
		pending = &cp
	}
	st := m.state
	if st == nil {
		st = &LocalSyncState{}
	}
	var ghAccounts []string
	ghAvail := HasGHCLI()
	if ghAvail {
		gctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		ghAccounts = ListGHCLIAccounts(gctx)
		cancel()
	}
	return CloudStatus{
		HostID:         EnsureHostID(),
		DeviceName:     ResolveDeviceName(cfg),
		Auth:           m.auth.Redacted(),
		Config:         csCfg,
		VaultUnlocked:  len(m.vaultKey) == aesKeySize,
		VaultHasCanary: st.HasCanary,
		Syncing:        m.syncing,
		GHCLIAvailable: ghAvail,
		GHAccounts:     ghAccounts,
		LastSyncAt:     st.LastSyncAt,
		LastError:      st.LastError,
		Devices:        append([]DeviceSnapshot(nil), st.Devices...),
		Profiles:       append([]RemoteProfileMeta(nil), st.Profiles...),
		Leases:         append([]ProfileLease(nil), st.Leases...),
		EnvDiffs:       append([]EnvDiffItem(nil), st.EnvDiffs...),
		LastReport:     st.LastReport,
		PendingFlow:    pending,
	}
}

func (m *Manager) Summary() CloudSummary {
	m.mu.RLock()
	baseChanged := (m.baseDir != config.BaseDir())
	m.mu.RUnlock()
	if baseChanged {
		m.Reload()
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.auth == nil || m.auth.AccessToken == "" {
		return CloudSummary{}
	}
	st := m.state
	if st == nil {
		st = &LocalSyncState{}
	}
	conflicts := 0
	egressMismatch := false
	for _, d := range st.EnvDiffs {
		if d.Severity == "warn" {
			conflicts++
		}
		if d.Code == "egress_ip_mismatch" {
			egressMismatch = true
		}
	}
	return CloudSummary{
		LoggedIn:       true,
		Login:          m.auth.Login,
		RepoFullName:   m.auth.RepoOwner + "/" + m.auth.RepoName,
		VaultUnlocked:  len(m.vaultKey) == aesKeySize,
		DevicesCount:   len(st.Devices),
		Conflicts:      conflicts,
		EgressMismatch: egressMismatch,
		LastSyncAt:     st.LastSyncAt,
		LastError:      st.LastError,
	}
}

// RemoteLeasesMap returns profileName -> ProfileLease for quick account badge annotation.
func (m *Manager) RemoteLeasesMap() map[string]ProfileLease {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.state == nil || len(m.state.Leases) == 0 {
		return nil
	}
	out := make(map[string]ProfileLease, len(m.state.Leases))
	for _, l := range m.state.Leases {
		out[l.Profile] = l
	}
	return out
}

func (m *Manager) StartDeviceFlow(ctx context.Context, cfg *config.Config, clientID string) (*PendingDeviceFlow, error) {
	if strings.TrimSpace(clientID) == "" && cfg != nil {
		clientID = cfg.CloudSync.GitHubClientID
	}
	if strings.TrimSpace(clientID) == "" {
		clientID = DefaultGitHubClientID
	}
	cli := m.clientFor(cfg)
	resp, err := cli.StartDeviceFlow(ctx, clientID)
	if err != nil {
		return nil, err
	}
	now := m.now().UTC()
	interval := resp.Interval
	if interval < 5 {
		interval = 5
	}
	pf := &PendingDeviceFlow{
		DeviceCode:      resp.DeviceCode,
		UserCode:        resp.UserCode,
		VerificationURI: resp.VerificationURI,
		IntervalSec:     interval,
		NextPollAt:      now.Add(time.Duration(interval+1) * time.Second),
		ExpiresAt:       now.Add(time.Duration(resp.ExpiresIn) * time.Second),
	}
	m.mu.Lock()
	m.ensureLoadedLocked()
	m.pendingFlow = pf
	m.pendingClientID = strings.TrimSpace(clientID)
	m.mu.Unlock()
	cp := *pf
	return &cp, nil
}

func (m *Manager) PollDeviceFlow(ctx context.Context, cfg *config.Config) (authorized bool, statusMsg string, err error) {
	m.pollMu.Lock()
	defer m.pollMu.Unlock()

	m.mu.RLock()
	pf := m.pendingFlow
	cid := m.pendingClientID
	m.mu.RUnlock()
	if pf == nil || pf.DeviceCode == "" {
		return false, "no_pending_flow", errors.New("当前没有进行中的 GitHub 设备授权请求")
	}
	now := m.now().UTC()
	if now.After(pf.ExpiresAt) {
		m.mu.Lock()
		m.pendingFlow = nil
		m.pendingClientID = ""
		m.mu.Unlock()
		return false, "expired", errors.New("设备授权码已过期，请重新发起")
	}
	// Strictly respect GitHub's polling cooldown on the server side so rapid clicks
	// or multiple tabs never trigger repeated `slow_down` penalties.
	if !pf.NextPollAt.IsZero() && now.Before(pf.NextPollAt) {
		return false, "waiting_interval", nil
	}
	cli := m.clientFor(cfg)
	resp, err := cli.PollDeviceFlow(ctx, cid, pf.DeviceCode)
	now = m.now().UTC()
	if err != nil {
		m.mu.Lock()
		if m.pendingFlow == pf {
			m.pendingFlow.NextPollAt = now.Add(time.Duration(pf.IntervalSec+1) * time.Second)
		}
		m.mu.Unlock()
		return false, "error", err
	}
	if resp.AccessToken != "" {
		// GitHub consumes device_code once access_token is issued; clear pendingFlow
		// regardless of whether repository setup succeeds so stale codes never linger.
		m.mu.Lock()
		m.pendingFlow = nil
		m.pendingClientID = ""
		m.mu.Unlock()
		owner, repoName, branch := loginRepoTarget(cfg, "", "")
		if err := m.finalizeLogin(ctx, cfg, loginCredentials{
			Method:                "device_flow",
			AccessToken:           resp.AccessToken,
			RefreshToken:          resp.RefreshToken,
			ClientID:              cid,
			ExpiresIn:             resp.ExpiresIn,
			RefreshTokenExpiresIn: resp.RefreshTokenExpiresIn,
		}, owner, repoName, branch); err != nil {
			return false, "error", err
		}
		return true, "authorized", nil
	}
	switch resp.Error {
	case "authorization_pending":
		m.mu.Lock()
		if m.pendingFlow == pf {
			if resp.Interval > m.pendingFlow.IntervalSec {
				m.pendingFlow.IntervalSec = resp.Interval
			}
			m.pendingFlow.NextPollAt = now.Add(time.Duration(m.pendingFlow.IntervalSec+1) * time.Second)
		}
		m.mu.Unlock()
		return false, "authorization_pending", nil
	case "slow_down":
		m.mu.Lock()
		if m.pendingFlow == pf {
			newInt := m.pendingFlow.IntervalSec + 5
			if resp.Interval > newInt {
				newInt = resp.Interval
			}
			m.pendingFlow.IntervalSec = newInt
			m.pendingFlow.NextPollAt = now.Add(time.Duration(newInt+2) * time.Second)
		}
		m.mu.Unlock()
		return false, "slow_down", nil
	case "expired_token", "access_denied":
		m.mu.Lock()
		m.pendingFlow = nil
		m.pendingClientID = ""
		m.mu.Unlock()
		msg := resp.ErrorDesc
		if msg == "" {
			msg = resp.Error
		}
		return false, resp.Error, fmt.Errorf("授权已终止：%s", msg)
	default:
		msg := resp.ErrorDesc
		if msg == "" {
			msg = resp.Error
		}
		if msg == "" {
			msg = "unknown_error"
		}
		return false, "error", fmt.Errorf("GitHub 授权失败：%s", msg)
	}
}

func (m *Manager) LoginWithGHCLI(ctx context.Context, cfg *config.Config, owner, repoName string) error {
	return m.LoginWithGHCLIAccount(ctx, cfg, "", owner, repoName)
}

func (m *Manager) LoginWithGHCLIAccount(ctx context.Context, cfg *config.Config, account, owner, repoName string) error {
	acc := strings.TrimSpace(account)
	tok, err := ImportGHCLITokenForAccount(ctx, acc)
	if err != nil {
		return err
	}
	o, r, b := loginRepoTarget(cfg, owner, repoName)
	return m.finalizeLogin(ctx, cfg, loginCredentials{
		Method:      "gh_cli",
		AccessToken: tok,
		GHAccount:   acc,
	}, o, r, b)
}

func (m *Manager) LoginWithPAT(ctx context.Context, cfg *config.Config, token, owner, repoName string) error {
	tok := strings.TrimSpace(token)
	if tok == "" {
		return errors.New("GitHub Personal Access Token 不能为空")
	}
	o, r, b := loginRepoTarget(cfg, owner, repoName)
	return m.finalizeLogin(ctx, cfg, loginCredentials{
		Method:      "pat",
		AccessToken: tok,
	}, o, r, b)
}

// loginRepoTarget never inherits a previous account's RepoOwner from config.json;
// when explicitOwner is empty, finalizeLogin binds the repo to the newly authenticated user.
func loginRepoTarget(cfg *config.Config, explicitOwner, explicitRepo string) (string, string, string) {
	repoName := strings.TrimSpace(explicitRepo)
	branch := ""
	if cfg != nil {
		if repoName == "" {
			repoName = cfg.CloudSync.EffectiveRepoName()
		}
		branch = cfg.CloudSync.EffectiveBranch()
	}
	if repoName == "" {
		repoName = "peaceclaude-sync"
	}
	if branch == "" {
		branch = "main"
	}
	return strings.TrimSpace(explicitOwner), repoName, branch
}

func repoDefaults(cfg *config.Config, owner, repoName, branch string) (string, string, string) {
	if cfg != nil {
		if strings.TrimSpace(owner) == "" {
			owner = cfg.CloudSync.RepoOwner
		}
		if strings.TrimSpace(repoName) == "" {
			repoName = cfg.CloudSync.EffectiveRepoName()
		}
		if strings.TrimSpace(branch) == "" {
			branch = cfg.CloudSync.EffectiveBranch()
		}
	}
	if strings.TrimSpace(repoName) == "" {
		repoName = "peaceclaude-sync"
	}
	if strings.TrimSpace(branch) == "" {
		branch = "main"
	}
	return strings.TrimSpace(owner), strings.TrimSpace(repoName), strings.TrimSpace(branch)
}

type loginCredentials struct {
	Method                string
	AccessToken           string
	RefreshToken          string
	ClientID              string
	ExpiresIn             int
	RefreshTokenExpiresIn int
	GHAccount             string
}

func (m *Manager) finalizeLogin(ctx context.Context, cfg *config.Config, creds loginCredentials, owner, repoName, branch string) error {
	token := strings.TrimSpace(creds.AccessToken)
	cli := m.clientFor(cfg)
	user, err := cli.GetViewer(ctx, token)
	if err != nil {
		return err
	}
	if strings.TrimSpace(owner) == "" {
		owner = user.Login
	}
	repo, err := cli.EnsurePrivateRepo(ctx, token, user.Login, owner, repoName)
	if err != nil {
		return err
	}
	if branch == "" || branch == "main" {
		if strings.TrimSpace(repo.DefaultBranch) != "" {
			branch = repo.DefaultBranch
		}
	}
	now := m.now().UTC()
	var tokenExp, refreshExp time.Time
	if creds.ExpiresIn > 0 {
		tokenExp = now.Add(time.Duration(creds.ExpiresIn) * time.Second)
	} else if !user.TokenExpiresAt.IsZero() {
		tokenExp = user.TokenExpiresAt.UTC()
	}
	if creds.RefreshTokenExpiresIn > 0 {
		refreshExp = now.Add(time.Duration(creds.RefreshTokenExpiresIn) * time.Second)
	}
	ghAcc := strings.TrimSpace(creds.GHAccount)
	if creds.Method == "gh_cli" && ghAcc == "" {
		ghAcc = user.Login
	}
	a := &AuthState{
		Provider:              "github",
		AuthMethod:            creds.Method,
		Login:                 user.Login,
		DisplayName:           user.Name,
		AvatarURL:             user.AvatarURL,
		Email:                 user.Email,
		AccessToken:           token,
		ClientID:              strings.TrimSpace(creds.ClientID),
		RefreshToken:          strings.TrimSpace(creds.RefreshToken),
		TokenExpiresAt:        tokenExp,
		RefreshTokenExpiresAt: refreshExp,
		GHAccount:             ghAcc,
		RepoOwner:             repo.Owner.Login,
		RepoName:              repo.Name,
		RepoPrivate:           repo.Private,
		RepoHTMLURL:           repo.HTMLURL,
		Branch:                branch,
		LoggedInAt:            now,
	}
	if a.RepoOwner == "" {
		a.RepoOwner = owner
	}
	var man Manifest
	hasCanary := false
	if manRaw, _, mErr := cli.GetFile(ctx, token, a.RepoOwner, a.RepoName, branch, ManifestPath); mErr == nil {
		if json.Unmarshal(manRaw, &man) == nil && man.VaultCanary != nil {
			hasCanary = true
		}
	}

	// Preserve existing E2EE derived key when re-authenticating the exact same account & private repo.
	m.mu.RLock()
	prevAuth := m.auth
	prevKey := append([]byte(nil), m.vaultKey...)
	prevSalt := append([]byte(nil), m.vaultSalt...)
	prevIter := m.vaultIter
	m.mu.RUnlock()
	if prevAuth == nil {
		if diskAuth, dErr := LoadAuth(); dErr == nil && diskAuth != nil {
			prevAuth = diskAuth
		}
	}
	if len(prevKey) != aesKeySize && prevAuth != nil && prevAuth.VaultPersisted && prevAuth.VaultKeyB64 != "" {
		if k, dErr := base64.StdEncoding.DecodeString(prevAuth.VaultKeyB64); dErr == nil && len(k) == aesKeySize {
			prevKey = k
			prevIter = prevAuth.VaultKDFIter
			if prevAuth.VaultSaltB64 != "" {
				prevSalt, _ = base64.StdEncoding.DecodeString(prevAuth.VaultSaltB64)
			}
		}
	}
	preserveVault := false
	if prevAuth != nil && len(prevKey) == aesKeySize &&
		strings.EqualFold(prevAuth.Login, user.Login) &&
		strings.EqualFold(prevAuth.RepoOwner, a.RepoOwner) &&
		strings.EqualFold(prevAuth.RepoName, a.RepoName) {
		if !hasCanary || VerifyCanary(prevKey, man.VaultCanary) == nil {
			preserveVault = true
		}
	}
	if preserveVault {
		a.VaultPersisted = prevAuth.VaultPersisted
		if a.VaultPersisted {
			a.VaultKeyB64 = base64.StdEncoding.EncodeToString(prevKey)
			if len(prevSalt) > 0 {
				a.VaultSaltB64 = base64.StdEncoding.EncodeToString(prevSalt)
			}
			a.VaultKDFIter = prevIter
		}
	}

	if err := SaveAuth(a); err != nil {
		return err
	}
	m.mu.Lock()
	m.ensureLoadedLocked()
	m.auth = a
	if preserveVault {
		m.vaultKey = prevKey
		m.vaultSalt = prevSalt
		m.vaultIter = prevIter
	} else {
		m.vaultKey = nil
		m.vaultSalt = nil
		m.vaultIter = 0
	}
	if m.state == nil {
		m.state = &LocalSyncState{}
	}
	m.state.HasCanary = hasCanary
	m.state.LastError = ""
	_ = SaveSyncState(m.state)
	m.mu.Unlock()
	return nil
}

func isUnauthorizedErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUnauthorized) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "HTTP 401") || strings.Contains(msg, "Bad credentials")
}

// EnsureFreshSession proactively refreshes expiring OAuth tokens when a refresh token is stored.
func (m *Manager) EnsureFreshSession(ctx context.Context, cfg *config.Config) error {
	_, err := m.ensureFreshAuth(ctx, cfg, false)
	return err
}

func (m *Manager) ensureFreshAuth(ctx context.Context, cfg *config.Config, forceRefresh bool) (*AuthState, error) {
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()

	m.mu.RLock()
	if m.auth == nil || m.auth.AccessToken == "" {
		m.mu.RUnlock()
		return nil, errors.New("请先登录 GitHub 账号")
	}
	cur := *m.auth
	m.mu.RUnlock()

	now := m.now().UTC()
	cli := m.clientFor(cfg)

	// Path 1: GitHub Device Flow refresh token rotation (180-day sliding window, no client_secret needed).
	shouldRefreshOAuth := cur.RefreshToken != "" && (forceRefresh || (!cur.TokenExpiresAt.IsZero() && !now.Add(30*time.Minute).Before(cur.TokenExpiresAt)))
	if shouldRefreshOAuth {
		cid := strings.TrimSpace(cur.ClientID)
		if cid == "" && cfg != nil {
			cid = strings.TrimSpace(cfg.CloudSync.GitHubClientID)
		}
		if cid == "" {
			cid = DefaultGitHubClientID
		}
		resp, err := cli.RefreshDeviceToken(ctx, cid, cur.RefreshToken)
		if err != nil {
			if forceRefresh || cur.TokenExpiresAt.IsZero() || !now.Before(cur.TokenExpiresAt) {
				return nil, err
			}
			log.Printf("[cloud-sync] proactive token refresh deferred (current token still valid): %v", err)
			return &cur, nil
		}
		updated := cur
		updated.AccessToken = strings.TrimSpace(resp.AccessToken)
		if strings.TrimSpace(resp.RefreshToken) != "" {
			updated.RefreshToken = strings.TrimSpace(resp.RefreshToken)
		}
		if updated.ClientID == "" {
			updated.ClientID = cid
		}
		if resp.ExpiresIn > 0 {
			updated.TokenExpiresAt = now.Add(time.Duration(resp.ExpiresIn) * time.Second)
		}
		if resp.RefreshTokenExpiresIn > 0 {
			updated.RefreshTokenExpiresAt = now.Add(time.Duration(resp.RefreshTokenExpiresIn) * time.Second)
		}
		// Persist strictly BEFORE swapping in-memory state because GitHub refresh tokens are single-use.
		if err := SaveAuth(&updated); err != nil {
			return nil, fmt.Errorf("持久化续期后的 GitHub 令牌失败: %w", err)
		}
		m.mu.Lock()
		m.auth = &updated
		m.mu.Unlock()
		return &updated, nil
	}

	// Path 2: gh CLI token recovery on 401.
	if forceRefresh && cur.AuthMethod == "gh_cli" {
		tok, err := ImportGHCLITokenForAccount(ctx, cur.GHAccount)
		if err != nil {
			return nil, err
		}
		if tok != "" && tok != cur.AccessToken {
			user, vErr := cli.GetViewer(ctx, tok)
			if vErr != nil {
				return nil, vErr
			}
			if !strings.EqualFold(user.Login, cur.Login) {
				return nil, fmt.Errorf("本机 gh 账号已切换为 @%s，与当前同步账号 @%s 不一致", user.Login, cur.Login)
			}
			updated := cur
			updated.AccessToken = tok
			updated.TokenExpiresAt = user.TokenExpiresAt
			if err := SaveAuth(&updated); err != nil {
				return nil, err
			}
			m.mu.Lock()
			m.auth = &updated
			m.mu.Unlock()
			return &updated, nil
		}
		return &cur, ErrUnauthorized
	}

	// Path 3: Backfill missing TokenExpiresAt metadata for legacy sessions (no forced re-login).
	if !forceRefresh && cur.TokenExpiresAt.IsZero() && cur.RefreshToken == "" && cur.AuthMethod == "device_flow" {
		if user, vErr := cli.GetViewer(ctx, cur.AccessToken); vErr == nil && !user.TokenExpiresAt.IsZero() {
			updated := cur
			updated.TokenExpiresAt = user.TokenExpiresAt
			if SaveAuth(&updated) == nil {
				m.mu.Lock()
				m.auth = &updated
				m.mu.Unlock()
				return &updated, nil
			}
		}
	}

	return &cur, nil
}

func (m *Manager) SetupRepo(ctx context.Context, cfg *config.Config, owner, repoName, branch string) (*GitHubRepo, error) {
	a, err := m.ensureFreshAuth(ctx, cfg, false)
	if err != nil {
		return nil, err
	}
	o, r, b := repoDefaults(cfg, owner, repoName, branch)
	if o == "" {
		o = a.Login
	}
	cli := m.clientFor(cfg)
	repo, err := cli.EnsurePrivateRepo(ctx, a.AccessToken, a.Login, o, r)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(b) == "" {
		b = repo.DefaultBranch
	}
	if b == "" {
		b = "main"
	}
	m.mu.Lock()
	m.auth.RepoOwner = repo.Owner.Login
	if m.auth.RepoOwner == "" {
		m.auth.RepoOwner = o
	}
	m.auth.RepoName = repo.Name
	m.auth.RepoPrivate = repo.Private
	m.auth.RepoHTMLURL = repo.HTMLURL
	m.auth.Branch = b
	_ = SaveAuth(m.auth)
	m.mu.Unlock()
	return repo, nil
}

func (m *Manager) Logout() error {
	m.mu.Lock()
	m.auth = nil
	m.vaultKey = nil
	m.vaultSalt = nil
	m.vaultIter = 0
	m.pendingFlow = nil
	m.pendingClientID = ""
	m.state = &LocalSyncState{}
	m.mu.Unlock()
	_ = os.Remove(config.CloudSyncStatePath())
	return ClearAuth()
}

func (m *Manager) UnlockVault(ctx context.Context, cfg *config.Config, passphrase string, persistKey bool) error {
	if strings.TrimSpace(passphrase) == "" {
		return errors.New("请输入 E2EE 加密主口令")
	}
	a, err := m.ensureFreshAuth(ctx, cfg, false)
	if err != nil {
		return err
	}
	m.mu.RLock()
	iter := m.effectiveKDFIterLocked()
	m.mu.RUnlock()
	cli := m.clientFor(cfg)
	if _, err := cli.EnsurePrivateRepo(ctx, a.AccessToken, a.Login, a.RepoOwner, a.RepoName); err != nil {
		return err
	}

	hostID := EnsureHostID()
	raw, sha, err := cli.GetFile(ctx, a.AccessToken, a.RepoOwner, a.RepoName, a.Branch, ManifestPath)
	var man Manifest
	if err == nil {
		_ = json.Unmarshal(raw, &man)
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}

	var key, salt []byte
	var usedIter int
	if man.VaultCanary != nil {
		salt, usedIter, err = DecodeEnvelopeSalt(man.VaultCanary)
		if err != nil {
			return err
		}
		key, err = DeriveKey(passphrase, salt, usedIter)
		if err != nil {
			return err
		}
		if err := VerifyCanary(key, man.VaultCanary); err != nil {
			return err
		}
	} else {
		canary, k, s, err := BuildCanary(passphrase, hostID, iter)
		if err != nil {
			return err
		}
		key, salt, usedIter = k, s, iter
		now := time.Now().UTC()
		if man.SchemaVersion == 0 {
			man.SchemaVersion = ManifestSchemaVersion
			man.OwnerLogin = a.Login
			man.CreatedAt = now
		}
		man.UpdatedAt = now
		man.UpdatedByHost = hostID
		man.VaultCanary = canary
		manRaw, err := json.MarshalIndent(man, "", "  ")
		if err != nil {
			return err
		}
		if _, err := cli.PutFile(ctx, a.AccessToken, a.RepoOwner, a.RepoName, a.Branch, ManifestPath, "chore(sync): initialize E2EE vault canary", append(manRaw, '\n'), sha); err != nil {
			return err
		}
	}

	m.mu.Lock()
	m.vaultKey = key
	m.vaultSalt = salt
	m.vaultIter = usedIter
	if m.auth != nil {
		if persistKey {
			m.auth.VaultPersisted = true
			m.auth.VaultKeyB64 = base64.StdEncoding.EncodeToString(key)
			m.auth.VaultSaltB64 = base64.StdEncoding.EncodeToString(salt)
			m.auth.VaultKDFIter = usedIter
		} else {
			m.auth.VaultPersisted = false
			m.auth.VaultKeyB64 = ""
			m.auth.VaultSaltB64 = ""
			m.auth.VaultKDFIter = 0
		}
		_ = SaveAuth(m.auth)
	}
	if m.state != nil {
		m.state.HasCanary = true
		_ = SaveSyncState(m.state)
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) LockVault() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.vaultKey = nil
	m.vaultSalt = nil
	m.vaultIter = 0
	if m.auth != nil {
		m.auth.VaultPersisted = false
		m.auth.VaultKeyB64 = ""
		m.auth.VaultSaltB64 = ""
		m.auth.VaultKDFIter = 0
		_ = SaveAuth(m.auth)
	}
}

func (m *Manager) SyncNow(ctx context.Context, cfg *config.Config, envIn EnvInput, opts SyncOptions) (*SyncReport, error) {
	dir := strings.ToLower(strings.TrimSpace(opts.Direction))
	switch dir {
	case "", "both":
		dir = "both"
	case "push", "pull":
	default:
		return nil, fmt.Errorf("不支持的同步方向: %s", opts.Direction)
	}
	allowPush := dir == "both" || dir == "push"
	allowPull := dir == "both" || dir == "pull"

	m.mu.Lock()
	m.ensureLoadedLocked()
	if m.syncing {
		m.mu.Unlock()
		return nil, errors.New("正在同步中，请稍后再试")
	}
	if m.auth == nil || m.auth.AccessToken == "" {
		m.mu.Unlock()
		return nil, errors.New("尚未登录 GitHub 账号")
	}
	m.syncing = true
	auth := *m.auth
	vKey := append([]byte(nil), m.vaultKey...)
	vSalt := append([]byte(nil), m.vaultSalt...)
	vIter := m.vaultIter
	prevSyncAt := m.state.LastSyncAt
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		m.syncing = false
		m.mu.Unlock()
	}()

	started := time.Now().UTC()
	report := &SyncReport{
		StartedAt:    started,
		Direction:    dir,
		RepoFullName: auth.RepoOwner + "/" + auth.RepoName,
	}
	recordErr := func(err error) (*SyncReport, error) {
		m.mu.Lock()
		if m.state == nil {
			m.state = &LocalSyncState{}
		}
		m.state.LastError = err.Error()
		_ = SaveSyncState(m.state)
		m.mu.Unlock()
		return nil, err
	}

	cli := m.clientFor(cfg)
	if freshAuth, ferr := m.ensureFreshAuth(ctx, cfg, false); ferr == nil && freshAuth != nil {
		auth = *freshAuth
	}
	repo, err := cli.EnsurePrivateRepo(ctx, auth.AccessToken, auth.Login, auth.RepoOwner, auth.RepoName)
	if err != nil && isUnauthorizedErr(err) && (auth.RefreshToken != "" || auth.AuthMethod == "gh_cli") {
		if freshAuth, ferr := m.ensureFreshAuth(ctx, cfg, true); ferr == nil && freshAuth != nil {
			auth = *freshAuth
			repo, err = cli.EnsurePrivateRepo(ctx, auth.AccessToken, auth.Login, auth.RepoOwner, auth.RepoName)
		}
	}
	if err != nil {
		return recordErr(err)
	}
	if !repo.Private {
		return recordErr(errors.New("安全拒绝：目标仓库不是私有仓库"))
	}

	hostID := EnsureHostID()
	devName := ResolveDeviceName(cfg)
	envIn.HostID = hostID
	envIn.DeviceName = devName
	if envIn.ActiveProfile == "" && cfg != nil {
		envIn.ActiveProfile = cfg.ActiveProfile
	}
	if len(envIn.Profiles) == 0 {
		envIn.Profiles = localProfilesAsNames(cfg)
	}

	// 1. Manifest & E2EE canary check
	var man Manifest
	manRaw, manSHA, err := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, ManifestPath)
	if err != nil && isUnauthorizedErr(err) && (auth.RefreshToken != "" || auth.AuthMethod == "gh_cli") {
		if freshAuth, ferr := m.ensureFreshAuth(ctx, cfg, true); ferr == nil && freshAuth != nil {
			auth = *freshAuth
			manRaw, manSHA, err = cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, ManifestPath)
		}
	}
	if err == nil {
		_ = json.Unmarshal(manRaw, &man)
	} else if !errors.Is(err, ErrNotFound) {
		return recordErr(err)
	}
	if man.SchemaVersion == 0 {
		now := time.Now().UTC()
		man = Manifest{
			SchemaVersion: ManifestSchemaVersion,
			OwnerLogin:    auth.Login,
			CreatedAt:     now,
			UpdatedAt:     now,
			UpdatedByHost: hostID,
		}
		if b, mErr := json.MarshalIndent(man, "", "  "); mErr == nil {
			_, _ = cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, ManifestPath, "chore(sync): initialize manifest", append(b, '\n'), manSHA)
		}
	}
	hasCanary := man.VaultCanary != nil
	if hasCanary && len(vKey) == aesKeySize {
		if err := VerifyCanary(vKey, man.VaultCanary); err != nil {
			vKey = nil
			m.LockVault()
			report.Warnings = append(report.Warnings, "本地缓存的保险箱密钥与云端校验值不匹配，已自动锁定，请重新输入主口令")
		} else if len(vSalt) == 0 {
			if s, it, dErr := DecodeEnvelopeSalt(man.VaultCanary); dErr == nil {
				vSalt, vIter = s, it
			}
		}
	}
	vaultUnlocked := len(vKey) == aesKeySize && len(vSalt) >= 8

	// 2. Push local device snapshot & pull all devices
	localSnap := BuildDeviceSnapshot(envIn)
	if allowPush {
		if b, err := json.MarshalIndent(localSnap, "", "  "); err == nil {
			devPath := fmt.Sprintf("devices/%s.json", hostID)
			if _, err := cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, devPath, "chore(sync): update device "+hostID, append(b, '\n'), ""); err != nil {
				report.Warnings = append(report.Warnings, "上传本机设备快照失败: "+err.Error())
			}
		}
	}
	var devices []DeviceSnapshot
	devEntries, err := cli.ListDir(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, "devices")
	if err == nil {
		for _, entry := range devEntries {
			if entry.Type != "file" || !strings.HasSuffix(entry.Name, ".json") {
				continue
			}
			raw, _, gErr := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, entry.Path)
			if gErr != nil {
				continue
			}
			var ds DeviceSnapshot
			if json.Unmarshal(raw, &ds) == nil && ds.HostID != "" {
				devices = append(devices, ds)
			}
		}
	}
	seenLocal := false
	for i := range devices {
		if devices[i].HostID == localSnap.HostID {
			devices[i] = localSnap
			seenLocal = true
		}
	}
	if !seenLocal {
		devices = append(devices, localSnap)
	}
	sort.Slice(devices, func(i, j int) bool {
		if devices[i].HostID == localSnap.HostID {
			return true
		}
		if devices[j].HostID == localSnap.HostID {
			return false
		}
		return devices[i].UpdatedAt.After(devices[j].UpdatedAt)
	})
	envDiffs := ComputeEnvDiffs(localSnap, devices)
	report.DevicesCount = len(devices)

	// 3. Profiles metadata + real app-layer identity IDs (machineID / userID / ant-did)
	localList, _ := profile.List(cfg)
	localByName := make(map[string]*profile.Profile, len(localList))
	for i := range localList {
		p := localList[i]
		_, _ = profile.CaptureAppIdentity(&p)
		localByName[p.Name] = &p
	}

	remoteByName := map[string]RemoteProfileMeta{}
	profDirs, _ := cli.ListDir(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, "profiles")
	for _, entry := range profDirs {
		if entry.Type != "dir" || profile.ValidateName(entry.Name) != nil {
			continue
		}
		raw, _, gErr := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, "profiles/"+entry.Name+"/meta.json")
		if gErr != nil {
			continue
		}
		var rm RemoteProfileMeta
		if json.Unmarshal(raw, &rm) == nil && rm.Name != "" {
			remoteByName[rm.Name] = rm
		}
	}

	// Pull newer or missing remote profiles
	if allowPull {
		for name, rm := range remoteByName {
			lp, exists := localByName[name]
			shouldPull := !exists || opts.ForceApplyIDs || rm.UpdatedAt.After(lp.UpdatedAt.Add(time.Second))
			if !shouldPull {
				continue
			}
			ensured, err := profile.Ensure(cfg, name, rm.Note)
			if err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("创建本地档案 %s 失败: %v", name, err))
				continue
			}
			ensured.DisplayName = rm.DisplayName
			ensured.AvatarID = rm.AvatarID
			ensured.Note = rm.Note
			ensured.ExpectedIP = rm.ExpectedIP
			ensured.Timezone = rm.Timezone
			ensured.Language = rm.Language
			ensured.ManualPlan = rm.ManualPlan
			ensured.ManualRegisteredAt = rm.ManualRegisteredAt
			ensured.ManualLocked = rm.ManualLocked
			if rm.Fingerprint.DeviceUUID != "" {
				ensured.Fingerprint = rm.Fingerprint
			}
			ensured.CreatedAt = rm.CreatedAt
			ensured.UpdatedAt = rm.UpdatedAt
			if err := profile.SaveSyncedMeta(ensured); err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("保存档案 %s 元数据失败: %v", name, err))
				continue
			}
			applied, aErr := profile.ApplyAppIdentity(ensured)
			if aErr != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("写入档案 %s 应用层 ID 失败: %v", name, aErr))
			} else {
				for _, rel := range applied {
					report.AppIDsApplied = append(report.AppIDsApplied, name+"/"+rel)
				}
			}
			report.ProfilesPulled = append(report.ProfilesPulled, name)
			localByName[name] = ensured
		}
	}

	// Push newer or missing local profiles
	if allowPush {
		for name, lp := range localByName {
			rm, exists := remoteByName[name]
			shouldPush := !exists || dir == "push" || lp.UpdatedAt.After(rm.UpdatedAt.Add(time.Second))
			if !shouldPush {
				continue
			}
			hasCLIVault := rm.HasCLICredsVault
			if rawCreds, cErr := profile.ExportCLICredentialsJSON(lp.CLIConfigDir); cErr == nil && len(rawCreds) > 0 {
				hasCLIVault = true
			}
			meta := RemoteProfileMeta{
				Name:               lp.Name,
				DisplayName:        lp.DisplayName,
				AvatarID:           lp.AvatarID,
				Note:               lp.Note,
				ExpectedIP:         lp.ExpectedIP,
				Timezone:           lp.Timezone,
				Language:           lp.Language,
				ManualPlan:         lp.ManualPlan,
				ManualRegisteredAt: lp.ManualRegisteredAt,
				ManualLocked:       lp.ManualLocked,
				Fingerprint:        lp.Fingerprint,
				HasCLICredsVault:   hasCLIVault,
				CreatedAt:          lp.CreatedAt,
				UpdatedAt:          lp.UpdatedAt,
				UpdatedByHost:      hostID,
				UpdatedByDevice:    devName,
			}
			b, err := json.MarshalIndent(meta, "", "  ")
			if err != nil {
				continue
			}
			metaPath := "profiles/" + name + "/meta.json"
			if _, err := cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, metaPath, "chore(sync): update profile "+name, append(b, '\n'), ""); err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("上传档案 %s 元数据失败: %v", name, err))
				continue
			}
			remoteByName[name] = meta
			report.ProfilesPushed = append(report.ProfilesPushed, name)
		}
	}

	// 4. Soft active-device leases (locks/<profile>.json)
	leasesByProfile := map[string]ProfileLease{}
	lockEntries, _ := cli.ListDir(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, "locks")
	for _, entry := range lockEntries {
		if entry.Type != "file" || !strings.HasSuffix(entry.Name, ".json") {
			continue
		}
		raw, _, gErr := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, entry.Path)
		if gErr != nil {
			continue
		}
		var l ProfileLease
		if json.Unmarshal(raw, &l) == nil && l.Profile != "" {
			leasesByProfile[l.Profile] = l
		}
	}
	if allowPush && envIn.ActiveProfile != "" && profile.ValidateName(envIn.ActiveProfile) == nil {
		curLease, exists := leasesByProfile[envIn.ActiveProfile]
		if opts.ClaimActive || !exists || curLease.HostID == hostID {
			now := time.Now().UTC()
			claimedAt := now
			if exists && curLease.HostID == hostID && !curLease.ClaimedAt.IsZero() {
				claimedAt = curLease.ClaimedAt
			}
			lease := ProfileLease{
				Profile:    envIn.ActiveProfile,
				HostID:     hostID,
				DeviceName: devName,
				EgressIP:   localSnap.Env.EgressIP,
				ClaimedAt:  claimedAt,
				UpdatedAt:  now,
			}
			if b, err := json.MarshalIndent(lease, "", "  "); err == nil {
				lockPath := "locks/" + envIn.ActiveProfile + ".json"
				if _, err := cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, lockPath, "chore(sync): lease "+envIn.ActiveProfile, append(b, '\n'), ""); err == nil {
					leasesByProfile[envIn.ActiveProfile] = lease
				}
			}
		}
	}

	// 5. E2EE upstream proxy vault
	if cfg != nil && cfg.CloudSync.ShouldSyncUpstreamVault() {
		if !vaultUnlocked {
			report.UpstreamSynced = "locked"
		} else {
			m.syncUpstreamVault(ctx, cli, auth, cfg, hostID, vKey, vSalt, vIter, allowPush, allowPull, dir, prevSyncAt, report)
		}
	}

	// 6. E2EE CLI credentials vault (never touches desktop Cookies or browser-profile!)
	if cfg != nil && cfg.CloudSync.ShouldSyncCLICredsVault() && vaultUnlocked {
		m.syncCLICredsVault(ctx, cli, auth, hostID, vKey, vSalt, vIter, localByName, allowPush, allowPull, dir, report)
	}

	// 7. Safe shared rules text files (optional)
	if cfg != nil && cfg.CloudSync.ShouldSyncSharedRules() {
		m.syncSharedRules(ctx, cli, auth, allowPush, allowPull, report)
	}

	profilesList := make([]RemoteProfileMeta, 0, len(remoteByName))
	for _, rm := range remoteByName {
		profilesList = append(profilesList, rm)
	}
	sort.Slice(profilesList, func(i, j int) bool { return profilesList[i].Name < profilesList[j].Name })

	leasesList := make([]ProfileLease, 0, len(leasesByProfile))
	for _, l := range leasesByProfile {
		leasesList = append(leasesList, l)
	}
	sort.Slice(leasesList, func(i, j int) bool { return leasesList[i].Profile < leasesList[j].Profile })
	report.LeasesCount = len(leasesList)
	report.FinishedAt = time.Now().UTC()

	sort.Strings(report.ProfilesPushed)
	sort.Strings(report.ProfilesPulled)
	sort.Strings(report.CLICredsPushed)
	sort.Strings(report.CLICredsPulled)
	sort.Strings(report.AppIDsApplied)

	m.mu.Lock()
	m.state = &LocalSyncState{
		LastSyncAt:    report.FinishedAt,
		LastDirection: dir,
		LastError:     "",
		HasCanary:     hasCanary,
		Devices:       devices,
		Profiles:      profilesList,
		Leases:        leasesList,
		EnvDiffs:      envDiffs,
		LastReport:    report,
	}
	_ = SaveSyncState(m.state)
	m.mu.Unlock()

	return report, nil
}

func (m *Manager) syncUpstreamVault(
	ctx context.Context,
	cli *GitHubClient,
	auth AuthState,
	cfg *config.Config,
	hostID string,
	key, salt []byte,
	iter int,
	allowPush, allowPull bool,
	dir string,
	prevSyncAt time.Time,
	report *SyncReport,
) {
	raw, sha, err := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, UpstreamVaultPath)
	var remoteEnv *VaultEnvelope
	if err == nil {
		var env VaultEnvelope
		if json.Unmarshal(raw, &env) == nil {
			remoteEnv = &env
		}
	} else if !errors.Is(err, ErrNotFound) {
		report.Warnings = append(report.Warnings, "读取上游加密金库失败: "+err.Error())
		return
	}

	localHasCreds := strings.TrimSpace(cfg.Upstream.Password) != "" || strings.TrimSpace(cfg.Upstream.Username) != ""
	localHasAddr := strings.TrimSpace(cfg.Upstream.Address) != ""
	shouldPull := false
	if remoteEnv != nil && allowPull {
		if dir == "pull" {
			shouldPull = true
		} else if !localHasCreds && strings.TrimSpace(cfg.Upstream.Address) == "127.0.0.1:7897" {
			shouldPull = true
		} else if remoteEnv.UpdatedAt.After(prevSyncAt) && remoteEnv.UpdatedByHost != hostID {
			shouldPull = true
		}
	}

	if shouldPull {
		pt, dErr := DecryptWithKey(key, UpstreamVaultPath, remoteEnv)
		if dErr != nil {
			report.Warnings = append(report.Warnings, "解密上游加密金库失败: "+dErr.Error())
			return
		}
		var payload UpstreamVaultPayload
		if json.Unmarshal(pt, &payload) != nil {
			report.Warnings = append(report.Warnings, "上游加密金库 JSON 无效")
			return
		}
		report.UpstreamConfig = &payload
		report.UpstreamSynced = "pulled"
		return
	}

	if allowPush && localHasAddr && (remoteEnv == nil || dir == "push") {
		payload := UpstreamVaultPayload{
			Upstream:       cfg.Upstream,
			ExpectedIP:     cfg.Egress.ExpectedIP,
			AllowedCountry: append([]string(nil), cfg.Egress.AllowedCountries...),
			UpdatedAt:      time.Now().UTC(),
			UpdatedByHost:  hostID,
		}
		pt, err := json.Marshal(payload)
		if err != nil {
			return
		}
		env, err := EncryptWithKey(key, salt, iter, UpstreamVaultPath, hostID, pt)
		if err != nil {
			report.Warnings = append(report.Warnings, "加密上游配置失败: "+err.Error())
			return
		}
		out, _ := json.MarshalIndent(env, "", "  ")
		if _, err := cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, UpstreamVaultPath, "chore(sync): update encrypted upstream vault", append(out, '\n'), sha); err != nil {
			report.Warnings = append(report.Warnings, "上传上游加密金库失败: "+err.Error())
			return
		}
		report.UpstreamSynced = "pushed"
		return
	}
	report.UpstreamSynced = "unchanged"
}

func (m *Manager) syncCLICredsVault(
	ctx context.Context,
	cli *GitHubClient,
	auth AuthState,
	hostID string,
	key, salt []byte,
	iter int,
	localByName map[string]*profile.Profile,
	allowPush, allowPull bool,
	dir string,
	report *SyncReport,
) {
	for name, lp := range localByName {
		if profile.ValidateName(name) != nil {
			continue
		}
		vPath := "vault/profiles/" + name + "-cli.enc.json"
		rawEnv, sha, err := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, vPath)
		var remoteEnv *VaultEnvelope
		if err == nil {
			var env VaultEnvelope
			if json.Unmarshal(rawEnv, &env) == nil {
				remoteEnv = &env
			}
		} else if !errors.Is(err, ErrNotFound) {
			report.Warnings = append(report.Warnings, fmt.Sprintf("读取 %s CLI 凭据金库失败: %v", name, err))
			continue
		}

		localCreds, localErr := profile.ExportCLICredentialsJSON(lp.CLIConfigDir)
		hasLocal := localErr == nil && len(localCreds) > 0

		if remoteEnv != nil && allowPull && (!hasLocal || dir == "pull") {
			pt, dErr := DecryptWithKey(key, vPath, remoteEnv)
			if dErr != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("解密 %s CLI 凭据失败: %v", name, dErr))
				continue
			}
			var payload CLICredsVaultPayload
			if json.Unmarshal(pt, &payload) != nil || strings.TrimSpace(payload.CredentialsJSON) == "" {
				continue
			}
			if err := profile.ImportCLICredentialsJSON(lp.CLIConfigDir, []byte(payload.CredentialsJSON)); err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("导入 %s CLI 凭据失败: %v", name, err))
				continue
			}
			report.CLICredsPulled = append(report.CLICredsPulled, name)
			continue
		}

		if hasLocal && allowPush && (remoteEnv == nil || dir == "push") {
			payload := CLICredsVaultPayload{
				Profile:         name,
				CredentialsJSON: string(localCreds),
				UpdatedAt:       time.Now().UTC(),
				UpdatedByHost:   hostID,
			}
			pt, err := json.Marshal(payload)
			if err != nil {
				continue
			}
			env, err := EncryptWithKey(key, salt, iter, vPath, hostID, pt)
			if err != nil {
				continue
			}
			out, _ := json.MarshalIndent(env, "", "  ")
			if _, err := cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, vPath, "chore(sync): update encrypted cli creds for "+name, append(out, '\n'), sha); err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("上传 %s CLI 凭据失败: %v", name, err))
				continue
			}
			report.CLICredsPushed = append(report.CLICredsPushed, name)
		}
	}
}

func isSafeRuleFileName(rel string) bool {
	lower := strings.ToLower(rel)
	for _, bad := range []string{".env", ".pem", ".key", ".p12", ".pfx", ".credentials.json", "auth.json", "cookies"} {
		if strings.HasSuffix(lower, bad) || strings.Contains(lower, "/"+bad) {
			return false
		}
	}
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".json") || strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml")
}

func (m *Manager) syncSharedRules(ctx context.Context, cli *GitHubClient, auth AuthState, allowPush, allowPull bool, report *SyncReport) {
	sharedDir := config.SharedRulesDir()
	remoteEntries, _ := cli.ListDir(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, "rules")
	remoteSet := map[string]bool{}
	if allowPull {
		for _, entry := range remoteEntries {
			if entry.Type != "file" || entry.Size > MaxRuleFileBytes || !isSafeRuleFileName(entry.Name) {
				continue
			}
			remoteSet[entry.Name] = true
			dst := filepath.Join(sharedDir, filepath.Base(entry.Name))
			if _, err := os.Stat(dst); err == nil {
				continue
			}
			raw, _, gErr := cli.GetFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, entry.Path)
			if gErr != nil || len(raw) > MaxRuleFileBytes {
				continue
			}
			if os.MkdirAll(sharedDir, 0o700) == nil && os.WriteFile(dst, raw, 0o600) == nil {
				report.RulesPulled = append(report.RulesPulled, entry.Name)
			}
		}
	}
	if allowPush {
		entries, err := os.ReadDir(sharedDir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() || e.Type()&os.ModeSymlink != 0 || !isSafeRuleFileName(e.Name()) || remoteSet[e.Name()] {
				continue
			}
			full := filepath.Join(sharedDir, e.Name())
			fi, err := os.Stat(full)
			if err != nil || fi.Size() > MaxRuleFileBytes {
				continue
			}
			raw, err := os.ReadFile(full)
			if err != nil {
				continue
			}
			rPath := "rules/" + e.Name()
			if _, err := cli.PutFile(ctx, auth.AccessToken, auth.RepoOwner, auth.RepoName, auth.Branch, rPath, "chore(sync): shared rule "+e.Name(), raw, ""); err == nil {
				report.RulesPushed = append(report.RulesPushed, e.Name())
			}
		}
	}
}

// FetchRemoteLease performs a single lightweight GET for locks/<profile>.json
// and updates the in-memory lease cache when present.
func (m *Manager) FetchRemoteLease(ctx context.Context, cfg *config.Config, profileName string) (*ProfileLease, error) {
	if err := profile.ValidateName(profileName); err != nil {
		return nil, err
	}
	a, err := m.ensureFreshAuth(ctx, cfg, false)
	if err != nil {
		return nil, err
	}
	cli := m.clientFor(cfg)
	lockPath := "locks/" + profileName + ".json"
	raw, _, err := cli.GetFile(ctx, a.AccessToken, a.RepoOwner, a.RepoName, a.Branch, lockPath)
	if err != nil && isUnauthorizedErr(err) && (a.RefreshToken != "" || a.AuthMethod == "gh_cli") {
		if fresh, ferr := m.ensureFreshAuth(ctx, cfg, true); ferr == nil && fresh != nil {
			a = fresh
			raw, _, err = cli.GetFile(ctx, a.AccessToken, a.RepoOwner, a.RepoName, a.Branch, lockPath)
		}
	}
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lease ProfileLease
	if err := json.Unmarshal(raw, &lease); err != nil || lease.Profile == "" {
		return nil, nil
	}
	m.mu.Lock()
	if m.state == nil {
		m.state = &LocalSyncState{}
	}
	replaced := false
	for i := range m.state.Leases {
		if m.state.Leases[i].Profile == profileName {
			m.state.Leases[i] = lease
			replaced = true
			break
		}
	}
	if !replaced {
		m.state.Leases = append(m.state.Leases, lease)
	}
	_ = SaveSyncState(m.state)
	m.mu.Unlock()
	return &lease, nil
}

func (m *Manager) ClaimLease(ctx context.Context, cfg *config.Config, profileName, egressIP string) (*ProfileLease, error) {
	if err := profile.ValidateName(profileName); err != nil {
		return nil, err
	}
	a, err := m.ensureFreshAuth(ctx, cfg, false)
	if err != nil {
		return nil, err
	}
	cli := m.clientFor(cfg)
	if _, err := cli.EnsurePrivateRepo(ctx, a.AccessToken, a.Login, a.RepoOwner, a.RepoName); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	lease := ProfileLease{
		Profile:    profileName,
		HostID:     EnsureHostID(),
		DeviceName: ResolveDeviceName(cfg),
		EgressIP:   strings.TrimSpace(egressIP),
		ClaimedAt:  now,
		UpdatedAt:  now,
	}
	b, err := json.MarshalIndent(lease, "", "  ")
	if err != nil {
		return nil, err
	}
	lockPath := "locks/" + profileName + ".json"
	if _, err := cli.PutFile(ctx, a.AccessToken, a.RepoOwner, a.RepoName, a.Branch, lockPath, "chore(sync): claim lease "+profileName, append(b, '\n'), ""); err != nil {
		return nil, err
	}
	m.mu.Lock()
	if m.state == nil {
		m.state = &LocalSyncState{}
	}
	replaced := false
	for i := range m.state.Leases {
		if m.state.Leases[i].Profile == profileName {
			m.state.Leases[i] = lease
			replaced = true
			break
		}
	}
	if !replaced {
		m.state.Leases = append(m.state.Leases, lease)
	}
	_ = SaveSyncState(m.state)
	m.mu.Unlock()
	return &lease, nil
}

func (m *Manager) RemoveRemoteDevice(ctx context.Context, cfg *config.Config, targetHostID string) error {
	targetHostID = strings.TrimSpace(targetHostID)
	if !isSafeToken(targetHostID) {
		return fmt.Errorf("无效的设备 ID: %q", targetHostID)
	}
	a, err := m.ensureFreshAuth(ctx, cfg, false)
	if err != nil {
		return err
	}
	cli := m.clientFor(cfg)
	if _, err := cli.EnsurePrivateRepo(ctx, a.AccessToken, a.Login, a.RepoOwner, a.RepoName); err != nil {
		return err
	}
	if err := cli.DeleteFile(ctx, a.AccessToken, a.RepoOwner, a.RepoName, a.Branch, "devices/"+targetHostID+".json", "chore(sync): remove device "+targetHostID); err != nil {
		return err
	}
	m.mu.Lock()
	if m.state != nil {
		filtered := m.state.Devices[:0]
		for _, d := range m.state.Devices {
			if d.HostID != targetHostID {
				filtered = append(filtered, d)
			}
		}
		m.state.Devices = filtered
		_ = SaveSyncState(m.state)
	}
	m.mu.Unlock()
	return nil
}
