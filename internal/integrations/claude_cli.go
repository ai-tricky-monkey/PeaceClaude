package integrations

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"peaceclaude/internal/clitools"
	"peaceclaude/internal/config"
)

const (
	cacBlockStart   = "# >>> cac — Claude Code Cloak >>>"
	cacBlockEnd     = "# <<< cac — Claude Code Cloak <<<"
	gatePathStart   = "# >>> peacegate claude launcher PATH >>>"
	gatePathEnd     = "# <<< peacegate claude launcher PATH <<<"
	legacyPathStart = "# >>> peaceclaude claude launcher PATH >>>"
	legacyPathEnd   = "# <<< peaceclaude claude launcher PATH <<<"
)

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func isRealClaudeBinary(path, selfWrapperPath string) bool {
	p := strings.TrimSpace(path)
	if p == "" {
		return false
	}
	if selfWrapperPath != "" && filepath.Clean(p) == filepath.Clean(selfWrapperPath) {
		return false
	}
	fi, err := os.Stat(p)
	if err != nil || fi.IsDir() || fi.Mode().Perm()&0o111 == 0 {
		return false
	}
	raw, err := os.ReadFile(p)
	if err == nil && isPeaceWrapper(string(raw)) {
		return false
	}
	return true
}

func extractEmbeddedReal(content string) string {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "_embedded_real=") {
			continue
		}
		v := strings.TrimPrefix(t, "_embedded_real=")
		if len(v) >= 2 && strings.HasPrefix(v, "'") && strings.HasSuffix(v, "'") {
			v = v[1 : len(v)-1]
			v = strings.ReplaceAll(v, `'\''`, "'")
			return v
		}
	}
	return ""
}

func detectRealClaudePath(cfg *config.Config, o EnvOptions) string {
	if cfg != nil && strings.TrimSpace(cfg.Binaries.ClaudeCLIPath) != "" {
		cand := strings.TrimSpace(cfg.Binaries.ClaudeCLIPath)
		if isRealClaudeBinary(cand, o.ClaudeBinPath) {
			return cand
		}
	}
	versionsDir := filepath.Join(o.HomeDir, ".local", "share", "claude", "versions")
	if entries, err := os.ReadDir(versionsDir); err == nil && len(entries) > 0 {
		var names []string
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			full := filepath.Join(versionsDir, e.Name())
			if isRealClaudeBinary(full, o.ClaudeBinPath) {
				names = append(names, e.Name())
			}
		}
		if len(names) > 0 {
			sort.Slice(names, func(i, j int) bool {
				return clitools.CompareSemver(names[i], names[j]) < 0
			})
			return filepath.Join(versionsDir, names[len(names)-1])
		}
	}
	if raw, err := os.ReadFile(filepath.Join(o.CACDir, "real_claude")); err == nil {
		cand := strings.TrimSpace(string(raw))
		if isRealClaudeBinary(cand, o.ClaudeBinPath) {
			return cand
		}
	}
	if li, err := os.Lstat(o.ClaudeBinPath); err == nil {
		if li.Mode()&os.ModeSymlink != 0 {
			if resolved, rerr := filepath.EvalSymlinks(o.ClaudeBinPath); rerr == nil && isRealClaudeBinary(resolved, o.ClaudeBinPath) {
				return resolved
			}
		} else if raw, rerr := os.ReadFile(o.ClaudeBinPath); rerr == nil && isPeaceWrapper(string(raw)) {
			if emb := extractEmbeddedReal(string(raw)); isRealClaudeBinary(emb, o.ClaudeBinPath) {
				return emb
			}
		}
	}
	for _, cand := range []string{"/opt/homebrew/bin/claude", "/usr/local/bin/claude"} {
		if isRealClaudeBinary(cand, o.ClaudeBinPath) {
			return cand
		}
	}
	wrapperDir := filepath.Clean(filepath.Dir(o.ClaudeBinPath))
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if strings.TrimSpace(dir) == "" || filepath.Clean(dir) == wrapperDir {
			continue
		}
		cand := filepath.Join(dir, "claude")
		if isRealClaudeBinary(cand, o.ClaudeBinPath) {
			return cand
		}
	}
	return ""
}

func claudeWrapperScript(o EnvOptions, embeddedReal string) string {
	versions := filepath.Join(o.HomeDir, ".local", "share", "claude", "versions")
	wrapperDir := filepath.Dir(o.ClaudeBinPath)
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
# PeaceClaude Fail-Closed launcher for Claude Code CLI (managed by `+"`peaceclaude integrate`"+`; host shells, Orca, T3 Code).
# Never bypasses the static-IP egress gate; the real binary is resolved by `+"`peaceclaude cli`"+`.
unset NODE_EXTRA_CA_CERTS ANTHROPIC_PROXY_REGION
_is_real_claude() {
  local cand="${1:-}"
  [[ -n "$cand" && -f "$cand" && -x "$cand" ]] || return 1
  local hdr
  hdr="$(head -c 4096 "$cand" 2>/dev/null | tr -d '\0' || true)"
  [[ "$hdr" != *"PEACECLAUDE_ACTIVE"* && "$hdr" != *"PeaceClaude Fail-Closed launcher"* && "$hdr" != *"PeaceGate Fail-Closed launcher"* ]]
}
if [[ "${PEACECLAUDE_ACTIVE:-}" == "1" ]]; then
  _versions_dir=%s
  _embedded_real=%s
  _wrapper_dir=%s
  _real=""
  if [[ -d "$_versions_dir" ]]; then
    while IFS= read -r _cand; do
      if _is_real_claude "$_cand"; then
        _real="$_cand"
        break
      fi
    done < <(ls -1 "$_versions_dir"/* 2>/dev/null | sort -Vr || true)
  fi
  if [[ -z "$_real" ]] && _is_real_claude "$_embedded_real"; then
    _real="$_embedded_real"
  fi
  if [[ -z "$_real" ]]; then
    for _cand in /opt/homebrew/bin/claude /usr/local/bin/claude; do
      if _is_real_claude "$_cand"; then
        _real="$_cand"
        break
      fi
    done
  fi
  if [[ -z "$_real" && -n "${PATH:-}" ]]; then
    _clean_path=""
    IFS=':' read -r -a _path_parts <<< "$PATH" || true
    for _d in "${_path_parts[@]}"; do
      [[ -z "$_d" || "${_d%%/}" == "${_wrapper_dir%%/}" ]] && continue
      _clean_path="${_clean_path:+$_clean_path:}$_d"
    done
    if [[ -n "$_clean_path" ]]; then
      _path_cand="$(PATH="$_clean_path" command -v claude 2>/dev/null || true)"
      if _is_real_claude "$_path_cand"; then
        _real="$_path_cand"
      fi
    fi
  fi
  [[ -n "$_real" ]] || { echo "[peaceclaude] real claude binary not found" >&2; exit 1; }
  exec "$_real" "$@"
fi
exec %s cli -- "$@"
`, shellSingleQuote(versions), shellSingleQuote(embeddedReal), shellSingleQuote(wrapperDir), shellSingleQuote(o.PeaceBinPath))
}

func isPeaceWrapper(content string) bool {
	return strings.Contains(content, "PEACECLAUDE_ACTIVE") &&
		(strings.Contains(content, "PeaceGate") || strings.Contains(content, "PeaceClaude")) &&
		strings.Contains(content, "cli -- ")
}

func cacBlockActive(zshrc string) bool {
	in := false
	for _, line := range strings.Split(zshrc, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, cacBlockStart):
			in = true
		case strings.HasPrefix(t, cacBlockEnd):
			in = false
		case in && t != "" && !strings.HasPrefix(t, "#"):
			return true
		}
	}
	return false
}

func commentOutCacBlock(zshrc string) (string, bool) {
	lines := strings.Split(zshrc, "\n")
	in, changed := false, false
	for i, line := range lines {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, cacBlockStart):
			in = true
		case strings.HasPrefix(t, cacBlockEnd):
			in = false
		case in && t != "" && !strings.HasPrefix(t, "#"):
			lines[i] = "# " + line
			changed = true
		}
	}
	return strings.Join(lines, "\n"), changed
}

func findGatePathBlockBounds(zshrc string) (start, end int, ok bool) {
	for _, pair := range [][2]string{
		{gatePathStart, gatePathEnd},
		{legacyPathStart, legacyPathEnd},
	} {
		s := strings.Index(zshrc, pair[0])
		if s < 0 {
			continue
		}
		rest := zshrc[s:]
		e := strings.Index(rest, pair[1])
		if e < 0 {
			continue
		}
		endIdx := s + e + len(pair[1])
		if endIdx < len(zshrc) && zshrc[endIdx] == '\n' {
			endIdx++
		}
		return s, endIdx, true
	}
	return 0, 0, false
}

func hasGatePathBlock(zshrc string, o EnvOptions) bool {
	s, e, ok := findGatePathBlockBounds(zshrc)
	if !ok {
		return false
	}
	block := zshrc[s:e]
	binDir := filepath.Dir(o.ClaudeBinPath)
	if strings.Contains(block, shellSingleQuote(binDir)+":") || strings.Contains(block, binDir+":") {
		return true
	}
	defaultBinDir := filepath.Join(o.HomeDir, ".local", "bin")
	if filepath.Clean(binDir) == filepath.Clean(defaultBinDir) && strings.Contains(block, "$HOME/.local/bin:") {
		return true
	}
	return false
}

func gatePathBlock(o EnvOptions) string {
	binDir := filepath.Dir(o.ClaudeBinPath)
	return gatePathStart + `
# claude -> ` + binDir + `/claude -> ` + "`peacegate cli`" + ` (static-IP Fail-Closed gate). Keep it ahead of ~/.cac/bin and nvm.
PATH=$(echo "$PATH" | tr ':' '\n' | grep -v '\.cac/bin' | tr '\n' ':' | sed 's/:$//')
export PATH=` + shellSingleQuote(binDir) + `:"$PATH"
` + gatePathEnd + "\n"
}

func upsertGatePathBlock(zshrc string, o EnvOptions) (string, bool) {
	if hasGatePathBlock(zshrc, o) {
		return zshrc, false
	}
	block := gatePathBlock(o)
	if s, e, ok := findGatePathBlockBounds(zshrc); ok {
		return zshrc[:s] + block + zshrc[e:], true
	}
	if zshrc != "" && !strings.HasSuffix(zshrc, "\n") {
		zshrc += "\n"
	}
	return zshrc + "\n" + block, true
}

func cacStopped(o EnvOptions) bool {
	if !fileExists(o.CACDir) {
		return true
	}
	return fileExists(filepath.Join(o.CACDir, "stopped"))
}

func InspectClaudeCLI(cfg *config.Config, opts EnvOptions) ClientStatus {
	o := opts.Resolved()
	st := ClientStatus{ID: ClientClaudeCLI, Name: "Claude Code CLI（全机 claude 命令）", LastBackup: LatestBackupDir(ClientClaudeCLI)}
	raw, err := os.ReadFile(o.ClaudeBinPath)
	st.Installed = err == nil
	if !st.Installed {
		st.Status, st.Summary = "not_installed", "未发现 ~/.local/bin/claude（尚未安装 Claude Code）"
		return st
	}
	wrapper := isPeaceWrapper(string(raw))
	z, _ := os.ReadFile(o.ZshrcPath)
	zs := string(z)
	if !wrapper {
		st.Issues = append(st.Issues, "~/.local/bin/claude 不是 PeaceClaude 启动器，终端 claude 可能直连/被旧工具劫持")
	}
	if !cacStopped(o) || cacBlockActive(zs) {
		st.Issues = append(st.Issues, "检测到 cac（Claude Code Cloak）仍在劫持 claude")
	}
	if !hasGatePathBlock(zs, o) {
		st.Issues = append(st.Issues, fmt.Sprintf("~/.zshrc 未保证 %s 居前", filepath.Dir(o.ClaudeBinPath)))
	}
	st.Integrated = wrapper
	st.InSync = len(st.Issues) == 0
	switch {
	case !wrapper:
		st.Status, st.Summary = "not_integrated", "claude 命令未经过 PeaceClaude 静态 IP 门禁"
	case !st.InSync:
		st.Status, st.Summary = "out_of_sync", strings.Join(st.Issues, "；")
	default:
		st.Status, st.Summary = "integrated", "所有终端、Orca、T3 Code 的 claude 均经 PeaceClaude 静态 IP 门禁"
	}
	if wrapper {
		st.Providers = []string{"claude"}
	}
	enrichClaudeCLIAuth(&st, cfg)
	return st
}

func restoreClaudeCLIBackup(o EnvOptions, bdir string) error {
	switch {
	case fileExists(filepath.Join(bdir, "claude.orig")):
		_ = os.Remove(o.ClaudeBinPath)
		if err := copyFile(filepath.Join(bdir, "claude.orig"), o.ClaudeBinPath); err != nil {
			return fmt.Errorf("恢复 claude 失败: %w", err)
		}
	case fileExists(filepath.Join(bdir, "claude.wrapper")):
		_ = os.Remove(o.ClaudeBinPath)
		if err := copyFile(filepath.Join(bdir, "claude.wrapper"), o.ClaudeBinPath); err != nil {
			return fmt.Errorf("恢复 claude 启动器失败: %w", err)
		}
	case fileExists(filepath.Join(bdir, "claude.symlink")):
		target, err := os.ReadFile(filepath.Join(bdir, "claude.symlink"))
		if err != nil {
			return fmt.Errorf("读取 claude.symlink 失败: %w", err)
		}
		_ = os.Remove(o.ClaudeBinPath)
		if err := os.Symlink(strings.TrimSpace(string(target)), o.ClaudeBinPath); err != nil {
			return fmt.Errorf("恢复 claude 符号链接失败: %w", err)
		}
	default:
		if fileExists(filepath.Join(bdir, "claude.absent")) {
			_ = os.Remove(o.ClaudeBinPath)
		} else if raw, err := os.ReadFile(o.ClaudeBinPath); err == nil && isPeaceWrapper(string(raw)) {
			_ = os.Remove(o.ClaudeBinPath)
		}
	}
	switch {
	case fileExists(filepath.Join(bdir, "zshrc.symlink")):
		targetRaw, err := os.ReadFile(filepath.Join(bdir, "zshrc.symlink"))
		if err != nil {
			return fmt.Errorf("读取 zshrc.symlink 失败: %w", err)
		}
		linkTarget := strings.TrimSpace(string(targetRaw))
		if fileExists(filepath.Join(bdir, "zshrc")) {
			destPath := linkTarget
			if !filepath.IsAbs(destPath) {
				destPath = filepath.Join(filepath.Dir(o.ZshrcPath), linkTarget)
			}
			if err := copyFile(filepath.Join(bdir, "zshrc"), destPath); err != nil {
				return fmt.Errorf("恢复 ~/.zshrc 符号链接目标失败: %w", err)
			}
		}
		curTarget, lerr := os.Readlink(o.ZshrcPath)
		if lerr != nil || curTarget != linkTarget {
			_ = os.Remove(o.ZshrcPath)
			if err := os.Symlink(linkTarget, o.ZshrcPath); err != nil {
				return fmt.Errorf("恢复 ~/.zshrc 符号链接失败: %w", err)
			}
		}
	case fileExists(filepath.Join(bdir, "zshrc")):
		if err := copyFile(filepath.Join(bdir, "zshrc"), o.ZshrcPath); err != nil {
			return fmt.Errorf("恢复 ~/.zshrc 失败: %w", err)
		}
	case fileExists(filepath.Join(bdir, "zshrc.absent")):
		if err := os.Remove(o.ZshrcPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("移除新建 ~/.zshrc 失败: %w", err)
		}
	}
	if !fileExists(filepath.Join(bdir, "cac.stopped.preexisting")) {
		_ = os.Remove(filepath.Join(o.CACDir, "stopped"))
	}
	return nil
}

func ApplyClaudeCLI(cfg *config.Config, opts EnvOptions) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientClaudeCLI}
	if err := sandboxGuard(o); err != nil {
		res.Message = err.Error()
		return res
	}
	pre := InspectClaudeCLI(cfg, o)
	embeddedReal := detectRealClaudePath(cfg, o)
	script := claudeWrapperScript(o, embeddedReal)

	// Read-only idempotency check before creating any backup directory.
	if pre.Integrated && pre.InSync {
		wrapperMatches := false
		if li, lerr := os.Lstat(o.ClaudeBinPath); lerr == nil && li.Mode()&os.ModeSymlink == 0 {
			if cur, rerr := os.ReadFile(o.ClaudeBinPath); rerr == nil && string(cur) == script {
				wrapperMatches = true
			}
		}
		cacOK := !fileExists(o.CACDir) || fileExists(filepath.Join(o.CACDir, "stopped"))
		zshOK := false
		zshPath := o.ZshrcPath
		if zli, zlerr := os.Lstat(o.ZshrcPath); zlerr == nil {
			if zli.Mode()&os.ModeSymlink != 0 {
				if resolved, eerr := filepath.EvalSymlinks(o.ZshrcPath); eerr == nil {
					zshPath = resolved
				} else {
					zshPath = ""
				}
			}
			if zshPath != "" {
				if zCur, zrerr := os.ReadFile(zshPath); zrerr == nil {
					zNext, c1 := commentOutCacBlock(string(zCur))
					zNext, c2 := upsertGatePathBlock(zNext, o)
					if !c1 && !c2 && zNext == string(zCur) {
						zshOK = true
					}
				}
			}
		}
		if wrapperMatches && cacOK && zshOK {
			res.OK = true
			res.Changed = false
			res.Message = "全机 claude 命令已按当前配置安全接入，无需重复修改"
			return res
		}
	}

	bdir, err := newBackupDir(ClientClaudeCLI, !pre.Integrated)
	if err != nil {
		res.Message = "创建备份目录失败: " + err.Error()
		return res
	}
	res.BackupDir = bdir

	// backup current claude (symlink target or file) and ~/.zshrc
	if li, err := os.Lstat(o.ClaudeBinPath); err == nil {
		if li.Mode()&os.ModeSymlink != 0 {
			if target, err := os.Readlink(o.ClaudeBinPath); err == nil {
				_ = os.WriteFile(filepath.Join(bdir, "claude.symlink"), []byte(target), 0o600)
			}
		} else if raw, err := os.ReadFile(o.ClaudeBinPath); err == nil {
			if !isPeaceWrapper(string(raw)) {
				_ = copyFile(o.ClaudeBinPath, filepath.Join(bdir, "claude.orig"))
			} else {
				_ = copyFile(o.ClaudeBinPath, filepath.Join(bdir, "claude.wrapper"))
			}
		}
	} else if os.IsNotExist(err) {
		_ = os.WriteFile(filepath.Join(bdir, "claude.absent"), []byte("1\n"), 0o600)
	}
	zshWritePath := o.ZshrcPath
	var zOrig []byte
	var zErr error
	if zli, lerr := os.Lstat(o.ZshrcPath); lerr == nil {
		if zli.Mode()&os.ModeSymlink != 0 {
			linkTarget, rerr := os.Readlink(o.ZshrcPath)
			if rerr != nil {
				res.Message = "读取 ~/.zshrc 符号链接失败: " + rerr.Error()
				return res
			}
			resolved, eerr := filepath.EvalSymlinks(o.ZshrcPath)
			if eerr != nil {
				res.Message = fmt.Sprintf("~/.zshrc 是悬空的符号链接（指向 %s），请先修复后再接入", linkTarget)
				return res
			}
			if err := os.WriteFile(filepath.Join(bdir, "zshrc.symlink"), []byte(linkTarget), 0o600); err != nil {
				res.Message = "记录 ~/.zshrc 符号链接目标失败: " + err.Error()
				return res
			}
			zshWritePath = resolved
		}
		zOrig, zErr = os.ReadFile(zshWritePath)
		if zErr == nil {
			if err := copyFile(zshWritePath, filepath.Join(bdir, "zshrc")); err != nil {
				res.Message = "备份 ~/.zshrc 失败: " + err.Error()
				return res
			}
		} else if !os.IsNotExist(zErr) {
			res.Message = "读取 ~/.zshrc 失败: " + zErr.Error()
			return res
		}
	} else if os.IsNotExist(lerr) {
		zErr = lerr
		_ = os.WriteFile(filepath.Join(bdir, "zshrc.absent"), []byte("1\n"), 0o600)
	} else {
		res.Message = "检查 ~/.zshrc 失败: " + lerr.Error()
		return res
	}

	rollbackOnFail := func(prefix string) ApplyResult {
		res.Changed = false
		res.OK = false
		if rerr := restoreClaudeCLIBackup(o, bdir); rerr != nil {
			res.Message = fmt.Sprintf("%s，且自动恢复写前状态失败（%v），请检查备份目录 %s", prefix, rerr, bdir)
			return res
		}
		res.Message = fmt.Sprintf("%s，已从备份 %s 自动恢复写前状态", prefix, bdir)
		return res
	}

	if cur, err := os.ReadFile(o.ClaudeBinPath); err != nil || string(cur) != script {
		if li, err := os.Lstat(o.ClaudeBinPath); err == nil && li.Mode()&os.ModeSymlink != 0 {
			_ = os.Remove(o.ClaudeBinPath)
		}
		if err := atomicWrite(o.ClaudeBinPath, []byte(script), 0o755); err != nil {
			return rollbackOnFail("写入 claude 启动器失败: " + err.Error())
		}
		res.Changed = true
	}

	if fileExists(filepath.Join(o.CACDir, "stopped")) {
		_ = os.WriteFile(filepath.Join(bdir, "cac.stopped.preexisting"), []byte("1\n"), 0o600)
	}
	if fileExists(o.CACDir) && !fileExists(filepath.Join(o.CACDir, "stopped")) {
		if err := os.WriteFile(filepath.Join(o.CACDir, "stopped"), []byte("stopped by peacegate\n"), 0o644); err == nil {
			res.Changed = true
		}
	}

	zs := string(zOrig)
	if next, changed := commentOutCacBlock(zs); changed {
		zs = next
		res.Changed = true
	}
	if next, changed := upsertGatePathBlock(zs, o); changed {
		zs = next
		res.Changed = true
	}
	if zs != string(zOrig) || os.IsNotExist(zErr) {
		if err := atomicWrite(zshWritePath, []byte(zs), 0o644); err != nil {
			return rollbackOnFail("更新 ~/.zshrc 失败: " + err.Error())
		}
	}

	verify := InspectClaudeCLI(cfg, o)
	if !verify.Integrated || !verify.InSync {
		return rollbackOnFail("接入后读回校验未通过: " + verify.Summary)
	}
	if embeddedReal == "" && !fileExists(filepath.Join(bdir, "claude.orig")) {
		res.Warnings = append(res.Warnings, "未找到原生 Claude Code 二进制（versions / Homebrew / PATH），请确认已安装 Claude Code")
	}
	res.OK = true
	res.Message = "全机 claude 命令已接入 PeaceClaude 静态 IP 门禁（已停用 cac 劫持）"
	return res
}

func RollbackClaudeCLI(opts EnvOptions) ApplyResult {
	return RollbackClaudeCLIWithConfig(nil, opts)
}

func RollbackClaudeCLIWithConfig(cfg *config.Config, opts EnvOptions) ApplyResult {
	o := opts.Resolved()
	res := ApplyResult{Client: ClientClaudeCLI}
	if err := sandboxGuard(o); err != nil {
		res.Message = err.Error()
		return res
	}
	bdir := rollbackBackupDir(ClientClaudeCLI)
	if bdir == "" {
		res.Message = "没有可回滚的备份"
		return res
	}
	res.BackupDir = bdir
	if err := restoreClaudeCLIBackup(o, bdir); err != nil {
		res.Message = err.Error()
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
	st := InspectClaudeCLI(effectiveCfg, o)
	if st.Status == "error" || (fileExists(filepath.Join(bdir, "BASELINE")) && st.Integrated) {
		res.Message = "Claude Code CLI 回滚后读回校验未通过: " + st.Summary
		return res
	}
	res.OK, res.Changed = true, true
	res.Message = "已从备份恢复 claude 命令与 ~/.zshrc（cac 停用标记已移除）"
	return res
}
