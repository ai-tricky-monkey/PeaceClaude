package integrations

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

var t3ProviderInstance = map[string]string{
	"claude": "claudeAgent", "antigravity": "antigravity", "cursor": "cursor", "codex": "codex",
}

func runCmdStdin(timeout time.Duration, stdin, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		return "", err
	}
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return out.String(), fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(errb.String()))
		}
		return out.String(), nil
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		return out.String(), fmt.Errorf("%s 执行超时", name)
	}
}

func t3SettingsPath(o EnvOptions) string {
	return filepath.Join(o.T3HomeDir, "userdata", "settings.json")
}
func t3ShellCachePath(o EnvOptions) string {
	return filepath.Join(o.T3HomeDir, "userdata", "shell-environment-cache.json")
}
func t3SecretsDir(o EnvOptions) string { return filepath.Join(o.T3HomeDir, "userdata", "secrets") }
func t3CachesDir(o EnvOptions) string  { return filepath.Join(o.T3HomeDir, "caches") }

func t3InstalledApp(o EnvOptions) string {
	for _, p := range o.T3AppPaths {
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func t3SecretFiles(o EnvOptions, instanceID string) []string {
	var out []string
	seen := map[string]bool{}
	for _, enc := range []string{
		base64.RawStdEncoding.EncodeToString([]byte(instanceID)),
		base64.RawURLEncoding.EncodeToString([]byte(instanceID)),
	} {
		matches, _ := filepath.Glob(filepath.Join(t3SecretsDir(o), "provider-env-"+enc+"-*.bin"))
		for _, m := range matches {
			if !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}

func t3EnvList(env []EnvVar) []any {
	list := make([]any, 0, len(env))
	for _, e := range env {
		list = append(list, map[string]any{"name": e.Name, "value": e.Value, "sensitive": false})
	}
	return list
}

func t3InstanceEnvMap(inst map[string]any) map[string]any {
	m := map[string]any{}
	if list, ok := inst["environment"].([]any); ok {
		for _, it := range list {
			em := asMap(it)
			if k := strVal(em["name"]); k != "" {
				m[k] = em["value"]
			}
		}
	}
	return m
}

func isPeaceWiredT3Instance(inst map[string]any, cfg *config.Config, claudeBin string) bool {
	if len(inst) == 0 {
		return false
	}
	envMap := t3InstanceEnvMap(inst)
	if isPeaceProxyEnvMap(envMap, cfg) {
		return true
	}
	if _, managed := extractBoundCodexProfile(strVal(envMap["CODEX_HOME"])); managed {
		return true
	}
	if c, ok := inst["config"].(map[string]any); ok {
		if strVal(c["binaryPath"]) == claudeBin || isPeaceClaudeConfigDir(strVal(c["homePath"])) {
			return true
		}
	}
	return false
}

func filterT3EnvList(raw any, drop map[string]bool) []any {
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	var kept []any
	for _, it := range list {
		em := asMap(it)
		name := strVal(em["name"])
		if name != "" && drop[name] {
			continue
		}
		kept = append(kept, it)
	}
	return kept
}

func filterT3CodexEnvList(raw any, drop map[string]bool, dropCodexHomeAlways bool) []any {
	list := filterT3EnvList(raw, drop)
	var kept []any
	for _, it := range list {
		em := asMap(it)
		if strVal(em["name"]) == "CODEX_HOME" {
			_, managed := extractBoundCodexProfile(strVal(em["value"]))
			if dropCodexHomeAlways || managed {
				continue
			}
		}
		kept = append(kept, it)
	}
	return kept
}

func mergeT3Settings(settings map[string]any, cfg *config.Config, providers []string, tz, claudeBin, claudeDir string) {
	instances := asMap(settings["providerInstances"])
	sel := map[string]bool{}
	_, codexDir := codexManagedHome(cfg)
	for _, p := range providers {
		sel[p] = true
		id := t3ProviderInstance[p]
		inst := asMap(instances[id])
		inst["driver"] = id
		inst["enabled"] = true
		var kept []any
		if p == "codex" {
			kept = filterT3CodexEnvList(inst["environment"], peaceAgentEnvKeys(p), codexDir != "")
			addEnv := providerEnv(cfg, p, tz)
			if codexDir != "" {
				addEnv = append(addEnv, EnvVar{Name: "CODEX_HOME", Value: codexDir})
			}
			inst["environment"] = append(kept, t3EnvList(addEnv)...)
		} else {
			kept = filterT3EnvList(inst["environment"], peaceAgentEnvKeys(p))
			inst["environment"] = append(kept, t3EnvList(providerEnv(cfg, p, tz))...)
		}
		if p == "claude" {
			c := asMap(inst["config"])
			c["enabled"] = true
			c["binaryPath"] = claudeBin
			c["homePath"] = claudeDir
			inst["config"] = c
		}
		instances[id] = inst
	}
	for _, p := range AllProviders {
		if sel[p] {
			continue
		}
		id := t3ProviderInstance[p]
		inst, ok := instances[id].(map[string]any)
		if !ok || !isPeaceWiredT3Instance(inst, cfg, claudeBin) {
			continue
		}
		var kept []any
		if p == "codex" {
			kept = filterT3CodexEnvList(inst["environment"], peaceAgentEnvKeys(p), false)
		} else {
			kept = filterT3EnvList(inst["environment"], peaceAgentEnvKeys(p))
		}
		if len(kept) == 0 {
			delete(inst, "environment")
		} else {
			inst["environment"] = kept
		}
		if p == "claude" {
			if c, hasCfg := inst["config"].(map[string]any); hasCfg {
				if strVal(c["binaryPath"]) == claudeBin {
					delete(c, "binaryPath")
				}
				if isPeaceClaudeConfigDir(strVal(c["homePath"])) {
					delete(c, "homePath")
				}
				inst["config"] = c
			}
		}
		instances[id] = inst
	}
	settings["providerInstances"] = instances
}

func t3State(settings map[string]any, cfg *config.Config, claudeBin, claudeDir string) (configured, issues []string, bound, codexBound string) {
	instances := asMap(settings["providerInstances"])
	wantCodexName, wantCodexDir := codexManagedHome(cfg)
	for _, p := range AllProviders {
		inst, ok := instances[t3ProviderInstance[p]].(map[string]any)
		if !ok {
			continue
		}
		pe := t3InstanceEnvMap(inst)
		c := asMap(inst["config"])
		wired := isProviderPartiallyWired(p, pe, cfg) || (p == "claude" && isPeaceClaudeConfigDir(strVal(c["homePath"])))
		if !wired {
			continue
		}
		configured = append(configured, p)
		issues = append(issues, checkProviderEnvIssues(p, pe, cfg)...)
		if p == "claude" {
			home := strVal(c["homePath"])
			if b, ok := extractBoundProfile(home); ok {
				bound = b
			}
			if home != claudeDir {
				if bound != "" {
					issues = append(issues, fmt.Sprintf("Claude 绑定的档案为 %q，当前使用档案为 %q，需同步", bound, cfg.ActiveProfile))
				} else {
					issues = append(issues, fmt.Sprintf("T3 Code 的 homePath (%q) 不是有效的 PeaceClaude 隔离档案目录，需重新同步", home))
				}
			}
			if strVal(c["binaryPath"]) != claudeBin {
				issues = append(issues, "T3 Code 的 claude 可执行文件未指向 PeaceClaude 启动器")
			}
		}
		if p == "codex" {
			curCodex := strVal(pe["CODEX_HOME"])
			if b, ok := extractBoundCodexProfile(curCodex); ok {
				codexBound = b
				if curCodex != wantCodexDir {
					issues = append(issues, fmt.Sprintf("Codex 绑定的档案为 %q，当前使用档案为 %q，需同步", b, wantCodexName))
				}
			} else {
				codexBound = "default"
				if wantCodexDir != "" {
					issues = append(issues, fmt.Sprintf("Codex 当前使用原生目录，当前活跃档案为 %q，需同步", wantCodexName))
				}
			}
		}
	}
	return
}

func readT3Caches(o EnvOptions) []CacheSummary {
	var out []CacheSummary
	for _, p := range AllProviders {
		id := t3ProviderInstance[p]
		raw, err := os.ReadFile(filepath.Join(t3CachesDir(o), id+".json"))
		if err != nil {
			continue
		}
		m, err := decodeJSONMap(raw)
		if err != nil {
			continue
		}
		cs := CacheSummary{ID: id, Status: strVal(m["status"]), Auth: strVal(asMap(m["auth"])["status"]), Message: strVal(m["message"])}
		if models, ok := m["models"].([]any); ok {
			cs.Models = len(models)
		}
		if len(cs.Message) > 160 {
			cs.Message = cs.Message[:160] + "…"
		}
		out = append(out, cs)
	}
	return out
}

func InspectT3Code(cfg *config.Config, opts EnvOptions) ClientStatus {
	o := opts.Resolved()
	st := ClientStatus{ID: ClientT3Code, Name: "T3 Code", LastBackup: LatestBackupDir(ClientT3Code)}
	app := t3InstalledApp(o)
	st.Installed = app != "" || fileExists(t3SettingsPath(o))
	if !st.Installed {
		st.Status, st.Summary = "not_installed", "未检测到 T3 Code"
		return st
	}
	_, st.Running = anyAppRunning(o, o.T3AppPaths)
	st.Caches = readT3Caches(o)
	raw, err := os.ReadFile(t3SettingsPath(o))
	if err != nil {
		st.Status, st.Summary = "not_integrated", "T3 Code 尚未生成设置文件（请先启动一次）"
		return st
	}
	settings, err := decodeJSONMap(raw)
	if err != nil {
		st.Status, st.Summary = "error", "T3 Code settings.json 解析失败: "+err.Error()
		return st
	}
	providers, issues, bound, codexBound := t3State(settings, cfg, o.ClaudeBinPath, ClaudeConfigDir(cfg))
	if sc, err := os.ReadFile(t3ShellCachePath(o)); err == nil && strings.Contains(string(sc), ".cac/bin") {
		issues = append(issues, "T3 Code 的 Shell 环境缓存仍含 ~/.cac/bin，需刷新")
	}
	st.Providers, st.Issues, st.BoundProfile, st.CodexBoundProfile = providers, issues, bound, codexBound
	st.Integrated = len(providers) > 0
	st.InSync = st.Integrated && len(issues) == 0
	switch {
	case !st.Integrated:
		st.Status, st.Summary = "not_integrated", "T3 Code 内的 AI 提供方尚未经过 PeaceClaude"
	case !st.InSync:
		st.Status, st.Summary = "out_of_sync", strings.Join(issues, "；")
	default:
		st.Status, st.Summary = "integrated", fmt.Sprintf("已接入 %s", strings.Join(providers, " / "))
	}
	enrichClaudeCLIAuth(&st, cfg)
	return st
}

func t3Guard(o EnvOptions, restart bool) (wasRunning bool, appPath string, res *ApplyResult) {
	appPath, running := anyAppRunning(o, o.T3AppPaths)
	if !running {
		return false, "", nil
	}
	if !restart {
		return true, appPath, &ApplyResult{Client: ClientT3Code, NeedsRestart: true,
			Message: "T3 Code 正在运行：为避免被运行中的应用回写覆盖，请选择「优雅重启并接入」或先退出 T3 Code"}
	}
	if err := quitApp(o, appPath); err != nil {
		return true, appPath, &ApplyResult{Client: ClientT3Code, NeedsRestart: true, Message: err.Error()}
	}
	return true, appPath, nil
}

func backupT3(o EnvOptions, bdir string) error {
	if err := copyFile(t3SettingsPath(o), filepath.Join(bdir, "settings.json")); err != nil {
		return err
	}
	if fileExists(t3ShellCachePath(o)) {
		if err := copyFile(t3ShellCachePath(o), filepath.Join(bdir, "shell-environment-cache.json")); err != nil {
			return err
		}
	}
	for _, p := range AllProviders {
		id := t3ProviderInstance[p]
		cacheFile := filepath.Join(t3CachesDir(o), id+".json")
		if fileExists(cacheFile) {
			if err := copyFile(cacheFile, filepath.Join(bdir, "caches", id+".json")); err != nil {
				return err
			}
		}
		for _, f := range t3SecretFiles(o, id) {
			if err := copyFile(f, filepath.Join(bdir, "secrets", filepath.Base(f))); err != nil {
				return err
			}
		}
	}
	return nil
}

func verifyT3Backup(bdir string) error {
	raw, err := os.ReadFile(filepath.Join(bdir, "settings.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("备份缺少 settings.json")
		}
		return fmt.Errorf("读取备份 settings.json 失败: %w", err)
	}
	if _, err := decodeJSONMap(raw); err != nil {
		return fmt.Errorf("备份 settings.json 已损坏，拒绝覆盖当前配置: %w", err)
	}
	shellCache := filepath.Join(bdir, "shell-environment-cache.json")
	if fileExists(shellCache) {
		scRaw, rerr := os.ReadFile(shellCache)
		if rerr != nil {
			return fmt.Errorf("读取备份 shell-environment-cache.json 失败: %w", rerr)
		}
		if _, jerr := decodeJSONMap(scRaw); jerr != nil {
			return fmt.Errorf("备份 shell-environment-cache.json 已损坏: %w", jerr)
		}
	}
	if ents, err := os.ReadDir(filepath.Join(bdir, "caches")); err == nil {
		for _, e := range ents {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			cRaw, rerr := os.ReadFile(filepath.Join(bdir, "caches", e.Name()))
			if rerr != nil {
				return fmt.Errorf("读取备份 caches/%s 失败: %w", e.Name(), rerr)
			}
			if _, jerr := decodeJSONMap(cRaw); jerr != nil {
				return fmt.Errorf("备份 caches/%s 已损坏: %w", e.Name(), jerr)
			}
		}
	}
	return nil
}

func restoreT3Backup(o EnvOptions, bdir string) error {
	if err := verifyT3Backup(bdir); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(bdir, "settings.json"), t3SettingsPath(o)); err != nil {
		return fmt.Errorf("恢复 settings.json 失败: %w", err)
	}
	clearT3Derived(o, AllProviders, true)
	if fileExists(filepath.Join(bdir, "shell-environment-cache.json")) {
		if err := copyFile(filepath.Join(bdir, "shell-environment-cache.json"), t3ShellCachePath(o)); err != nil {
			return fmt.Errorf("恢复 shell-environment-cache.json 失败: %w", err)
		}
	}
	if ents, err := os.ReadDir(filepath.Join(bdir, "caches")); err == nil {
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			if err := copyFile(filepath.Join(bdir, "caches", e.Name()), filepath.Join(t3CachesDir(o), e.Name())); err != nil {
				return fmt.Errorf("恢复 caches/%s 失败: %w", e.Name(), err)
			}
		}
	}
	if ents, err := os.ReadDir(filepath.Join(bdir, "secrets")); err == nil {
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			if err := copyFile(filepath.Join(bdir, "secrets", e.Name()), filepath.Join(t3SecretsDir(o), e.Name())); err != nil {
				return fmt.Errorf("恢复 secrets/%s 失败: %w", e.Name(), err)
			}
		}
	}
	return nil
}

func clearT3Derived(o EnvOptions, providers []string, removeSecrets bool) {
	_ = os.Remove(t3ShellCachePath(o))
	for _, p := range providers {
		id := t3ProviderInstance[p]
		_ = os.Remove(filepath.Join(t3CachesDir(o), id+".json"))
		if removeSecrets {
			for _, f := range t3SecretFiles(o, id) {
				_ = os.Remove(f)
			}
		}
	}
}

func ApplyT3Code(cfg *config.Config, opts EnvOptions, ao ApplyOptions) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientT3Code}
	if err := sandboxGuard(o); err != nil {
		res.Message = err.Error()
		return res
	}
	providers, err := NormalizeProviders(ao.Providers)
	if err != nil {
		res.Message = err.Error()
		return res
	}
	raw, err := os.ReadFile(t3SettingsPath(o))
	if err != nil {
		res.Message = "未找到 T3 Code 设置文件，请先安装并启动一次 T3 Code"
		return res
	}
	settings, err := decodeJSONMap(raw)
	if err != nil {
		res.Message = "T3 Code settings.json 解析失败: " + err.Error()
		return res
	}
	pre := InspectT3Code(cfg, o)
	tz := effectiveTZ(cfg, ao.Timezone)
	claudeDir := ClaudeConfigDir(cfg)
	if previewMap, cerr := deepCloneMap(settings); cerr == nil {
		mergeT3Settings(previewMap, cfg, providers, tz, o.ClaudeBinPath, claudeDir)
		canonOrig, e1 := encodeJSON(settings, true)
		canonNext, e2 := encodeJSON(previewMap, true)
		shellHasCac := false
		if sc, serr := os.ReadFile(t3ShellCachePath(o)); serr == nil && strings.Contains(string(sc), ".cac/bin") {
			shellHasCac = true
		}
		if e1 == nil && e2 == nil && bytes.Equal(canonOrig, canonNext) && !shellHasCac && pre.Integrated && pre.InSync && sameStringSet(pre.Providers, providers) {
			res.OK = true
			res.Changed = false
			res.Message = fmt.Sprintf("T3 Code 已按当前配置（%s · 档案 %s）安全接入，配置完全一致，无需重复修改或重启", strings.Join(providers, " / "), cfg.ActiveProfile)
			return res
		}
	}

	wasRunning, appPath, blocked := t3Guard(o, ao.RestartApp)
	if blocked != nil {
		return *blocked
	}
	bdir, err := newBackupDir(ClientT3Code, !pre.Integrated)
	if err != nil {
		res.Message = "创建备份目录失败: " + err.Error()
		return res
	}
	res.BackupDir = bdir
	if err := backupT3(o, bdir); err != nil {
		res.Message = "备份 T3 Code 失败: " + err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}

	rollbackOnFail := func(prefix string) ApplyResult {
		res.Changed = false
		res.OK = false
		if rerr := restoreT3Backup(o, bdir); rerr != nil {
			res.Message = fmt.Sprintf("%s，且自动恢复写前状态失败（%v），请勿打开应用并手动检查备份目录 %s", prefix, rerr, bdir)
			return res
		}
		res.Message = fmt.Sprintf("%s，已从备份 %s 自动恢复写前状态", prefix, bdir)
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}

	if _, perr := profile.Ensure(cfg, cfg.ActiveProfile, ""); perr != nil {
		res.Warnings = append(res.Warnings, "确保档案目录失败: "+perr.Error())
	}
	if _, codexDir := codexManagedHome(cfg); codexDir != "" && slices.Contains(providers, "codex") {
		_ = os.MkdirAll(codexDir, 0o700)
	}
	if freshRaw, ferr := os.ReadFile(t3SettingsPath(o)); ferr == nil {
		if freshMap, derr := decodeJSONMap(freshRaw); derr == nil {
			settings = freshMap
		}
	}
	mergeT3Settings(settings, cfg, providers, tz, o.ClaudeBinPath, ClaudeConfigDir(cfg))
	out, err := encodeJSON(settings, true)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}
	if err := atomicWrite(t3SettingsPath(o), out, 0o644); err != nil {
		return rollbackOnFail("写入 T3 Code 设置失败: " + err.Error())
	}
	selMap := map[string]bool{}
	for _, p := range providers {
		selMap[p] = true
	}
	clearProviders := append([]string(nil), providers...)
	for _, p := range pre.Providers {
		if !selMap[p] {
			clearProviders = append(clearProviders, p)
		}
	}
	clearT3Derived(o, clearProviders, true)
	res.Changed = true
	if v := InspectT3Code(cfg, o); !v.InSync {
		return rollbackOnFail("接入后读回校验未通过: " + v.Summary)
	}
	if wasRunning {
		openApp(o, appPath)
		res.Restarted = true
	}
	res.OK = true
	res.Message = fmt.Sprintf("T3 Code 已接入 PeaceClaude（%s）", strings.Join(providers, " / "))
	return res
}

func SyncT3CodeProfile(cfg *config.Config, opts EnvOptions, forceRestart bool) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientT3Code}
	if err := sandboxGuard(o); err != nil {
		res.OK, res.Message = true, "沙盒/非标准配置目录，已跳过工作台同步"
		return res
	}
	pre := InspectT3Code(cfg, o)
	if !pre.Integrated {
		res.OK, res.Message = true, "T3 Code 尚未接入，无需同步"
		return res
	}
	if pre.InSync {
		res.OK, res.Message = true, "T3 Code 已与当前档案一致"
		return res
	}
	wasRunning, appPath, blocked := t3Guard(o, forceRestart)
	if blocked != nil {
		blocked.Message = "已切换账号档案，但 T3 Code 正在运行，为避免被回写覆盖未改动；请在「工作台接入」点「同步当前档案」并允许优雅重启"
		return *blocked
	}
	raw, err := os.ReadFile(t3SettingsPath(o))
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}
	settings, err := decodeJSONMap(raw)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}
	bdir, err := newBackupDir(ClientT3Code, false)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}
	res.BackupDir = bdir
	if err := backupT3(o, bdir); err != nil {
		res.Message = "备份 T3 Code 失败: " + err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}

	rollbackOnFail := func(prefix string) ApplyResult {
		res.Changed = false
		res.OK = false
		if rerr := restoreT3Backup(o, bdir); rerr != nil {
			res.Message = fmt.Sprintf("%s，且自动恢复写前状态失败（%v），请勿打开应用并手动检查备份目录 %s", prefix, rerr, bdir)
			return res
		}
		res.Message = fmt.Sprintf("%s，已从备份 %s 自动恢复写前状态", prefix, bdir)
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
		}
		return res
	}

	if _, codexDir := codexManagedHome(cfg); codexDir != "" && slices.Contains(pre.Providers, "codex") {
		_ = os.MkdirAll(codexDir, 0o700)
	}
	mergeT3Settings(settings, cfg, pre.Providers, effectiveTZ(cfg, ""), o.ClaudeBinPath, ClaudeConfigDir(cfg))
	out, _ := encodeJSON(settings, true)
	if err := atomicWrite(t3SettingsPath(o), out, 0o644); err != nil {
		return rollbackOnFail("同步 T3 Code 失败: " + err.Error())
	}
	clearT3Derived(o, pre.Providers, false)
	res.Changed = true
	if v := InspectT3Code(cfg, o); !v.InSync {
		return rollbackOnFail("同步后读回校验未通过: " + v.Summary)
	}
	if wasRunning {
		openApp(o, appPath)
		res.Restarted = true
	}
	res.OK, res.Message = true, "T3 Code 已同步到当前档案 "+cfg.ActiveProfile
	return res
}

func RollbackT3Code(opts EnvOptions, restart bool) ApplyResult {
	return RollbackT3CodeWithConfig(nil, opts, restart)
}

func RollbackT3CodeWithConfig(cfg *config.Config, opts EnvOptions, restart bool) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientT3Code}
	if err := sandboxGuard(o); err != nil {
		res.Message = err.Error()
		return res
	}
	bdir := rollbackBackupDir(ClientT3Code)
	if bdir == "" {
		res.Message = "没有可回滚的备份"
		return res
	}
	res.BackupDir = bdir
	wasRunning, appPath, blocked := t3Guard(o, restart)
	if blocked != nil {
		return *blocked
	}
	if err := restoreT3Backup(o, bdir); err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
			res.Message += "（已保留当前配置并尝试重新打开 T3 Code）"
		}
		return res
	}
	effectiveCfg := cfg
	if effectiveCfg == nil {
		if loaded, lerr := config.Load(); lerr == nil {
			effectiveCfg = loaded
		} else {
			effectiveCfg = config.Default()
		}
	}
	st := InspectT3Code(effectiveCfg, o)
	if st.Status == "error" || (fileExists(filepath.Join(bdir, "BASELINE")) && st.Integrated) {
		res.Message = "T3 Code 回滚后读回校验未通过: " + st.Summary
		if wasRunning {
			openApp(o, appPath)
			res.Restarted = true
			res.Message += "（已尝试重新打开 T3 Code）"
		}
		return res
	}
	if wasRunning {
		openApp(o, appPath)
		res.Restarted = true
	}
	res.OK, res.Changed = true, true
	res.Message = "T3 Code 设置已从备份恢复"
	return res
}
