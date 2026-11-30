package integrations

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

var errOrcaRevisionConflict = errors.New("Orca 设置已被并发修改（revision 冲突），请重试")

type orcaDoc struct {
	Revision int64
	Payload  []byte
	Hash     string
}

func sqliteQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func readOrcaSettings(o EnvOptions) (*orcaDoc, error) {
	if !fileExists(o.OrcaDBPath) {
		return nil, fmt.Errorf("未找到 Orca 数据库: %s", o.OrcaDBPath)
	}
	out, err := runCmd(10*time.Second, o.SQLiteBin, "-batch", "-noheader", o.OrcaDBPath,
		"SELECT revision || '|' || hex(payload) || '|' || content_hash FROM profile_state_documents WHERE domain='settings';")
	if err != nil {
		return nil, err
	}
	parts := strings.Split(strings.TrimSpace(out), "|")
	if len(parts) != 3 {
		return nil, fmt.Errorf("Orca settings 文档缺失或格式异常")
	}
	rev, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, err
	}
	payload, err := hex.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	return &orcaDoc{Revision: rev, Payload: payload, Hash: parts[2]}, nil
}

func writeOrcaSettings(o EnvOptions, old *orcaDoc, payload []byte) error {
	tmpDir := filepath.Dir(o.OrcaDBPath)
	if strings.TrimSpace(tmpDir) == "" || tmpDir == "." {
		tmpDir = os.TempDir()
	}
	if err := os.MkdirAll(tmpDir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(tmpDir, "peacegate-orca-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_ = os.Chmod(tmp.Name(), 0o600)
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	sum := sha256.Sum256(payload)
	script := fmt.Sprintf(`.timeout 8000
BEGIN IMMEDIATE;
UPDATE profile_state_documents SET payload=CAST(readfile(%s) AS TEXT), revision=%d, updated_at=%d, content_hash=%s WHERE domain='settings' AND revision=%d;
SELECT changes();
COMMIT;
`, sqliteQuote(tmp.Name()), old.Revision+1, time.Now().UnixMilli(), sqliteQuote(hex.EncodeToString(sum[:])), old.Revision)
	cmd := newSQLiteCmd(o, script)
	out, err := cmd()
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "1" {
		return errOrcaRevisionConflict
	}
	return nil
}

func newSQLiteCmd(o EnvOptions, script string) func() (string, error) {
	return func() (string, error) {
		return runCmdStdin(15*time.Second, script, o.SQLiteBin, "-batch", "-noheader", o.OrcaDBPath)
	}
}

// mergeOrcaSettings applies PeaceGate wiring to the Orca settings document in-place,
// preserving user non-proxy env vars and stripping PeaceGate wiring from unselected providers.
func mergeOrcaSettings(settings map[string]any, cfg *config.Config, providers []string, tz, claudeBin, claudeDir string) {
	sel := map[string]bool{}
	for _, p := range providers {
		sel[p] = true
	}
	if list, ok := settings["disabledTuiAgents"].([]any); ok {
		kept := make([]any, 0, len(list))
		for _, it := range list {
			if !sel[strVal(it)] {
				kept = append(kept, it)
			}
		}
		settings["disabledTuiAgents"] = kept
	}
	if sel["claude"] {
		settings["claudeOAuthUsageEnabled"] = false
		ov := asMap(settings["agentCmdOverrides"])
		ov["claude"] = claudeBin
		settings["agentCmdOverrides"] = ov
	}
	envs := asMap(settings["agentDefaultEnv"])
	_, codexDir := codexManagedHome(cfg)
	for _, p := range providers {
		pe := asMap(envs[p])
		for _, e := range providerEnv(cfg, p, tz) {
			pe[e.Name] = e.Value
		}
		if p == "claude" {
			pe["CLAUDE_CONFIG_DIR"] = claudeDir
		}
		if p == "codex" {
			if codexDir != "" {
				pe["CODEX_HOME"] = codexDir
			} else if _, managed := extractBoundCodexProfile(strVal(pe["CODEX_HOME"])); managed {
				delete(pe, "CODEX_HOME")
			}
		}
		envs[p] = pe
	}
	for _, p := range AllProviders {
		if sel[p] {
			continue
		}
		pe, exists := envs[p].(map[string]any)
		ov, hasOv := settings["agentCmdOverrides"].(map[string]any)
		claudeWired := p == "claude" && (isPeaceClaudeConfigDir(strVal(pe["CLAUDE_CONFIG_DIR"])) || (hasOv && strVal(ov["claude"]) == claudeBin))
		_, codexManaged := extractBoundCodexProfile(strVal(pe["CODEX_HOME"]))
		codexWired := p == "codex" && codexManaged
		if !(exists && isPeaceProxyEnvMap(pe, cfg)) && !claudeWired && !codexWired {
			continue
		}
		if exists {
			for k := range peaceAgentEnvKeys(p) {
				delete(pe, k)
			}
			if p == "claude" && isPeaceClaudeConfigDir(strVal(pe["CLAUDE_CONFIG_DIR"])) {
				delete(pe, "CLAUDE_CONFIG_DIR")
			}
			if p == "codex" && codexManaged {
				delete(pe, "CODEX_HOME")
			}
			if len(pe) == 0 {
				delete(envs, p)
			} else {
				envs[p] = pe
			}
		}
		if p == "claude" {
			if hasOv && strVal(ov["claude"]) == claudeBin {
				delete(ov, "claude")
				if len(ov) == 0 {
					delete(settings, "agentCmdOverrides")
				} else {
					settings["agentCmdOverrides"] = ov
				}
			}
			if v, ok := settings["claudeOAuthUsageEnabled"].(bool); ok && !v {
				delete(settings, "claudeOAuthUsageEnabled")
			}
		}
	}
	settings["agentDefaultEnv"] = envs
}

func orcaProviderState(settings map[string]any, cfg *config.Config, claudeBin, claudeDir string) (configured []string, issues []string, bound, codexBound string) {
	envs := asMap(settings["agentDefaultEnv"])
	disabled := map[string]bool{}
	if list, ok := settings["disabledTuiAgents"].([]any); ok {
		for _, it := range list {
			disabled[strVal(it)] = true
		}
	}
	wantCodexName, wantCodexDir := codexManagedHome(cfg)
	for _, p := range AllProviders {
		pe := asMap(envs[p])
		if !isProviderPartiallyWired(p, pe, cfg) {
			continue
		}
		configured = append(configured, p)
		issues = append(issues, checkProviderEnvIssues(p, pe, cfg)...)
		if disabled[p] {
			issues = append(issues, p+" 在 Orca 中被禁用")
		}
		if p == "claude" {
			dir := strVal(pe["CLAUDE_CONFIG_DIR"])
			if b, ok := extractBoundProfile(dir); ok {
				bound = b
			}
			if dir != claudeDir {
				if bound != "" {
					issues = append(issues, fmt.Sprintf("Claude 绑定的档案为 %q，当前使用档案为 %q，需同步", bound, cfg.ActiveProfile))
				} else {
					issues = append(issues, fmt.Sprintf("Orca 的 CLAUDE_CONFIG_DIR (%q) 不是有效的 PeaceClaude 隔离档案目录，需重新同步", dir))
				}
			}
			if strVal(asMap(settings["agentCmdOverrides"])["claude"]) != claudeBin {
				issues = append(issues, "Orca 的 claude 命令未指向 PeaceClaude 启动器")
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

func InspectOrca(cfg *config.Config, opts EnvOptions) ClientStatus {
	o := opts.Resolved()
	st := ClientStatus{ID: ClientOrca, Name: "Orca", LastBackup: LatestBackupDir(ClientOrca)}
	st.Installed = fileExists(o.OrcaAppPath) || fileExists(o.OrcaDBPath)
	if !st.Installed {
		st.Status, st.Summary = "not_installed", "未检测到 Orca"
		return st
	}
	st.Running = appRunning(o, o.OrcaAppPath)
	doc, err := readOrcaSettings(o)
	if err != nil {
		st.Status, st.Summary = "error", err.Error()
		return st
	}
	settings, err := decodeJSONMap(doc.Payload)
	if err != nil {
		st.Status, st.Summary = "error", "Orca settings 解析失败: "+err.Error()
		return st
	}
	providers, issues, bound, codexBound := orcaProviderState(settings, cfg, o.ClaudeBinPath, ClaudeConfigDir(cfg))
	st.Providers, st.Issues, st.BoundProfile, st.CodexBoundProfile = providers, issues, bound, codexBound
	st.Integrated = len(providers) > 0
	st.InSync = st.Integrated && len(issues) == 0
	switch {
	case !st.Integrated:
		st.Status, st.Summary = "not_integrated", "Orca 内的 AI 代理尚未经过 PeaceClaude"
	case !st.InSync:
		st.Status, st.Summary = "out_of_sync", strings.Join(issues, "；")
	default:
		st.Status, st.Summary = "integrated", fmt.Sprintf("已接入 %s", strings.Join(providers, " / "))
	}
	enrichClaudeCLIAuth(&st, cfg)
	return st
}

func orcaGuard(o EnvOptions, restart bool) (wasRunning bool, res *ApplyResult) {
	if !appRunning(o, o.OrcaAppPath) {
		return false, nil
	}
	if !restart {
		return true, &ApplyResult{Client: ClientOrca, NeedsRestart: true,
			Message: "Orca 正在运行：为避免被运行中的应用回写覆盖，请选择「优雅重启并接入」或先退出 Orca"}
	}
	if err := quitApp(o, o.OrcaAppPath); err != nil {
		return true, &ApplyResult{Client: ClientOrca, NeedsRestart: true, Message: err.Error()}
	}
	return true, nil
}

func backupOrca(o EnvOptions, bdir string) error {
	base := filepath.Base(o.OrcaDBPath)
	if err := copyFile(o.OrcaDBPath, filepath.Join(bdir, base)); err != nil {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if fileExists(o.OrcaDBPath + suffix) {
			if err := copyFile(o.OrcaDBPath+suffix, filepath.Join(bdir, base+suffix)); err != nil {
				return err
			}
		}
	}
	return nil
}

func verifyOrcaBackup(o EnvOptions, bdir, base string) error {
	srcDB := filepath.Join(bdir, base)
	if !fileExists(srcDB) {
		return fmt.Errorf("备份缺少 Orca 数据库文件")
	}
	verifyDir, err := os.MkdirTemp(filepath.Dir(bdir), "orca-verify-*")
	if err != nil {
		verifyDir, err = os.MkdirTemp("", "peacegate-orca-verify-*")
		if err != nil {
			return fmt.Errorf("创建备份校验临时目录失败: %w", err)
		}
	}
	defer os.RemoveAll(verifyDir)

	verifyDB := filepath.Join(verifyDir, base)
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if fileExists(filepath.Join(bdir, base+suffix)) {
			if err := copyFile(filepath.Join(bdir, base+suffix), verifyDB+suffix); err != nil {
				return fmt.Errorf("复制备份副本校验失败: %w", err)
			}
		}
	}
	qcOut, err := runCmd(10*time.Second, o.SQLiteBin, "-batch", "-noheader", verifyDB, "PRAGMA quick_check;")
	if err != nil {
		return fmt.Errorf("备份数据库完整性校验失败: %w", err)
	}
	if strings.TrimSpace(qcOut) != "ok" {
		return fmt.Errorf("备份数据库 quick_check 异常: %s", strings.TrimSpace(qcOut))
	}
	tblOut, err := runCmd(10*time.Second, o.SQLiteBin, "-batch", "-noheader", verifyDB,
		"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='profile_state_documents';")
	if err != nil || strings.TrimSpace(tblOut) != "1" {
		return fmt.Errorf("备份数据库缺少 profile_state_documents 表")
	}
	docOut, err := runCmd(10*time.Second, o.SQLiteBin, "-batch", "-noheader", verifyDB,
		"SELECT revision || '|' || hex(payload) FROM profile_state_documents WHERE domain='settings';")
	if err != nil {
		return fmt.Errorf("备份数据库缺少 settings 文档: %w", err)
	}
	parts := strings.Split(strings.TrimSpace(docOut), "|")
	if len(parts) != 2 {
		return fmt.Errorf("备份数据库 settings 文档格式异常")
	}
	if _, err := strconv.ParseInt(parts[0], 10, 64); err != nil {
		return fmt.Errorf("备份数据库 settings revision 异常: %w", err)
	}
	payload, err := hex.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("备份数据库 settings payload 解码失败: %w", err)
	}
	if _, err := decodeJSONMap(payload); err != nil {
		return fmt.Errorf("备份数据库 settings JSON 损坏: %w", err)
	}
	return nil
}

func restoreOrcaBackup(o EnvOptions, bdir string) error {
	base := filepath.Base(o.OrcaDBPath)
	if err := verifyOrcaBackup(o, bdir, base); err != nil {
		return err
	}
	_ = os.Remove(o.OrcaDBPath + "-wal")
	_ = os.Remove(o.OrcaDBPath + "-shm")
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if fileExists(filepath.Join(bdir, base+suffix)) {
			if err := copyFile(filepath.Join(bdir, base+suffix), o.OrcaDBPath+suffix); err != nil {
				return err
			}
		}
	}
	return nil
}

func ApplyOrca(cfg *config.Config, opts EnvOptions, ao ApplyOptions) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientOrca}
	if err := sandboxGuard(o); err != nil {
		res.Message = err.Error()
		return res
	}
	providers, err := NormalizeProviders(ao.Providers)
	if err != nil {
		res.Message = err.Error()
		return res
	}
	if !fileExists(o.OrcaDBPath) {
		res.Message = "未检测到 Orca 数据库，请先安装并启动一次 Orca"
		return res
	}
	pre := InspectOrca(cfg, o)
	tz := effectiveTZ(cfg, ao.Timezone)
	claudeDir := ClaudeConfigDir(cfg)
	if preDoc, rerr := readOrcaSettings(o); rerr == nil {
		if origMap, derr := decodeJSONMap(preDoc.Payload); derr == nil {
			if previewMap, cerr := deepCloneMap(origMap); cerr == nil {
				mergeOrcaSettings(previewMap, cfg, providers, tz, o.ClaudeBinPath, claudeDir)
				canonOrig, e1 := encodeJSON(origMap, false)
				canonNext, e2 := encodeJSON(previewMap, false)
				if e1 == nil && e2 == nil && bytes.Equal(canonOrig, canonNext) && pre.Integrated && pre.InSync && sameStringSet(pre.Providers, providers) {
					res.OK = true
					res.Changed = false
					res.Message = fmt.Sprintf("Orca 已按当前配置（%s · 档案 %s）安全接入，配置完全一致，无需重复修改或重启", strings.Join(providers, " / "), cfg.ActiveProfile)
					return res
				}
			}
		}
	}

	wasRunning, blocked := orcaGuard(o, ao.RestartApp)
	if blocked != nil {
		return *blocked
	}
	bdir, err := newBackupDir(ClientOrca, !pre.Integrated)
	if err != nil {
		res.Message = "创建备份目录失败: " + err.Error()
		return res
	}
	res.BackupDir = bdir
	if err := backupOrca(o, bdir); err != nil {
		res.Message = "备份 Orca 数据库失败: " + err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}

	rollbackOnFail := func(prefix string) ApplyResult {
		res.Changed = false
		res.OK = false
		if rerr := restoreOrcaBackup(o, bdir); rerr != nil {
			res.Message = fmt.Sprintf("%s，且自动恢复写前状态失败（%v），请勿打开应用并手动检查备份目录 %s", prefix, rerr, bdir)
			return res
		}
		res.Message = fmt.Sprintf("%s，已从备份 %s 自动恢复写前状态", prefix, bdir)
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}

	doc, err := readOrcaSettings(o)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	settings, err := decodeJSONMap(doc.Payload)
	if err != nil {
		res.Message = "Orca settings 解析失败: " + err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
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
	claudeDir = ClaudeConfigDir(cfg)
	mergeOrcaSettings(settings, cfg, providers, tz, o.ClaudeBinPath, claudeDir)
	payload, err := encodeJSON(settings, false)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	if string(payload) != string(doc.Payload) {
		if err := writeOrcaSettings(o, doc, payload); err != nil {
			// writeOrcaSettings runs an atomic BEGIN IMMEDIATE ... WHERE revision=<old> UPDATE;
			// on revision conflict or SQLite failure no row was committed, so NEVER overwrite the DB
			// with our stale pre-write backup (which would clobber a concurrent writer's commit).
			_ = os.RemoveAll(bdir)
			res.BackupDir = ""
			res.Changed = false
			res.OK = false
			if errors.Is(err, errOrcaRevisionConflict) {
				res.Message = "写入 Orca 设置失败: " + err.Error()
			} else {
				res.Message = "写入 Orca 设置失败（未提交，已保留当前数据库）: " + err.Error()
			}
			if wasRunning {
				openApp(o, o.OrcaAppPath)
				res.Restarted = true
			}
			return res
		}
		res.Changed = true
	}
	verify := InspectOrca(cfg, o)
	if !verify.InSync {
		return rollbackOnFail("接入后读回校验未通过: " + verify.Summary)
	}
	if wasRunning {
		openApp(o, o.OrcaAppPath)
		res.Restarted = true
	}
	res.OK = true
	res.Message = fmt.Sprintf("Orca 已接入 PeaceClaude（%s）", strings.Join(providers, " / "))
	return res
}

// SyncOrcaProfile rebinds Orca's Claude CLAUDE_CONFIG_DIR to the active PeaceGate profile.
func SyncOrcaProfile(cfg *config.Config, opts EnvOptions, forceRestart bool) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientOrca}
	if err := sandboxGuard(o); err != nil {
		res.OK, res.Message = true, "沙盒/非标准配置目录，已跳过工作台同步"
		return res
	}
	pre := InspectOrca(cfg, o)
	if !pre.Integrated {
		res.OK, res.Message = true, "Orca 尚未接入，无需同步"
		return res
	}
	if pre.InSync {
		res.OK, res.Message = true, "Orca 已与当前档案一致"
		return res
	}
	wasRunning, blocked := orcaGuard(o, forceRestart)
	if blocked != nil {
		blocked.Message = "已切换账号档案，但 Orca 正在运行，为避免被回写覆盖未改动；请在「工作台接入」点「同步当前档案」并允许优雅重启"
		return *blocked
	}
	bdir, err := newBackupDir(ClientOrca, false)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	res.BackupDir = bdir
	if err := backupOrca(o, bdir); err != nil {
		res.Message = "备份 Orca 数据库失败: " + err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}

	rollbackOnFail := func(prefix string) ApplyResult {
		res.Changed = false
		res.OK = false
		if rerr := restoreOrcaBackup(o, bdir); rerr != nil {
			res.Message = fmt.Sprintf("%s，且自动恢复写前状态失败（%v），请勿打开应用并手动检查备份目录 %s", prefix, rerr, bdir)
			return res
		}
		res.Message = fmt.Sprintf("%s，已从备份 %s 自动恢复写前状态", prefix, bdir)
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}

	doc, err := readOrcaSettings(o)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	settings, err := decodeJSONMap(doc.Payload)
	if err != nil {
		res.Message = err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	if _, codexDir := codexManagedHome(cfg); codexDir != "" && slices.Contains(pre.Providers, "codex") {
		_ = os.MkdirAll(codexDir, 0o700)
	}
	mergeOrcaSettings(settings, cfg, pre.Providers, effectiveTZ(cfg, ""), o.ClaudeBinPath, ClaudeConfigDir(cfg))
	payload, err := encodeJSON(settings, false)
	if err != nil {
		_ = os.RemoveAll(bdir)
		res.BackupDir = ""
		res.Message = err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	if err := writeOrcaSettings(o, doc, payload); err != nil {
		_ = os.RemoveAll(bdir)
		res.BackupDir = ""
		res.Changed = false
		res.OK = false
		if errors.Is(err, errOrcaRevisionConflict) {
			res.Message = "同步 Orca 失败: " + err.Error()
		} else {
			res.Message = "同步 Orca 失败（未提交，已保留当前数据库）: " + err.Error()
		}
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
		}
		return res
	}
	res.Changed = true
	if v := InspectOrca(cfg, o); !v.InSync {
		return rollbackOnFail("同步后读回校验未通过: " + v.Summary)
	}
	if wasRunning {
		openApp(o, o.OrcaAppPath)
		res.Restarted = true
	}
	res.OK, res.Message = true, "Orca 已同步到当前档案 "+cfg.ActiveProfile
	return res
}

func RollbackOrca(opts EnvOptions, restart bool) ApplyResult {
	return RollbackOrcaWithConfig(nil, opts, restart)
}

func RollbackOrcaWithConfig(cfg *config.Config, opts EnvOptions, restart bool) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientOrca}
	if err := sandboxGuard(o); err != nil {
		res.Message = err.Error()
		return res
	}
	bdir := rollbackBackupDir(ClientOrca)
	if bdir == "" {
		res.Message = "没有可回滚的备份"
		return res
	}
	res.BackupDir = bdir
	wasRunning, blocked := orcaGuard(o, restart)
	if blocked != nil {
		return *blocked
	}
	if err := restoreOrcaBackup(o, bdir); err != nil {
		res.Message = "恢复失败: " + err.Error()
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
			res.Message += "（已保留原数据库并尝试重新打开 Orca）"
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
	st := InspectOrca(effectiveCfg, o)
	if st.Status == "error" || (fileExists(filepath.Join(bdir, "BASELINE")) && st.Integrated) {
		res.Message = "Orca 回滚后读回校验未通过: " + st.Summary
		if wasRunning {
			openApp(o, o.OrcaAppPath)
			res.Restarted = true
			res.Message += "（已尝试重新打开 Orca）"
		}
		return res
	}
	if wasRunning {
		openApp(o, o.OrcaAppPath)
		res.Restarted = true
	}
	res.OK, res.Changed = true, true
	res.Message = "Orca 设置已从备份恢复"
	return res
}
