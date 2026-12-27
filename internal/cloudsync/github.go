package cloudsync

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"path"
	"strings"
	"time"
)

const (
	DefaultGitHubAPIBase   = "https://api.github.com"
	DefaultGitHubOAuthBase = "https://github.com"
	// DefaultGitHubClientID is PeaceClaude's official GitHub OAuth App Client ID (Device Flow only; no secret required).
	// Can be overridden via config.cloud_sync.github_client_id.
	DefaultGitHubClientID = "Ov23li37WFzwv1XNhHJe"
)

type GitHubUser struct {
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Email     string `json:"email"`
}

type GitHubRepo struct {
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
	Owner         struct {
		Login string `json:"login"`
	} `json:"owner"`
}

type RepoContentEntry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"` // "file" | "dir"
	SHA         string `json:"sha"`
	Size        int64  `json:"size"`
	Content     string `json:"content"`
	Encoding    string `json:"encoding"`
	DownloadURL string `json:"download_url"`
}

type DeviceCodeResp struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Error           string `json:"error"`
	ErrorDesc       string `json:"error_description"`
}

type DeviceTokenResp struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Interval    int    `json:"interval"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

// GitHubClient talks to GitHub REST API and OAuth Device Flow endpoints.
// It prefers the configured local PeaceClaude proxy and gracefully falls back to direct dial.
type GitHubClient struct {
	APIBaseURL   string
	OAuthBaseURL string
	ProxyURL     string
	HTTPClient   *http.Client
}

func NewGitHubClient(apiBase, oauthBase, proxyURL string) *GitHubClient {
	if strings.TrimSpace(apiBase) == "" {
		apiBase = DefaultGitHubAPIBase
	}
	if strings.TrimSpace(oauthBase) == "" {
		oauthBase = DefaultGitHubOAuthBase
	}
	return &GitHubClient{
		APIBaseURL:   strings.TrimRight(apiBase, "/"),
		OAuthBaseURL: strings.TrimRight(oauthBase, "/"),
		ProxyURL:     strings.TrimSpace(proxyURL),
	}
}

func (c *GitHubClient) proxyClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if c.ProxyURL != "" {
		if pu, err := url.Parse(c.ProxyURL); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{Transport: tr, Timeout: 20 * time.Second}
}

func (c *GitHubClient) directClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	return &http.Client{Transport: tr, Timeout: 20 * time.Second}
}

func (c *GitHubClient) do(reqBuilder func() (*http.Request, error)) (*http.Response, error) {
	req, err := reqBuilder()
	if err != nil {
		return nil, err
	}
	resp, err := c.proxyClient().Do(req)
	if err == nil || c.HTTPClient != nil || c.ProxyURL == "" {
		return resp, err
	}
	// Proxy unreachable (e.g. gate initializing or loopback proxy down): fall back to direct HTTPS.
	req2, err2 := reqBuilder()
	if err2 != nil {
		return nil, err
	}
	return c.directClient().Do(req2)
}

func sanitizeRepoPath(rel string) (string, error) {
	clean := path.Clean(strings.TrimPrefix(strings.TrimSpace(rel), "/"))
	if clean == "." || clean == "" || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") || clean == ".." {
		return "", fmt.Errorf("invalid repository path %q", rel)
	}
	return clean, nil
}

func encodeRepoPath(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// StartDeviceFlow initiates GitHub OAuth Device Flow.
func (c *GitHubClient) StartDeviceFlow(ctx context.Context, clientID string) (*DeviceCodeResp, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return nil, errors.New("未配置 GitHub OAuth App Client ID（请在设置中填写，或改用「导入本机 gh CLI」/ PAT 直连）")
	}
	form := url.Values{
		"client_id": {clientID},
		"scope":     {"repo read:user"},
	}.Encode()
	resp, err := c.do(func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.OAuthBaseURL+"/login/device/code", strings.NewReader(form))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", "PeaceClaude-Sync")
		return req, nil
	})
	if err != nil {
		return nil, fmt.Errorf("发起 GitHub 设备授权失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out DeviceCodeResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析 GitHub 授权响应失败 (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode >= 400 || out.Error != "" {
		msg := out.ErrorDesc
		if msg == "" {
			msg = out.Error
		}
		return nil, fmt.Errorf("GitHub 设备授权错误: %s", msg)
	}
	if out.Interval <= 0 {
		out.Interval = 5
	}
	if out.ExpiresIn <= 0 {
		out.ExpiresIn = 900
	}
	return &out, nil
}

// PollDeviceFlow polls GitHub once for device authorization completion.
func (c *GitHubClient) PollDeviceFlow(ctx context.Context, clientID, deviceCode string) (*DeviceTokenResp, error) {
	form := url.Values{
		"client_id":   {strings.TrimSpace(clientID)},
		"device_code": {strings.TrimSpace(deviceCode)},
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
	}.Encode()
	resp, err := c.do(func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.OAuthBaseURL+"/login/oauth/access_token", strings.NewReader(form))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", "PeaceClaude-Sync")
		return req, nil
	})
	if err != nil {
		return nil, fmt.Errorf("轮询 GitHub 授权失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out DeviceTokenResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析 GitHub 令牌响应失败 (HTTP %d)", resp.StatusCode)
	}
	return &out, nil
}

// ImportGHCLIToken extracts the active token from `gh auth token` without printing it.
func ImportGHCLIToken(ctx context.Context) (string, error) {
	bin, err := exec.LookPath("gh")
	if err != nil {
		return "", errors.New("未检测到本机 gh CLI，请先安装并执行 gh auth login，或改用 PAT 直连")
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "auth", "token").Output()
	if err != nil {
		return "", errors.New("gh auth token 读取失败，请先执行 gh auth login 登录 GitHub")
	}
	tok := strings.TrimSpace(string(out))
	if tok == "" {
		return "", errors.New("gh auth token 返回为空")
	}
	return tok, nil
}

func HasGHCLI() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

func (c *GitHubClient) apiRequest(ctx context.Context, token, method, apiPath string, payload any) (int, []byte, error) {
	var rawBody []byte
	if payload != nil {
		var err error
		rawBody, err = json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
	}
	resp, err := c.do(func() (*http.Request, error) {
		var r io.Reader
		if len(rawBody) > 0 {
			r = bytes.NewReader(rawBody)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.APIBaseURL+apiPath, r)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		req.Header.Set("User-Agent", "PeaceClaude-Sync")
		if strings.TrimSpace(token) != "" {
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
		}
		if len(rawBody) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}
		return req, nil
	})
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	return resp.StatusCode, body, err
}

func githubErrMsg(status int, body []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &e) == nil && strings.TrimSpace(e.Message) != "" {
		return fmt.Sprintf("GitHub API HTTP %d: %s", status, e.Message)
	}
	return fmt.Sprintf("GitHub API HTTP %d", status)
}

func (c *GitHubClient) GetViewer(ctx context.Context, token string) (*GitHubUser, error) {
	status, body, err := c.apiRequest(ctx, token, http.MethodGet, "/user", nil)
	if err != nil {
		return nil, fmt.Errorf("连接 GitHub API 失败: %w", err)
	}
	if status == http.StatusUnauthorized {
		return nil, errors.New("GitHub Token 无效或已过期（HTTP 401）")
	}
	if status >= 400 {
		return nil, errors.New(githubErrMsg(status, body))
	}
	var u GitHubUser
	if err := json.Unmarshal(body, &u); err != nil {
		return nil, err
	}
	if strings.TrimSpace(u.Login) == "" {
		return nil, errors.New("GitHub 用户信息返回为空")
	}
	return &u, nil
}

// EnsurePrivateRepo guarantees the target repository exists and is strictly PRIVATE.
// It hard-refuses any public repository to protect user metadata and E2EE envelopes.
func (c *GitHubClient) EnsurePrivateRepo(ctx context.Context, token, viewerLogin, owner, repoName string) (*GitHubRepo, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		owner = strings.TrimSpace(viewerLogin)
	}
	repoName = strings.TrimSpace(repoName)
	if !isSafeToken(owner) || !isSafeToken(repoName) {
		return nil, fmt.Errorf("无效的仓库名 %q/%q", owner, repoName)
	}
	getPath := fmt.Sprintf("/repos/%s/%s", url.PathEscape(owner), url.PathEscape(repoName))
	status, body, err := c.apiRequest(ctx, token, http.MethodGet, getPath, nil)
	if err != nil {
		return nil, fmt.Errorf("查询仓库失败: %w", err)
	}
	if status == http.StatusOK {
		var r GitHubRepo
		if err := json.Unmarshal(body, &r); err != nil {
			return nil, err
		}
		if !r.Private {
			return nil, fmt.Errorf("安全拒绝：仓库 %s/%s 为公开仓库（public），PeaceClaude 仅允许同步到私有仓库（private）", owner, repoName)
		}
		return &r, nil
	}
	if status != http.StatusNotFound {
		return nil, errors.New(githubErrMsg(status, body))
	}
	if !strings.EqualFold(owner, viewerLogin) {
		return nil, fmt.Errorf("仓库 %s/%s 不存在，且无法在他人/组织 %q 下自动创建", owner, repoName, owner)
	}
	createBody := map[string]any{
		"name":        repoName,
		"description": "PeaceClaude encrypted multi-device sync store (private)",
		"private":     true,
		"auto_init":   true,
	}
	cStatus, cBody, err := c.apiRequest(ctx, token, http.MethodPost, "/user/repos", createBody)
	if err != nil {
		return nil, fmt.Errorf("创建私有仓库失败: %w", err)
	}
	if cStatus != http.StatusCreated && cStatus != http.StatusOK {
		return nil, errors.New(githubErrMsg(cStatus, cBody))
	}
	var created GitHubRepo
	if err := json.Unmarshal(cBody, &created); err != nil {
		return nil, err
	}
	if !created.Private {
		return nil, fmt.Errorf("安全拒绝：新创建的仓库 %s/%s 未能确认为私有", owner, repoName)
	}
	return &created, nil
}

// GetFile reads a file from the repo. Returns (nil, "", ErrNotFound) when missing.
func (c *GitHubClient) GetFile(ctx context.Context, token, owner, repo, branch, filePath string) ([]byte, string, error) {
	clean, err := sanitizeRepoPath(filePath)
	if err != nil {
		return nil, "", err
	}
	apiPath := fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s",
		url.PathEscape(owner), url.PathEscape(repo), encodeRepoPath(clean), url.QueryEscape(branch))
	status, body, err := c.apiRequest(ctx, token, http.MethodGet, apiPath, nil)
	if err != nil {
		return nil, "", err
	}
	if status == http.StatusNotFound {
		return nil, "", ErrNotFound
	}
	if status >= 400 {
		return nil, "", errors.New(githubErrMsg(status, body))
	}
	var entry RepoContentEntry
	if err := json.Unmarshal(body, &entry); err != nil {
		return nil, "", err
	}
	if entry.Type != "" && entry.Type != "file" {
		return nil, "", fmt.Errorf("expected file at %q, got %q", clean, entry.Type)
	}
	if strings.EqualFold(entry.Encoding, "base64") || entry.Content != "" {
		stripped := strings.ReplaceAll(strings.ReplaceAll(entry.Content, "\n", ""), "\r", "")
		dec, err := base64.StdEncoding.DecodeString(stripped)
		if err != nil {
			return nil, "", fmt.Errorf("decode base64 for %q: %w", clean, err)
		}
		return dec, entry.SHA, nil
	}
	return []byte{}, entry.SHA, nil
}

// PutFile writes or updates a file in the repo, automatically retrying once on 409 SHA conflict.
func (c *GitHubClient) PutFile(ctx context.Context, token, owner, repo, branch, filePath, message string, data []byte, sha string) (string, error) {
	clean, err := sanitizeRepoPath(filePath)
	if err != nil {
		return "", err
	}
	apiPath := fmt.Sprintf("/repos/%s/%s/contents/%s",
		url.PathEscape(owner), url.PathEscape(repo), encodeRepoPath(clean))
	b64 := base64.StdEncoding.EncodeToString(data)

	for attempt := 0; attempt < 2; attempt++ {
		if sha == "" && attempt == 0 {
			if _, existingSHA, gErr := c.GetFile(ctx, token, owner, repo, branch, clean); gErr == nil {
				sha = existingSHA
			}
		}
		reqBody := map[string]any{
			"message": message,
			"content": b64,
			"branch":  branch,
		}
		if sha != "" {
			reqBody["sha"] = sha
		}
		status, body, err := c.apiRequest(ctx, token, http.MethodPut, apiPath, reqBody)
		if err != nil {
			return "", err
		}
		if status == http.StatusConflict && attempt == 0 {
			_, latestSHA, gErr := c.GetFile(ctx, token, owner, repo, branch, clean)
			if gErr == nil {
				sha = latestSHA
				continue
			}
		}
		if status >= 400 {
			return "", errors.New(githubErrMsg(status, body))
		}
		var out struct {
			Content struct {
				SHA string `json:"sha"`
			} `json:"content"`
		}
		_ = json.Unmarshal(body, &out)
		return out.Content.SHA, nil
	}
	return "", errors.New("写入 GitHub 仓库冲突，重试仍失败")
}

func (c *GitHubClient) DeleteFile(ctx context.Context, token, owner, repo, branch, filePath, message string) error {
	clean, err := sanitizeRepoPath(filePath)
	if err != nil {
		return err
	}
	_, sha, err := c.GetFile(ctx, token, owner, repo, branch, clean)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	apiPath := fmt.Sprintf("/repos/%s/%s/contents/%s",
		url.PathEscape(owner), url.PathEscape(repo), encodeRepoPath(clean))
	reqBody := map[string]any{
		"message": message,
		"sha":     sha,
		"branch":  branch,
	}
	status, body, err := c.apiRequest(ctx, token, http.MethodDelete, apiPath, reqBody)
	if err != nil {
		return err
	}
	if status >= 400 && status != http.StatusNotFound {
		return errors.New(githubErrMsg(status, body))
	}
	return nil
}

func (c *GitHubClient) ListDir(ctx context.Context, token, owner, repo, branch, dirPath string) ([]RepoContentEntry, error) {
	clean, err := sanitizeRepoPath(dirPath)
	if err != nil {
		return nil, err
	}
	apiPath := fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s",
		url.PathEscape(owner), url.PathEscape(repo), encodeRepoPath(clean), url.QueryEscape(branch))
	status, body, err := c.apiRequest(ctx, token, http.MethodGet, apiPath, nil)
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, nil
	}
	if status >= 400 {
		return nil, errors.New(githubErrMsg(status, body))
	}
	var entries []RepoContentEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

var ErrNotFound = errors.New("repository file not found")
