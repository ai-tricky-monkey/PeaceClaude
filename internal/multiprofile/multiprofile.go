// Package multiprofile manages per-product isolated configuration profiles across
// Claude, GPT·Codex, Antigravity, Gemini CLI, and Cursor (native readonly view).
package multiprofile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

const metaFileName = ".peacegate-profile.json"

var productOrder = []string{"claude", "antigravity", "codex", "gemini", "cursor"}

// ProductSpec describes a supported AI product's profile isolation capability and filesystem layout.
type ProductSpec struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	PackID               string `json:"pack_id"`
	CLIToolID            string `json:"cli_tool_id,omitempty"`
	SupportsMultiProfile bool   `json:"supports_multi_profile"`
	IsolationMode        string `json:"isolation_mode"` // env_dir | env_home_parent | isolated_home | native_only
	EnvVarName           string `json:"env_var_name,omitempty"`
	NativeDir            string `json:"native_dir"`
	ProfilesRoot         string `json:"profiles_root,omitempty"`
	IsolationNote        string `json:"isolation_note"`
	LaunchHint           string `json:"launch_hint"`
}

// ProductProfile represents one profile entry (either native "default" or an isolated profile).
type ProductProfile struct {
	Product       string    `json:"product"`
	Name          string    `json:"name"`
	DisplayName   string    `json:"display_name"`
	Note          string    `json:"note,omitempty"`
	IsDefault     bool      `json:"is_default"`
	IsIsolated    bool      `json:"is_isolated"`
	Active        bool      `json:"active"`
	Path          string    `json:"path"`
	RootDir       string    `json:"root_dir"`
	DesktopDir    string    `json:"desktop_dir,omitempty"`
	EnvVar        string    `json:"env_var,omitempty"`
	EnvValue      string    `json:"env_value,omitempty"`
	AuthDetected  bool                `json:"auth_detected"`
	AuthHint      string              `json:"auth_hint"`
	Account       *ProductAccountInfo `json:"account,omitempty"`
	CreatedAt     time.Time           `json:"created_at,omitempty"`
	LaunchCommand string              `json:"launch_command"`
}

type isolatedMeta struct {
	DisplayName string    `json:"display_name,omitempty"`
	Note        string    `json:"note,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

// ProductOrder returns the stable ordered list of AI product IDs.
func ProductOrder() []string {
	return append([]string(nil), productOrder...)
}

// ParseProduct normalizes aliases into a canonical product ID.
func ParseProduct(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))) {
	case "claude", "claude-code", "anthropic":
		return "claude", true
	case "codex", "openai", "gpt", "openai-codex":
		return "codex", true
	case "gemini", "gemini-cli", "google-gemini":
		return "gemini", true
	case "antigravity", "agy":
		return "antigravity", true
	case "cursor":
		return "cursor", true
	default:
		return "", false
	}
}

func resolveHomeDir(homeDir string) string {
	if strings.TrimSpace(homeDir) != "" {
		return filepath.Clean(homeDir)
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Clean(h)
}

// Spec returns the ProductSpec for product if valid.
func Spec(homeDir, product string) (ProductSpec, bool) {
	id, ok := ParseProduct(product)
	if !ok {
		return ProductSpec{}, false
	}
	for _, s := range Catalog(homeDir) {
		if s.ID == id {
			return s, true
		}
	}
	return ProductSpec{}, false
}

// Catalog returns specs for all managed AI products in display order.
func Catalog(homeDir string) []ProductSpec {
	home := resolveHomeDir(homeDir)
	prodRoot := config.ProductProfilesDir()
	return []ProductSpec{
		{
			ID:                   "claude",
			Name:                 "Claude",
			PackID:               "claude",
			CLIToolID:            "claude",
			SupportsMultiProfile: true,
			IsolationMode:        "env_dir",
			EnvVarName:           "CLAUDE_CONFIG_DIR",
			NativeDir:            filepath.Join(home, ".claude"),
			ProfilesRoot:         config.ProfilesDir(),
			IsolationNote:        "独立 CLAUDE_CONFIG_DIR、独立 Desktop --user-data-dir、独立隔离浏览器与独立设备指纹（绝不复用宿主机 ~/.claude）",
			LaunchHint:           "peaceclaude cli [--profile <name>] / peaceclaude app",
		},
		{
			ID:                   "antigravity",
			Name:                 "Antigravity",
			PackID:               "antigravity",
			SupportsMultiProfile: true,
			IsolationMode:        "isolated_home",
			EnvVarName:           "HOME",
			NativeDir:            filepath.Join(home, ".gemini", "antigravity"),
			ProfilesRoot:         filepath.Join(prodRoot, "antigravity"),
			IsolationNote:        "default 直接复用本机 ~/.gemini/antigravity（不干扰正在运行的当前会话）；隔离档案通过独立 HOME 沙盒隔离会话与登录态",
			LaunchHint:           "peaceclaude run antigravity [--profile <name>]",
		},
		{
			ID:                   "codex",
			Name:                 "GPT · Codex",
			PackID:               "openai",
			CLIToolID:            "codex",
			SupportsMultiProfile: true,
			IsolationMode:        "env_dir",
			EnvVarName:           "CODEX_HOME",
			NativeDir:            filepath.Join(home, ".codex"),
			ProfilesRoot:         filepath.Join(prodRoot, "codex"),
			IsolationNote:        "原生支持 CODEX_HOME 环境变量；每个隔离档案拥有独立的 auth.json、历史会话与静态 IP 代理启动环境",
			LaunchHint:           "peaceclaude run codex [--profile <name>]",
		},
		{
			ID:                   "gemini",
			Name:                 "Gemini CLI",
			PackID:               "gemini",
			CLIToolID:            "gemini",
			SupportsMultiProfile: true,
			IsolationMode:        "env_home_parent",
			EnvVarName:           "GEMINI_CLI_HOME",
			NativeDir:            filepath.Join(home, ".gemini"),
			ProfilesRoot:         filepath.Join(prodRoot, "gemini"),
			IsolationNote:        "原生支持 GEMINI_CLI_HOME 父目录隔离（自动在档案根目录下读写 .gemini/oauth_creds.json 与配置），互不覆盖",
			LaunchHint:           "peaceclaude run gemini [--profile <name>]",
		},
		{
			ID:                   "cursor",
			Name:                 "Cursor",
			PackID:               "cursor",
			SupportsMultiProfile: false,
			IsolationMode:        "native_only",
			NativeDir:            filepath.Join(home, ".cursor"),
			IsolationNote:        "Cursor IDE / Agent 请求经 PeaceClaude 静态 IP 域包与工作台代理环境护航，当前保留本机原生配置目录",
			LaunchHint:           "在「AI 工作台一键接入」或系统 PAC 中启用 Cursor 域包护航",
		},
	}
}

// ActiveProfileName returns the active profile name for the given product.
func ActiveProfileName(cfg *config.Config, product string) string {
	id, ok := ParseProduct(product)
	if !ok {
		return "default"
	}
	if id == "claude" {
		if cfg != nil && strings.TrimSpace(cfg.ActiveProfile) != "" {
			return strings.TrimSpace(cfg.ActiveProfile)
		}
		return "default"
	}
	if id == "cursor" {
		return "default"
	}
	if cfg != nil && len(cfg.ActiveProductProfiles) > 0 {
		if v := strings.TrimSpace(cfg.ActiveProductProfiles[id]); v != "" {
			return v
		}
	}
	return "default"
}

func isNonEmptyFile(p string, minSize int64) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && fi.Size() >= minSize
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

func readIsolatedMeta(dir string) isolatedMeta {
	raw, err := os.ReadFile(filepath.Join(dir, metaFileName))
	if err != nil {
		return isolatedMeta{}
	}
	var m isolatedMeta
	_ = json.Unmarshal(raw, &m)
	return m
}

func writeIsolatedMeta(dir string, m isolatedMeta) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, metaFileName), append(raw, '\n'), 0o600)
}

func detectProductAuth(product, rootDir, activeDir string) (bool, string) {
	acct := InspectProductAccount(product, rootDir, activeDir)
	authOK, hint := detectProductAuthWithAccount(product, rootDir, activeDir, acct)
	return authOK, hint
}

func detectProductAuthWithAccount(product, rootDir, activeDir string, acct *ProductAccountInfo) (bool, string) {
	switch product {
	case "codex":
		if acct != nil && (acct.Email != "" || acct.DisplayName != "" || acct.Plan != "" || acct.AuthMethod != "") {
			return true, "已读取本地登录账号（" + firstNonEmpty(acct.Source, "auth.json") + "）"
		}
		if isNonEmptyFile(filepath.Join(activeDir, "auth.json"), 4) {
			return true, "检测到 auth.json 登录凭据"
		}
		return false, "尚未登录（可运行 `peaceclaude run codex -- login`）"
	case "gemini":
		if acct != nil && acct.Email != "" {
			return true, "已登录 Gemini Google 账号"
		}
		if acct != nil && acct.AuthMethod != "" {
			return true, "已配置 " + acct.AuthMethod + " 认证模式"
		}
		if isNonEmptyFile(filepath.Join(activeDir, "oauth_creds.json"), 4) {
			return true, "检测到 Gemini OAuth / 账号凭据"
		}
		return false, "尚未登录（首次运行 `peaceclaude run gemini` 按提示登录）"
	case "antigravity":
		if acct != nil && (acct.Email != "" || acct.DisplayName != "") {
			return true, "已读取本地登录账号（" + firstNonEmpty(acct.Source, "state.vscdb") + "）"
		}
		if isNonEmptyFile(filepath.Join(activeDir, "antigravity_state.pbtxt"), 1) ||
			isNonEmptyFile(filepath.Join(activeDir, "agyhub_summaries_proto.pb"), 1) ||
			isNonEmptyFile(filepath.Join(rootDir, ".gemini", "antigravity-cli", "auth.json"), 4) {
			return true, "检测到 Antigravity 本地会话与状态"
		}
		return false, "尚未初始化 Antigravity 状态（运行 `peaceclaude run antigravity` 初始化）"
	case "cursor":
		if acct != nil && (acct.Email != "" || acct.DisplayName != "" || acct.Plan != "") {
			return true, "已读取本地登录账号（" + firstNonEmpty(acct.Source, "state.vscdb") + "）"
		}
		home := filepath.Dir(activeDir)
		appSup := filepath.Join(home, "Library", "Application Support", "Cursor")
		if isNonEmptyFile(filepath.Join(activeDir, "cli-config.json"), 4) ||
			isNonEmptyFile(filepath.Join(appSup, "User", "globalStorage", "state.vscdb"), 1) {
			return true, "检测到本机 Cursor 原生配置目录"
		}
		return false, "未检测到本机 Cursor 数据目录"
	default:
		return false, ""
	}
}

func launchCommandFor(product, name string, active bool) string {
	switch product {
	case "claude":
		if active {
			return "peaceclaude cli"
		}
		return "peaceclaude cli --profile " + name
	case "cursor":
		return "在工作台或 PAC 中启用 Cursor 静态出口护航"
	default:
		if active || name == "" {
			return fmt.Sprintf("peaceclaude run %s", product)
		}
		return fmt.Sprintf("peaceclaude run %s --profile %s", product, name)
	}
}

func buildIsolatedProductProfile(spec ProductSpec, name, activeName string) ProductProfile {
	profRoot := filepath.Join(spec.ProfilesRoot, name)
	activePath := profRoot
	switch spec.ID {
	case "gemini":
		activePath = filepath.Join(profRoot, ".gemini")
	case "antigravity":
		activePath = filepath.Join(profRoot, ".gemini", "antigravity")
	}
	meta := readIsolatedMeta(profRoot)
	disp := firstNonEmpty(meta.DisplayName, name)
	acct := InspectProductAccount(spec.ID, profRoot, activePath)
	authOK, authHint := detectProductAuthWithAccount(spec.ID, profRoot, activePath, acct)
	active := (name == activeName)
	return ProductProfile{
		Product:       spec.ID,
		Name:          name,
		DisplayName:   disp,
		Note:          meta.Note,
		IsDefault:     false,
		IsIsolated:    true,
		Active:        active,
		Path:          activePath,
		RootDir:       profRoot,
		EnvVar:        spec.EnvVarName,
		EnvValue:      profRoot,
		AuthDetected:  authOK,
		AuthHint:      authHint,
		Account:       acct,
		CreatedAt:     meta.CreatedAt,
		LaunchCommand: launchCommandFor(spec.ID, name, active),
	}
}

// List returns all profiles for the specified product.
func List(cfg *config.Config, homeDir, product string) ([]ProductProfile, error) {
	spec, ok := Spec(homeDir, product)
	if !ok {
		return nil, fmt.Errorf("未知产品 %q", product)
	}
	home := resolveHomeDir(homeDir)

	if spec.ID == "claude" {
		if cfg == nil {
			cfg = config.Default()
		}
		list, err := profile.List(cfg)
		if err != nil {
			return nil, err
		}
		out := make([]ProductProfile, 0, len(list))
		for _, p := range list {
			authHint := "CLI 凭据尚未登录（可执行 `peaceclaude cli"
			if !p.Active {
				authHint += " --profile " + p.Name
			}
			authHint += " auth login`）"
			if p.HasCLICreds {
				authHint = "当前档案 CLI 登录态已就绪"
			} else if p.HasDesktopAuth {
				authHint = "Desktop 已登录；CLI 尚未独立登录（" + launchCommandFor("claude", p.Name, p.Active) + " auth login）"
			}
			out = append(out, ProductProfile{
				Product:       "claude",
				Name:          p.Name,
				DisplayName:   firstNonEmpty(p.DisplayName, p.Name),
				Note:          p.Note,
				IsDefault:     false,
				IsIsolated:    true,
				Active:        p.Active,
				Path:          p.CLIConfigDir,
				RootDir:       p.Dir,
				DesktopDir:    p.DesktopDir,
				EnvVar:        "CLAUDE_CONFIG_DIR",
				EnvValue:      p.CLIConfigDir,
				AuthDetected:  p.HasCLICreds,
				AuthHint:      authHint,
				CreatedAt:     p.CreatedAt,
				LaunchCommand: launchCommandFor("claude", p.Name, p.Active),
			})
		}
		return out, nil
	}

	if spec.ID == "cursor" {
		acct := InspectProductAccount("cursor", home, spec.NativeDir)
		authOK, authHint := detectProductAuthWithAccount("cursor", home, spec.NativeDir, acct)
		return []ProductProfile{{
			Product:       "cursor",
			Name:          "default",
			DisplayName:   "本机原生目录",
			Note:          "与本机 Cursor 应用共享同一配置目录，经 PeaceClaude 域包走静态出口",
			IsDefault:     true,
			IsIsolated:    false,
			Active:        true,
			Path:          spec.NativeDir,
			RootDir:       spec.NativeDir,
			AuthDetected:  authOK,
			AuthHint:      authHint,
			Account:       acct,
			LaunchCommand: launchCommandFor("cursor", "default", true),
		}}, nil
	}

	activeName := ActiveProfileName(cfg, spec.ID)
	defRoot := home
	if spec.ID == "codex" {
		defRoot = spec.NativeDir
	}
	defAcct := InspectProductAccount(spec.ID, defRoot, spec.NativeDir)
	defAuthOK, defAuthHint := detectProductAuthWithAccount(spec.ID, defRoot, spec.NativeDir, defAcct)
	defActive := (activeName == "default")
	if !defActive {
		// Check whether selected custom profile still exists on disk; if not, highlight default cleanly.
		targetDir := filepath.Join(spec.ProfilesRoot, activeName)
		if fi, err := os.Stat(targetDir); err != nil || !fi.IsDir() {
			defActive = true
			activeName = "default"
		}
	}

	out := []ProductProfile{{
		Product:       spec.ID,
		Name:          "default",
		DisplayName:   "原生默认目录",
		Note:          "直接使用本机原有配置目录（推荐用于主账号或保留正在运行的会话）",
		IsDefault:     true,
		IsIsolated:    false,
		Active:        defActive,
		Path:          spec.NativeDir,
		RootDir:       defRoot,
		AuthDetected:  defAuthOK,
		AuthHint:      defAuthHint,
		Account:       defAcct,
		LaunchCommand: launchCommandFor(spec.ID, "default", defActive),
	}}

	entries, err := os.ReadDir(spec.ProfilesRoot)
	if err == nil {
		var isolated []ProductProfile
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			n := e.Name()
			if strings.EqualFold(n, "default") || profile.ValidateName(n) != nil {
				continue
			}
			isolated = append(isolated, buildIsolatedProductProfile(spec, n, activeName))
		}
		sort.Slice(isolated, func(i, j int) bool {
			if isolated[i].Active != isolated[j].Active {
				return isolated[i].Active
			}
			return isolated[i].Name < isolated[j].Name
		})
		out = append(out, isolated...)
	}
	return out, nil
}

// Create creates or updates an isolated profile for product.
func Create(cfg *config.Config, homeDir, product, name, displayName, note string) (*ProductProfile, error) {
	spec, ok := Spec(homeDir, product)
	if !ok {
		return nil, fmt.Errorf("未知产品 %q", product)
	}
	if !spec.SupportsMultiProfile {
		return nil, fmt.Errorf("%s 当前仅支持保留本机原生配置目录", spec.Name)
	}
	name = strings.TrimSpace(name)
	if err := profile.ValidateName(name); err != nil {
		return nil, err
	}

	if spec.ID == "claude" {
		if cfg == nil {
			cfg = config.Default()
		}
		if _, err := profile.Ensure(cfg, name, strings.TrimSpace(note)); err != nil {
			return nil, err
		}
		if strings.TrimSpace(displayName) != "" {
			dn := strings.TrimSpace(displayName)
			if _, err := profile.UpdateMeta(cfg, name, profile.MetaPatch{DisplayName: &dn}); err != nil {
				return nil, err
			}
		}
		list, err := List(cfg, homeDir, "claude")
		if err != nil {
			return nil, err
		}
		for i := range list {
			if list[i].Name == name {
				cp := list[i]
				return &cp, nil
			}
		}
		return nil, fmt.Errorf("未找到刚创建的 Claude 档案 %q", name)
	}

	if strings.EqualFold(name, "default") {
		return nil, errors.New(`"default" 为保留的原生默认目录名称，请使用其他名称（例如 work、personal-2）`)
	}
	if err := config.EnsureDirs(); err != nil {
		return nil, err
	}
	profDir := filepath.Join(spec.ProfilesRoot, name)
	rel, rerr := filepath.Rel(spec.ProfilesRoot, profDir)
	if rerr != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || strings.ContainsRune(rel, filepath.Separator) {
		return nil, fmt.Errorf("非法档案目录名 %q", name)
	}
	if err := os.MkdirAll(profDir, 0o700); err != nil {
		return nil, err
	}
	_ = os.Chmod(profDir, 0o700)

	switch spec.ID {
	case "gemini":
		sub := filepath.Join(profDir, ".gemini")
		if err := os.MkdirAll(sub, 0o700); err != nil {
			return nil, err
		}
		_ = os.Chmod(sub, 0o700)
	case "antigravity":
		for _, sub := range []string{
			filepath.Join(profDir, ".gemini"),
			filepath.Join(profDir, ".gemini", "antigravity"),
			filepath.Join(profDir, ".gemini", "antigravity-cli"),
		} {
			if err := os.MkdirAll(sub, 0o700); err != nil {
				return nil, err
			}
			_ = os.Chmod(sub, 0o700)
		}
	}

	meta := readIsolatedMeta(profDir)
	if meta.CreatedAt.IsZero() {
		meta.CreatedAt = time.Now().UTC()
	}
	if dn := strings.TrimSpace(displayName); dn != "" {
		meta.DisplayName = dn
	}
	if n := strings.TrimSpace(note); n != "" {
		meta.Note = n
	}
	if err := writeIsolatedMeta(profDir, meta); err != nil {
		return nil, err
	}
	p := buildIsolatedProductProfile(spec, name, ActiveProfileName(cfg, spec.ID))
	return &p, nil
}

// Use switches the active profile in cfg (caller persists cfg to disk).
func Use(cfg *config.Config, homeDir, product, name string) (*ProductProfile, error) {
	if cfg == nil {
		return nil, errors.New("config is nil")
	}
	spec, ok := Spec(homeDir, product)
	if !ok {
		return nil, fmt.Errorf("未知产品 %q", product)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("profile name required")
	}
	if spec.ID == "cursor" {
		if !strings.EqualFold(name, "default") {
			return nil, errors.New("Cursor 仅支持使用原生 default 目录")
		}
		list, err := List(cfg, homeDir, "cursor")
		if err != nil {
			return nil, err
		}
		return &list[0], nil
	}
	if spec.ID == "claude" {
		if err := profile.ValidateName(name); err != nil {
			return nil, err
		}
		if _, err := profile.Load(cfg, name); err != nil {
			return nil, fmt.Errorf("Claude 隔离档案 %q 不存在: %w", name, err)
		}
		cfg.ActiveProfile = name
		list, err := List(cfg, homeDir, "claude")
		if err != nil {
			return nil, err
		}
		for i := range list {
			if list[i].Name == name {
				cp := list[i]
				return &cp, nil
			}
		}
		return nil, fmt.Errorf("未找到 Claude 档案 %q", name)
	}

	list, err := List(cfg, homeDir, spec.ID)
	if err != nil {
		return nil, err
	}
	var matched *ProductProfile
	for i := range list {
		if strings.EqualFold(list[i].Name, name) {
			cp := list[i]
			matched = &cp
			break
		}
	}
	if matched == nil {
		return nil, fmt.Errorf("%s 隔离档案 %q 不存在", spec.Name, name)
	}
	if matched.IsDefault {
		delete(cfg.ActiveProductProfiles, spec.ID)
	} else {
		if cfg.ActiveProductProfiles == nil {
			cfg.ActiveProductProfiles = map[string]string{}
		}
		cfg.ActiveProductProfiles[spec.ID] = matched.Name
	}
	matched.Active = true
	matched.LaunchCommand = launchCommandFor(spec.ID, matched.Name, true)
	return matched, nil
}

// Delete removes an isolated profile directory (never removes "default" or active profiles).
func Delete(cfg *config.Config, homeDir, product, name string) error {
	spec, ok := Spec(homeDir, product)
	if !ok {
		return fmt.Errorf("未知产品 %q", product)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("profile name required")
	}
	if spec.ID == "claude" {
		if cfg != nil && cfg.ActiveProfile == name {
			return errors.New("不能直接删除当前使用中的 Claude 档案，请先切换到其他档案")
		}
		return profile.Delete(cfg, name)
	}
	if !spec.SupportsMultiProfile {
		return fmt.Errorf("%s 不支持删除原生档案", spec.Name)
	}
	if strings.EqualFold(name, "default") {
		return errors.New("不能删除原生 default 目录")
	}
	if err := profile.ValidateName(name); err != nil {
		return err
	}
	if ActiveProfileName(cfg, spec.ID) == name {
		return fmt.Errorf("不能删除当前使用中的 %s 档案 %q，请先切回 default 或其他档案", spec.Name, name)
	}
	targetDir := filepath.Join(spec.ProfilesRoot, name)
	rel, err := filepath.Rel(spec.ProfilesRoot, targetDir)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || strings.ContainsRune(rel, filepath.Separator) {
		return fmt.Errorf("非法档案目录路径 %q", name)
	}
	if fi, err := os.Stat(targetDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("%s 隔离档案 %q 不存在", spec.Name, name)
	}
	return os.RemoveAll(targetDir)
}

// ActiveIsolationEnv returns the resolved ProductProfile and isolation env overrides for launching product CLI.
func ActiveIsolationEnv(cfg *config.Config, homeDir, product, profileOverride string) (ProductProfile, map[string]string, error) {
	spec, ok := Spec(homeDir, product)
	if !ok {
		return ProductProfile{}, nil, fmt.Errorf("未知产品 %q", product)
	}
	target := strings.TrimSpace(profileOverride)
	if target == "" {
		target = ActiveProfileName(cfg, spec.ID)
	}
	list, err := List(cfg, homeDir, spec.ID)
	if err != nil {
		return ProductProfile{}, nil, err
	}
	for _, p := range list {
		if strings.EqualFold(p.Name, target) {
			env := map[string]string{}
			if p.IsIsolated && p.EnvVar != "" && p.EnvValue != "" {
				env[p.EnvVar] = p.EnvValue
			}
			return p, env, nil
		}
	}
	return ProductProfile{}, nil, fmt.Errorf("%s 档案 %q 不存在（可先运行 `peaceclaude product-profile %s create %s`）", spec.Name, target, spec.ID, target)
}

func isWithinDir(root, target string) bool {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(target) == "" {
		return false
	}
	cleanRoot := filepath.Clean(root)
	cleanTarget := filepath.Clean(target)
	if !filepath.IsAbs(cleanRoot) || !filepath.IsAbs(cleanTarget) {
		return false
	}
	rel, err := filepath.Rel(cleanRoot, cleanTarget)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// IsAllowedOpenPath strictly allows opening only known product directories, PeaceGate profiles,
// or backups in Finder. Arbitrary filesystem paths are rejected.
func IsAllowedOpenPath(cfg *config.Config, homeDir, targetPath string) bool {
	clean := filepath.Clean(strings.TrimSpace(targetPath))
	if clean == "" || !filepath.IsAbs(clean) {
		return false
	}
	home := resolveHomeDir(homeDir)
	for _, root := range []string{
		config.ProfilesDir(),
		config.ProductProfilesDir(),
		config.BackupsDir(),
		config.SharedRulesDir(),
		filepath.Join(home, ".claude"),
		filepath.Join(home, ".codex"),
		filepath.Join(home, ".gemini"),
		filepath.Join(home, ".gemini", "antigravity"),
		filepath.Join(home, ".cursor"),
		filepath.Join(home, "Library", "Application Support", "Cursor"),
		filepath.Join(home, "Library", "Application Support", "orca"),
		filepath.Join(home, ".t3"),
	} {
		if isWithinDir(root, clean) {
			return true
		}
	}
	_ = cfg
	return false
}
