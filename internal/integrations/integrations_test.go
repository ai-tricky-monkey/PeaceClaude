package integrations

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/profile"
)

// sandbox builds an isolated HOME + PEACEGATE_HOME so tests never touch real Orca / T3 Code data.
type sandbox struct {
	t    *testing.T
	home string
	cfg  *config.Config
	opts EnvOptions
}

func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.ActiveProfile = "work"
	cfg.Shield.CorporateDomains = []string{".corp.example"}
	opts := EnvOptions{
		HomeDir:            home,
		OrcaAppPath:        filepath.Join(root, "Orca.app"),
		T3AppPaths:         []string{filepath.Join(root, "T3 Code.app")},
		SkipProcessControl: true,
	}
	return &sandbox{t: t, home: home, cfg: cfg, opts: opts}
}

func TestBuildAgentEnvShapes(t *testing.T) {
	sb := newSandbox(t)
	claude := providerEnv(sb.cfg, "claude", "America/Denver")
	cursor := providerEnv(sb.cfg, "cursor", "America/Denver")
	if len(claude) != 13 || len(cursor) != 11 {
		t.Fatalf("env sizes claude=%d cursor=%d, want 13/11", len(claude), len(cursor))
	}
	m := envToMap(claude)
	if m["HTTP_PROXY"] != "http://127.0.0.1:18897" || m["ALL_PROXY"] != "socks5h://127.0.0.1:18898" {
		t.Fatalf("unexpected proxy env: %v", m)
	}
	if !strings.Contains(m["NO_PROXY"].(string), ".corp.example") || m["TZ"] != "America/Denver" {
		t.Fatalf("NO_PROXY/TZ wrong: %v", m)
	}
	if _, ok := envToMap(cursor)["DISABLE_TELEMETRY"]; ok {
		t.Fatalf("cursor env must not touch telemetry flags")
	}
}

func TestNormalizeProvidersAndPacks(t *testing.T) {
	got, err := NormalizeProviders([]string{"GPT", "claude", "claude"})
	if err != nil || strings.Join(got, ",") != "codex,claude" {
		t.Fatalf("got %v err %v", got, err)
	}
	if _, err := NormalizeProviders([]string{"nope"}); err == nil {
		t.Fatalf("unknown provider must be rejected")
	}
	if strings.Join(RequiredPacksForProviders([]string{"codex", "antigravity"}), ",") != "openai,antigravity" {
		t.Fatalf("pack mapping wrong")
	}
}

func orcaPayloadOf(t *testing.T, o EnvOptions) (rev, payload, hash string) {
	t.Helper()
	out, err := exec.Command("sqlite3", "-batch", "-noheader", o.OrcaDBPath,
		"SELECT revision, payload, content_hash FROM profile_state_documents WHERE domain='settings';").Output()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 3)
	return parts[0], parts[1], parts[2]
}

func TestOrcaApplySyncRollback(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	if err := os.MkdirAll(filepath.Dir(o.OrcaDBPath), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := `{"keepMe":{"nested":"值 \"quoted\" <tag> & more"},"disabledTuiAgents":["kimi","claude","cursor"],"agentCmdOverrides":{"other":"x"},"agentDefaultEnv":{"goose":{}}}`
	sum := sha256.Sum256([]byte(orig))
	seed := filepath.Join(t.TempDir(), "seed.json")
	_ = os.WriteFile(seed, []byte(orig), 0o600)
	script := "CREATE TABLE profile_state_documents (domain TEXT PRIMARY KEY NOT NULL, payload TEXT NOT NULL, domain_version INTEGER NOT NULL, revision INTEGER NOT NULL, updated_at INTEGER NOT NULL, content_hash TEXT NOT NULL);" +
		"INSERT INTO profile_state_documents VALUES('settings', CAST(readfile('" + seed + "') AS TEXT), 1, 7, 1, '" + hex.EncodeToString(sum[:]) + "');"
	if out, err := exec.Command("sqlite3", o.OrcaDBPath, script).CombinedOutput(); err != nil {
		t.Skipf("sqlite3 cannot seed (readfile unsupported?): %v %s", err, out)
	}

	if st := InspectOrca(sb.cfg, sb.opts); st.Status != "not_integrated" {
		t.Fatalf("pre status=%s", st.Status)
	}
	res := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "antigravity", "cursor", "codex"}})
	if !res.OK || !res.Changed || res.BackupDir == "" {
		t.Fatalf("apply failed: %+v", res)
	}
	rev, payload, hash := orcaPayloadOf(t, o)
	if rev != "8" {
		t.Fatalf("revision=%s want 8", rev)
	}
	h := sha256.Sum256([]byte(payload))
	if hex.EncodeToString(h[:]) != hash {
		t.Fatalf("content_hash does not match payload sha256")
	}
	if !strings.Contains(payload, `"keepMe"`) || !strings.Contains(payload, "<tag>") {
		t.Fatalf("unknown fields / html chars must be preserved: %s", payload)
	}
	if strings.Contains(payload, `"claude"]`) || strings.Contains(payload, `"cursor"]`) || !strings.Contains(payload, `"kimi"`) {
		t.Fatalf("disabledTuiAgents should drop selected providers only: %s", payload)
	}
	st := InspectOrca(sb.cfg, sb.opts)
	if st.Status != "integrated" || !st.InSync || len(st.Providers) != 4 || st.BoundProfile != "work" {
		t.Fatalf("post status: %+v", st)
	}

	sb.cfg.ActiveProfile = "other"
	if st := InspectOrca(sb.cfg, sb.opts); st.Status != "out_of_sync" {
		t.Fatalf("switching profile must flag out_of_sync, got %s", st.Status)
	}
	if r := SyncOrcaProfile(sb.cfg, sb.opts, false); !r.OK || !r.Changed {
		t.Fatalf("sync failed: %+v", r)
	}
	if st := InspectOrca(sb.cfg, sb.opts); st.Status != "integrated" || st.BoundProfile != "other" {
		t.Fatalf("after sync: %+v", st)
	}

	if r := RollbackOrca(sb.opts, false); !r.OK {
		t.Fatalf("rollback failed: %+v", r)
	}
	rev2, payload2, _ := orcaPayloadOf(t, o)
	if rev2 != "7" || payload2 != orig {
		t.Fatalf("rollback must restore the pre-integration baseline, rev=%s payload=%s", rev2, payload2)
	}
}

func TestT3CodeApplySyncRollback(t *testing.T) {
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(filepath.Join(ud, "secrets"), 0o755)
	_ = os.MkdirAll(filepath.Join(o.T3HomeDir, "caches"), 0o755)
	origSettings := `{"favorites":[{"provider":"antigravity"}],"providerInstances":{"antigravity":{"driver":"antigravity","environment":[{"name":"HTTP_PROXY","value":"http://old","sensitive":false}],"displayName":"AGY"}},"idleCompaction":"onReturn"}`
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(origSettings), 0o644)
	_ = os.WriteFile(filepath.Join(ud, "shell-environment-cache.json"), []byte(`{"PATH":"/x/.cac/bin:/usr/bin"}`), 0o644)
	secret := filepath.Join(ud, "secrets", "provider-env-"+base64.RawStdEncoding.EncodeToString([]byte("antigravity"))+"-abc.bin")
	_ = os.WriteFile(secret, []byte("OLDSECRET"), 0o600)
	_ = os.WriteFile(filepath.Join(o.T3HomeDir, "caches", "cursor.json"), []byte(`{"status":"ready","auth":{"status":"authenticated"},"models":[1,2,3]}`), 0o600)
	_ = os.MkdirAll(o.T3AppPaths[0], 0o755)

	if st := InspectT3Code(sb.cfg, sb.opts); st.Status != "not_integrated" {
		t.Fatalf("pre status=%s %+v", st.Status, st)
	}
	res := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "antigravity", "cursor", "codex"}})
	if !res.OK {
		t.Fatalf("apply failed: %+v", res)
	}
	if fileExists(secret) || fileExists(filepath.Join(ud, "shell-environment-cache.json")) || fileExists(filepath.Join(o.T3HomeDir, "caches", "cursor.json")) {
		t.Fatalf("stale secrets / shell cache / provider caches must be cleared")
	}
	raw, _ := os.ReadFile(filepath.Join(ud, "settings.json"))
	s := string(raw)
	for _, want := range []string{`"favorites"`, `"idleCompaction"`, `"displayName": "AGY"`, `"binaryPath"`, `"homePath"`, `"claudeAgent"`, `"codex"`} {
		if !strings.Contains(s, want) {
			t.Fatalf("settings missing %s:\n%s", want, s)
		}
	}
	if strings.Contains(s, "http://old") {
		t.Fatalf("old proxy must be replaced")
	}
	st := InspectT3Code(sb.cfg, sb.opts)
	if st.Status != "integrated" || !st.InSync || st.BoundProfile != "work" {
		t.Fatalf("post status: %+v", st)
	}

	sb.cfg.ActiveProfile = "other"
	if st := InspectT3Code(sb.cfg, sb.opts); st.Status != "out_of_sync" {
		t.Fatalf("expected out_of_sync got %s", st.Status)
	}
	if r := SyncT3CodeProfile(sb.cfg, sb.opts, false); !r.OK {
		t.Fatalf("sync failed: %+v", r)
	}
	if st := InspectT3Code(sb.cfg, sb.opts); st.Status != "integrated" || st.BoundProfile != "other" {
		t.Fatalf("after sync: %+v", st)
	}

	if r := RollbackT3Code(sb.opts, false); !r.OK {
		t.Fatalf("rollback failed: %+v", r)
	}
	back, _ := os.ReadFile(filepath.Join(ud, "settings.json"))
	if string(back) != origSettings {
		t.Fatalf("rollback must restore baseline settings.json, got %s", back)
	}
	if b, err := os.ReadFile(secret); err != nil || string(b) != "OLDSECRET" {
		t.Fatalf("rollback must restore secrets")
	}
	if b, err := os.ReadFile(filepath.Join(o.T3HomeDir, "caches", "cursor.json")); err != nil || !strings.Contains(string(b), `"authenticated"`) {
		t.Fatalf("rollback must restore backed up caches/cursor.json, got err=%v body=%s", err, b)
	}
	if b, err := os.ReadFile(filepath.Join(ud, "shell-environment-cache.json")); err != nil || !strings.Contains(string(b), ".cac/bin") {
		t.Fatalf("rollback must preserve restored shell-environment-cache.json, got err=%v body=%s", err, b)
	}
}

func TestClaudeCLIApplyIdempotentRollback(t *testing.T) {
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	versions := filepath.Join(sb.home, ".local", "share", "claude", "versions")
	_ = os.MkdirAll(versions, 0o755)
	real := filepath.Join(versions, "2.1.0")
	_ = os.WriteFile(real, []byte("#!/bin/sh\necho real\n"), 0o755)
	_ = os.MkdirAll(filepath.Dir(o.ClaudeBinPath), 0o755)
	if err := os.Symlink(real, o.ClaudeBinPath); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(o.CACDir, 0o755)
	origZ := "export A=1\n# >>> cac — Claude Code Cloak >>>\nclaude() { echo hijack; }\n# <<< cac — Claude Code Cloak <<<\n"
	_ = os.WriteFile(o.ZshrcPath, []byte(origZ), 0o644)

	if st := InspectClaudeCLI(sb.cfg, sb.opts); st.Status != "not_integrated" {
		t.Fatalf("pre status=%s", st.Status)
	}
	r := ApplyClaudeCLI(sb.cfg, sb.opts)
	if !r.OK || !r.Changed {
		t.Fatalf("apply failed: %+v", r)
	}
	wrapper, _ := os.ReadFile(o.ClaudeBinPath)
	if !strings.Contains(string(wrapper), "PEACECLAUDE_ACTIVE") || !strings.Contains(string(wrapper), "cli -- ") {
		t.Fatalf("wrapper content wrong: %s", wrapper)
	}
	z, _ := os.ReadFile(o.ZshrcPath)
	if strings.Contains(string(z), "\nclaude() { echo hijack; }") || !strings.Contains(string(z), "# claude() { echo hijack; }") || !strings.Contains(string(z), gatePathStart) {
		t.Fatalf("zshrc not rewritten correctly:\n%s", z)
	}
	if !fileExists(filepath.Join(o.CACDir, "stopped")) {
		t.Fatalf("cac must be stopped")
	}
	if st := InspectClaudeCLI(sb.cfg, sb.opts); st.Status != "integrated" {
		t.Fatalf("post status: %+v", st)
	}
	if again := ApplyClaudeCLI(sb.cfg, sb.opts); !again.OK || again.Changed {
		t.Fatalf("second apply must be idempotent: %+v", again)
	}

	if rb := RollbackClaudeCLI(sb.opts); !rb.OK {
		t.Fatalf("rollback failed: %+v", rb)
	}
	target, err := os.Readlink(o.ClaudeBinPath)
	if err != nil || target != real {
		t.Fatalf("rollback must restore the original symlink, got %q err %v", target, err)
	}
	zb, _ := os.ReadFile(o.ZshrcPath)
	if string(zb) != origZ || fileExists(filepath.Join(o.CACDir, "stopped")) {
		t.Fatalf("rollback must restore zshrc and cac state")
	}
}

// Regression: an existing daemon test (TestDeleteActiveProfile...) switched profiles with a temp
// PEACECLAUDE_HOME and silently rewrote the developer's real Orca / T3 Code settings. Writers must
// refuse whenever the PeaceGate data dir is outside the HOME they would modify.
func TestWritersRefuseForeignConfigDir(t *testing.T) {
	sb := newSandbox(t)
	t.Setenv("PEACEGATE_HOME", filepath.Join(t.TempDir(), "elsewhere"))
	o := sb.opts.Resolved()
	_ = os.MkdirAll(filepath.Dir(o.ClaudeBinPath), 0o755)
	_ = os.WriteFile(o.ClaudeBinPath, []byte("#!/bin/sh\necho native\n"), 0o755)
	before, _ := os.ReadFile(o.ClaudeBinPath)
	for _, r := range []ApplyResult{
		ApplyClaudeCLI(sb.cfg, sb.opts),
		ApplyOrca(sb.cfg, sb.opts, ApplyOptions{}),
		ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{}),
		RollbackOrca(sb.opts, false),
		RollbackT3Code(sb.opts, false),
		RollbackClaudeCLI(sb.opts),
	} {
		if r.OK || r.Changed || !strings.Contains(r.Message, "拒绝") {
			t.Fatalf("writer must refuse outside-home data dir: %+v", r)
		}
	}
	for _, r := range SyncActiveProfile(sb.cfg, sb.opts, true) {
		if !r.OK || r.Changed {
			t.Fatalf("sync must be a no-op outside-home: %+v", r)
		}
	}
	after, _ := os.ReadFile(o.ClaudeBinPath)
	if string(before) != string(after) {
		t.Fatalf("claude binary must be untouched")
	}
}

func seedOrcaSandboxDB(t *testing.T, dbPath, payload string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(payload))
	seed := filepath.Join(t.TempDir(), "seed.json")
	if err := os.WriteFile(seed, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}
	script := "CREATE TABLE profile_state_documents (domain TEXT PRIMARY KEY NOT NULL, payload TEXT NOT NULL, domain_version INTEGER NOT NULL, revision INTEGER NOT NULL, updated_at INTEGER NOT NULL, content_hash TEXT NOT NULL);" +
		"INSERT INTO profile_state_documents VALUES('settings', CAST(readfile('" + seed + "') AS TEXT), 1, 7, 1, '" + hex.EncodeToString(sum[:]) + "');"
	if out, err := exec.Command("sqlite3", dbPath, script).CombinedOutput(); err != nil {
		t.Skipf("sqlite3 cannot seed: %v %s", err, out)
	}
}

func TestOrcaAndT3ShrinkProvidersPreservesUserEnv(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	sb := newSandbox(t)
	o := sb.opts.Resolved()

	// Seed Orca with custom non-proxy env vars & third-party agent
	orcaOrig := `{"agentDefaultEnv":{"codex":{"CUSTOM_API_TOKEN":"keep-codex"},"goose":{"GOOSE_MODEL":"custom"}},"agentCmdOverrides":{"other":"keep-cmd"}}`
	seedOrcaSandboxDB(t, o.OrcaDBPath, orcaOrig)

	// Seed T3 Code with custom non-proxy env vars & external proxy on goose
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(filepath.Join(ud, "secrets"), 0o755)
	_ = os.MkdirAll(filepath.Join(o.T3HomeDir, "caches"), 0o755)
	t3Orig := `{"providerInstances":{"codex":{"driver":"codex","enabled":true,"environment":[{"name":"CUSTOM_T3_TOKEN","value":"keep-t3","sensitive":false}]},"goose":{"driver":"goose","enabled":true,"environment":[{"name":"HTTP_PROXY","value":"http://corp-proxy:8080","sensitive":false}]}},"idleCompaction":"onReturn"}`
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(t3Orig), 0o644)

	// 1. Apply all 4 providers first
	if res := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "antigravity", "cursor", "codex"}}); !res.OK {
		t.Fatalf("orca apply 4 failed: %+v", res)
	}
	if res := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "antigravity", "cursor", "codex"}}); !res.OK {
		t.Fatalf("t3 apply 4 failed: %+v", res)
	}

	// Simulate post-apply derived files for codex & cursor in T3
	codexSecret := filepath.Join(ud, "secrets", "provider-env-"+base64.RawStdEncoding.EncodeToString([]byte("codex"))+"-new.bin")
	_ = os.WriteFile(codexSecret, []byte("CODEX_SECRET"), 0o600)
	codexCache := filepath.Join(o.T3HomeDir, "caches", "codex.json")
	_ = os.WriteFile(codexCache, []byte(`{"status":"ready"}`), 0o600)

	// 2. Shrink to only ["antigravity"] (dropping claude, cursor, codex)
	if res := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"antigravity"}}); !res.OK {
		t.Fatalf("orca shrink failed: %+v", res)
	}
	stOrca := InspectOrca(sb.cfg, sb.opts)
	if !stOrca.InSync || len(stOrca.Providers) != 1 || stOrca.Providers[0] != "antigravity" {
		t.Fatalf("orca must report only antigravity after shrink: %+v", stOrca)
	}
	_, orcaPay, _ := orcaPayloadOf(t, o)
	if !strings.Contains(orcaPay, `"CUSTOM_API_TOKEN":"keep-codex"`) || !strings.Contains(orcaPay, `"GOOSE_MODEL":"custom"`) {
		t.Fatalf("orca user non-proxy env must be preserved: %s", orcaPay)
	}
	if strings.Contains(orcaPay, `"CLAUDE_CONFIG_DIR"`) || strings.Contains(orcaPay, `"claudeOAuthUsageEnabled"`) {
		t.Fatalf("orca unselected claude overrides must be stripped: %s", orcaPay)
	}

	if res := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"antigravity"}}); !res.OK {
		t.Fatalf("t3 shrink failed: %+v", res)
	}
	stT3 := InspectT3Code(sb.cfg, sb.opts)
	if !stT3.InSync || len(stT3.Providers) != 1 || stT3.Providers[0] != "antigravity" {
		t.Fatalf("t3 must report only antigravity after shrink: %+v", stT3)
	}
	t3Raw, _ := os.ReadFile(filepath.Join(ud, "settings.json"))
	t3Str := string(t3Raw)
	if !strings.Contains(t3Str, "keep-t3") || !strings.Contains(t3Str, "http://corp-proxy:8080") {
		t.Fatalf("t3 user non-proxy env and external proxy must be preserved:\n%s", t3Str)
	}
	if fileExists(codexSecret) || fileExists(codexCache) {
		t.Fatalf("revoked codex derived secret/cache must be removed on shrink")
	}
}

func TestApplyReadbackFailAutoRollbackAndClaudeMissingZshrc(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	// 1. Orca write-fail / readback-fail auto-rollback via mock SQLiteBin wrapper
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	orcaOrig := `{"agentDefaultEnv":{"goose":{"G":"1"}}}`
	seedOrcaSandboxDB(t, o.OrcaDBPath, orcaOrig)

	// Mock sqlite3 script: pass SELECT queries, corrupt payload on UPDATE so post-write InspectOrca fails !InSync.
	realSQLite, _ := exec.LookPath("sqlite3")
	mockSQLite := filepath.Join(t.TempDir(), "mock-sqlite3.sh")
	script := fmt.Sprintf(`#!/bin/sh
if [ "$1" = "-batch" ] && [ "$2" = "-noheader" ] && [ $# -eq 4 ]; then
  exec %q "$@"
fi
# Stdin update script: tamper with payload to strip HTTP_PROXY so InspectOrca sees not_integrated
cat >/dev/null
%q -batch -noheader %q "UPDATE profile_state_documents SET payload='{\"agentDefaultEnv\":{}}', revision=revision+1 WHERE domain='settings';"
echo "1"
`, realSQLite, realSQLite, o.OrcaDBPath)
	if err := os.WriteFile(mockSQLite, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	optsMock := sb.opts
	optsMock.SQLiteBin = mockSQLite
	resOrca := ApplyOrca(sb.cfg, optsMock, ApplyOptions{Providers: []string{"claude"}})
	if resOrca.OK || resOrca.Changed || !strings.Contains(resOrca.Message, "自动恢复写前状态") {
		t.Fatalf("expected Orca readback fail auto-rollback, got %+v", resOrca)
	}
	// Verify DB was restored back to revision 7 & original payload using real sqlite3
	rev, pay, _ := orcaPayloadOf(t, o)
	if rev != "7" || pay != orcaOrig {
		t.Fatalf("expected Orca DB restored to rev=7 orig payload, got rev=%s pay=%s", rev, pay)
	}

	// 2. T3 Code Rollback cleans newly created secrets & restores caches; plus readback failure test
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(filepath.Join(ud, "secrets"), 0o755)
	_ = os.MkdirAll(filepath.Join(o.T3HomeDir, "caches"), 0o755)
	t3Orig := `{"providerInstances":{}}`
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(t3Orig), 0o644)
	_ = os.WriteFile(filepath.Join(o.T3HomeDir, "caches", "claudeAgent.json"), []byte(`{"status":"ready"}`), 0o600)
	if r := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}}); !r.OK {
		t.Fatalf("t3 apply failed: %+v", r)
	}
	// Create a new secret file after Apply
	postSecret := filepath.Join(ud, "secrets", "provider-env-"+base64.RawStdEncoding.EncodeToString([]byte("claudeAgent"))+"-post.bin")
	_ = os.WriteFile(postSecret, []byte("POST_SECRET"), 0o600)
	if rb := RollbackT3Code(sb.opts, false); !rb.OK {
		t.Fatalf("t3 rollback failed: %+v", rb)
	}
	if fileExists(postSecret) {
		t.Fatalf("t3 rollback must remove newly created provider-env-*.bin")
	}
	if !fileExists(filepath.Join(o.T3HomeDir, "caches", "claudeAgent.json")) {
		t.Fatalf("t3 rollback must restore backed up caches/claudeAgent.json")
	}

	// 3. Claude CLI without pre-existing ~/.zshrc: apply creates zshrc + zshrc.absent, rollback removes it.
	sb2 := newSandbox(t)
	o2 := sb2.opts.Resolved()
	if fileExists(o2.ZshrcPath) {
		t.Fatalf("zshrc should not exist initially")
	}
	rCLI := ApplyClaudeCLI(sb2.cfg, sb2.opts)
	if !rCLI.OK || !rCLI.Changed || !fileExists(o2.ZshrcPath) {
		t.Fatalf("claude cli apply failed: %+v", rCLI)
	}
	rbCLI := RollbackClaudeCLI(sb2.opts)
	if !rbCLI.OK || fileExists(o2.ZshrcPath) || fileExists(o2.ClaudeBinPath) {
		t.Fatalf("claude cli rollback must remove newly created zshrc & wrapper, ok=%v zshrc=%v bin=%v",
			rbCLI.OK, fileExists(o2.ZshrcPath), fileExists(o2.ClaudeBinPath))
	}
}

func TestBoundProfileValidationAndSQLiteResolution(t *testing.T) {
	sb := newSandbox(t)
	if _, err := profile.Ensure(sb.cfg, "work", ""); err != nil {
		t.Fatal(err)
	}
	validDir := filepath.Join(config.ProfilesDir(), "work", "claude-config")
	if b, ok := extractBoundProfile(validDir); !ok || b != "work" {
		t.Fatalf("expected (work, true), got (%q, %v)", b, ok)
	}
	for _, bad := range []string{
		"",
		".",
		"/Users/alice/.claude",
		filepath.Join(config.ProfilesDir(), "..", "escape", "claude-config"),
		filepath.Join(config.ProfilesDir(), "work", "desktop-data"),
		"relative/profiles/work/claude-config",
	} {
		if b, ok := extractBoundProfile(bad); ok || b != "" {
			t.Fatalf("expected invalid bound dir %q rejected, got (%q, %v)", bad, b, ok)
		}
	}

	// orcaProviderState & t3State must never report "." or parent dir name on malformed CLAUDE_CONFIG_DIR
	badSettings := map[string]any{
		"agentDefaultEnv": map[string]any{
			"claude": map[string]any{
				"HTTP_PROXY":        sb.cfg.HTTPProxyURL(),
				"CLAUDE_CONFIG_DIR": "/Users/alice/.claude",
			},
		},
	}
	_, issues, bound, _ := orcaProviderState(badSettings, sb.cfg, sb.opts.Resolved().ClaudeBinPath, validDir)
	if bound != "" || len(issues) == 0 {
		t.Fatalf("expected empty bound and issues for malformed orca dir, got bound=%q issues=%v", bound, issues)
	}

	// SQLiteBin resolution
	custom := (EnvOptions{SQLiteBin: "/custom/sqlite3"}).Resolved()
	if custom.SQLiteBin != "/custom/sqlite3" {
		t.Fatalf("custom SQLiteBin must be preserved, got %q", custom.SQLiteBin)
	}
	def := (EnvOptions{}).Resolved()
	if fi, err := os.Stat("/usr/bin/sqlite3"); err == nil && !fi.IsDir() {
		if def.SQLiteBin != "/usr/bin/sqlite3" {
			t.Fatalf("expected default SQLiteBin /usr/bin/sqlite3, got %q", def.SQLiteBin)
		}
	}
}

func TestSyncClientProfileScoped(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	seedOrcaSandboxDB(t, o.OrcaDBPath, `{}`)
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(ud, 0o755)
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(`{}`), 0o644)

	if r := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}}); !r.OK {
		t.Fatal(r.Message)
	}
	if r := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}}); !r.OK {
		t.Fatal(r.Message)
	}

	// Switch active profile to "other" and sync ONLY Orca
	sb.cfg.ActiveProfile = "other"
	resOrca := SyncClientProfile(sb.cfg, sb.opts, ClientOrca, false)
	if !resOrca.OK || !resOrca.Changed {
		t.Fatalf("SyncClientProfile(orca) failed: %+v", resOrca)
	}
	if st := InspectOrca(sb.cfg, sb.opts); st.BoundProfile != "other" || !st.InSync {
		t.Fatalf("orca should be synced to other: %+v", st)
	}
	if st := InspectT3Code(sb.cfg, sb.opts); st.BoundProfile != "work" || st.InSync {
		t.Fatalf("t3code must remain at work when only orca synced: %+v", st)
	}

	resT3 := SyncClientProfile(sb.cfg, sb.opts, ClientT3Code, false)
	if !resT3.OK || !resT3.Changed {
		t.Fatalf("SyncClientProfile(t3code) failed: %+v", resT3)
	}
	if st := InspectT3Code(sb.cfg, sb.opts); st.BoundProfile != "other" || !st.InSync {
		t.Fatalf("t3code should now be synced to other: %+v", st)
	}
	if resCLI := SyncClientProfile(sb.cfg, sb.opts, ClientClaudeCLI, false); !resCLI.OK {
		t.Fatalf("SyncClientProfile(claude_cli) unexpected error: %+v", resCLI)
	}
}

func TestOrcaRevisionConflictPreservesConcurrentCommit(t *testing.T) {
	realSQLite := (EnvOptions{}).Resolved().SQLiteBin
	if _, err := exec.LookPath(realSQLite); err != nil {
		t.Skip("sqlite3 CLI not available")
	}

	// 1. ApplyOrca concurrent revision conflict must NOT clobber concurrent writer's commit with backup.
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	origPayload := `{"agentDefaultEnv":{"goose":{"G":"v1"}}}`
	seedOrcaSandboxDB(t, o.OrcaDBPath, origPayload)
	// Enable WAL mode to match real Orca DB behavior.
	if out, err := exec.Command(realSQLite, o.OrcaDBPath, "PRAGMA journal_mode=WAL;").CombinedOutput(); err != nil {
		t.Fatalf("enable WAL: %v %s", err, out)
	}

	concurrentPayload := `{"agentDefaultEnv":{"goose":{"G":"v2"}},"concurrentCommit":"must-survive-apply"}`
	concurrentSum := sha256.Sum256([]byte(concurrentPayload))
	concurrentSeed := filepath.Join(t.TempDir(), "concurrent_apply.json")
	if err := os.WriteFile(concurrentSeed, []byte(concurrentPayload), 0o600); err != nil {
		t.Fatal(err)
	}

	mockSQLite := filepath.Join(t.TempDir(), "concurrent-sqlite3.sh")
	script := fmt.Sprintf(`#!/bin/sh
if [ "$1" = "-batch" ] && [ "$2" = "-noheader" ] && [ $# -eq 4 ]; then
  exec %q "$@"
fi
# Intercept writeOrcaSettings stdin SQL: first commit a concurrent writer update advancing revision 7 -> 8,
# then execute writeOrcaSettings's real SQL against the DB so SQLite itself sees revision conflict (changes()=0).
%q -batch -noheader %q "UPDATE profile_state_documents SET payload=CAST(readfile('%s') AS TEXT), revision=revision+1, content_hash='%s' WHERE domain='settings';"
exec %q "$@"
`, realSQLite, realSQLite, o.OrcaDBPath, concurrentSeed, hex.EncodeToString(concurrentSum[:]), realSQLite)
	if err := os.WriteFile(mockSQLite, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	optsMock := sb.opts
	optsMock.SQLiteBin = mockSQLite
	res := ApplyOrca(sb.cfg, optsMock, ApplyOptions{Providers: []string{"claude"}})
	if res.OK || res.Changed || !strings.Contains(res.Message, "revision 冲突") {
		t.Fatalf("expected ApplyOrca revision conflict error, got %+v", res)
	}
	if res.BackupDir != "" {
		t.Fatalf("expected uncommitted conflict backup dir cleaned up, got %q", res.BackupDir)
	}
	rev, pay, _ := orcaPayloadOf(t, o)
	if rev != "8" || pay != concurrentPayload {
		t.Fatalf("ApplyOrca conflict clobbered concurrent commit! got rev=%s pay=%s, want rev=8 pay=%s", rev, pay, concurrentPayload)
	}

	// 2. SyncOrcaProfile concurrent revision conflict must ALSO preserve concurrent writer's commit.
	sb2 := newSandbox(t)
	o2 := sb2.opts.Resolved()
	seedOrcaSandboxDB(t, o2.OrcaDBPath, origPayload)
	if r := ApplyOrca(sb2.cfg, sb2.opts, ApplyOptions{Providers: []string{"claude"}}); !r.OK {
		t.Fatalf("initial ApplyOrca failed: %+v", r)
	}
	sb2.cfg.ActiveProfile = "other"

	// Build a valid integrated payload committed concurrently right before SyncOrcaProfile writes.
	concurrentSyncCfg := *sb2.cfg
	concurrentSyncCfg.ActiveProfile = "concurrent-profile"
	concurrentSyncPayload := fmt.Sprintf(`{"agentDefaultEnv":{"claude":{"HTTP_PROXY":%q,"CLAUDE_CONFIG_DIR":%q}},"agentCmdOverrides":{"claude":%q},"concurrentSync":"must-survive-sync"}`,
		concurrentSyncCfg.HTTPProxyURL(), ClaudeConfigDir(&concurrentSyncCfg), o2.ClaudeBinPath)
	syncSum := sha256.Sum256([]byte(concurrentSyncPayload))
	syncSeed := filepath.Join(t.TempDir(), "concurrent_sync.json")
	if err := os.WriteFile(syncSeed, []byte(concurrentSyncPayload), 0o600); err != nil {
		t.Fatal(err)
	}

	mockSQLiteSync := filepath.Join(t.TempDir(), "concurrent-sync-sqlite3.sh")
	syncScript := fmt.Sprintf(`#!/bin/sh
if [ "$1" = "-batch" ] && [ "$2" = "-noheader" ] && [ $# -eq 4 ]; then
  exec %q "$@"
fi
%q -batch -noheader %q "UPDATE profile_state_documents SET payload=CAST(readfile('%s') AS TEXT), revision=revision+1, content_hash='%s' WHERE domain='settings';"
exec %q "$@"
`, realSQLite, realSQLite, o2.OrcaDBPath, syncSeed, hex.EncodeToString(syncSum[:]), realSQLite)
	if err := os.WriteFile(mockSQLiteSync, []byte(syncScript), 0o755); err != nil {
		t.Fatal(err)
	}

	optsSyncMock := sb2.opts
	optsSyncMock.SQLiteBin = mockSQLiteSync
	syncRes := SyncOrcaProfile(sb2.cfg, optsSyncMock, false)
	if syncRes.OK || syncRes.Changed || !strings.Contains(syncRes.Message, "revision 冲突") {
		t.Fatalf("expected SyncOrcaProfile revision conflict error, got %+v", syncRes)
	}
	rev2, pay2, _ := orcaPayloadOf(t, o2)
	if rev2 != "9" || pay2 != concurrentSyncPayload {
		t.Fatalf("SyncOrcaProfile conflict clobbered concurrent commit! got rev=%s pay=%s, want rev=9 pay=%s", rev2, pay2, concurrentSyncPayload)
	}
}

func TestDecodeJSONMapStrictValidation(t *testing.T) {
	badInputs := [][]byte{
		[]byte(`null`),
		[]byte(`[]`),
		[]byte(`"hello"`),
		[]byte(`123`),
		[]byte(``),
		[]byte(`{"a":1} trailing`),
		[]byte(`{"a":1}{"b":2}`),
	}
	for _, raw := range badInputs {
		if m, err := decodeJSONMap(raw); err == nil || m != nil {
			t.Fatalf("expected decodeJSONMap(%q) to fail, got m=%v err=%v", string(raw), m, err)
		}
	}
	m, err := decodeJSONMap([]byte(`{"ok":true,"big":9007199254740993}`))
	if err != nil || m == nil || fmt.Sprint(m["big"]) != "9007199254740993" {
		t.Fatalf("expected valid object decoded with json.Number, got m=%v err=%v", m, err)
	}
}

func TestIsPeaceProxyEnvMapPreservesUserLocalProxy(t *testing.T) {
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(ud, 0o755)

	// User pre-configured Clash/local proxy on 127.0.0.1:7890/7891 for codex.
	userCodexProxy := map[string]any{
		"HTTP_PROXY":  "http://127.0.0.1:7890",
		"HTTPS_PROXY": "http://127.0.0.1:7890",
		"ALL_PROXY":   "socks5h://127.0.0.1:7891",
		"NO_PROXY":    "127.0.0.1,localhost,::1,.local",
		"CUSTOM":      "keep-me",
	}
	if isPeaceProxyEnvMap(userCodexProxy, sb.cfg) {
		t.Fatal("isPeaceProxyEnvMap must NOT match user's non-PeaceGate 127.0.0.1:7890 proxy")
	}

	t3Seed := `{"providerInstances":{"codex":{"driver":"codex","enabled":true,"environment":[{"name":"HTTP_PROXY","value":"http://127.0.0.1:7890","sensitive":false},{"name":"HTTPS_PROXY","value":"http://127.0.0.1:7890","sensitive":false},{"name":"ALL_PROXY","value":"socks5h://127.0.0.1:7891","sensitive":false},{"name":"NO_PROXY","value":"127.0.0.1,localhost,::1,.local","sensitive":false},{"name":"CUSTOM","value":"keep-me","sensitive":false}]}}}`
	if err := os.WriteFile(filepath.Join(ud, "settings.json"), []byte(t3Seed), 0o644); err != nil {
		t.Fatal(err)
	}

	// Apply ONLY claude -> codex's 127.0.0.1:7890 proxy MUST stay completely intact!
	if res := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}}); !res.OK {
		t.Fatalf("ApplyT3Code(claude) failed: %+v", res)
	}
	raw, _ := os.ReadFile(filepath.Join(ud, "settings.json"))
	if !strings.Contains(string(raw), "http://127.0.0.1:7890") || !strings.Contains(string(raw), "socks5h://127.0.0.1:7891") || !strings.Contains(string(raw), "keep-me") {
		t.Fatalf("user's local proxy on unselected codex was wiped!\n%s", string(raw))
	}

	// Also test Orca preserves unselected user's 127.0.0.1:7890 proxy.
	if _, err := exec.LookPath("sqlite3"); err == nil {
		orcaSeed := `{"agentDefaultEnv":{"codex":{"HTTP_PROXY":"http://127.0.0.1:7890","HTTPS_PROXY":"http://127.0.0.1:7890","ALL_PROXY":"socks5h://127.0.0.1:7891","NO_PROXY":"127.0.0.1,localhost,::1,.local"}}}`
		seedOrcaSandboxDB(t, o.OrcaDBPath, orcaSeed)
		if res := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}}); !res.OK {
			t.Fatalf("ApplyOrca(claude) failed: %+v", res)
		}
		_, pay, _ := orcaPayloadOf(t, o)
		if !strings.Contains(pay, "http://127.0.0.1:7890") || !strings.Contains(pay, "socks5h://127.0.0.1:7891") {
			t.Fatalf("Orca wiped user's local proxy on unselected codex!\n%s", pay)
		}
	}
}

func TestInspectOrcaAndT3DetectPartialEnvMissing(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	seedOrcaSandboxDB(t, o.OrcaDBPath, `{}`)
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(ud, 0o755)
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(`{}`), 0o644)

	if r := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "antigravity"}}); !r.OK {
		t.Fatal(r.Message)
	}
	if r := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "antigravity"}}); !r.OK {
		t.Fatal(r.Message)
	}

	// Tamper T3: delete ALL_PROXY, HTTPS_PROXY, NO_PROXY, TZ from antigravity while leaving HTTP_PROXY.
	rawT3, _ := os.ReadFile(filepath.Join(ud, "settings.json"))
	mT3, _ := decodeJSONMap(rawT3)
	agInst := asMap(asMap(mT3["providerInstances"])["antigravity"])
	agInst["environment"] = filterT3EnvList(agInst["environment"], map[string]bool{
		"ALL_PROXY": true, "HTTPS_PROXY": true, "NO_PROXY": true, "TZ": true,
	})
	asMap(mT3["providerInstances"])["antigravity"] = agInst
	outT3, _ := encodeJSON(mT3, true)
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), outT3, 0o644)

	stT3 := InspectT3Code(sb.cfg, sb.opts)
	if stT3.InSync || stT3.Status != "out_of_sync" {
		t.Fatalf("T3 inspect must report out_of_sync when ALL_PROXY/HTTPS_PROXY/NO_PROXY/TZ missing, got %+v", stT3)
	}
	joinedT3 := strings.Join(stT3.Issues, " | ")
	for _, key := range []string{"HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "TZ"} {
		if !strings.Contains(joinedT3, key) {
			t.Fatalf("T3 issues missing %s: %v", key, stT3.Issues)
		}
	}

	// Tamper Orca: delete ALL_PROXY, HTTPS_PROXY, NO_PROXY, TZ from antigravity while leaving HTTP_PROXY.
	doc, err := readOrcaSettings(o)
	if err != nil {
		t.Fatal(err)
	}
	mOrca, _ := decodeJSONMap(doc.Payload)
	agEnv := asMap(asMap(mOrca["agentDefaultEnv"])["antigravity"])
	for _, k := range []string{"ALL_PROXY", "HTTPS_PROXY", "NO_PROXY", "TZ"} {
		delete(agEnv, k)
	}
	asMap(mOrca["agentDefaultEnv"])["antigravity"] = agEnv
	outOrca, _ := encodeJSON(mOrca, false)
	if err := writeOrcaSettings(o, doc, outOrca); err != nil {
		t.Fatal(err)
	}

	stOrca := InspectOrca(sb.cfg, sb.opts)
	if stOrca.InSync || stOrca.Status != "out_of_sync" {
		t.Fatalf("Orca inspect must report out_of_sync when ALL_PROXY/HTTPS_PROXY/NO_PROXY/TZ missing, got %+v", stOrca)
	}
	joinedOrca := strings.Join(stOrca.Issues, " | ")
	for _, key := range []string{"HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "TZ"} {
		if !strings.Contains(joinedOrca, key) {
			t.Fatalf("Orca issues missing %s: %v", key, stOrca.Issues)
		}
	}
}

func TestCorruptBackupDoesNotDestroyHealthyStateAndRollbackRestartsRunningApp(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	sb := newSandbox(t)
	o := sb.opts.Resolved()

	// Setup shim directory for pgrep / osascript / open to simulate running apps & verify restart on failure.
	shimDir := t.TempDir()
	openLog := filepath.Join(t.TempDir(), "open.log")
	pgrepState := filepath.Join(t.TempDir(), "running")
	_ = os.WriteFile(pgrepState, []byte("1"), 0o644)
	_ = os.WriteFile(filepath.Join(shimDir, "pgrep"), []byte(fmt.Sprintf("#!/bin/sh\n[ -f %q ]\n", pgrepState)), 0o755)
	_ = os.WriteFile(filepath.Join(shimDir, "osascript"), []byte(fmt.Sprintf("#!/bin/sh\nrm -f %q\n", pgrepState)), 0o755)
	_ = os.WriteFile(filepath.Join(shimDir, "open"), []byte(fmt.Sprintf("#!/bin/sh\necho \"$@\" >> %q\n", openLog)), 0o755)
	t.Setenv("PATH", shimDir+":"+os.Getenv("PATH"))

	// Create fake .app dirs so anyAppRunning / appRunning finds them.
	_ = os.MkdirAll(o.OrcaAppPath, 0o755)
	_ = os.MkdirAll(o.T3AppPaths[0], 0o755)

	// 1. Orca: apply, then corrupt backup DB, then RollbackOrca with SkipProcessControl=false.
	seedOrcaSandboxDB(t, o.OrcaDBPath, `{"keep":"orca-healthy"}`)
	resO := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}})
	if !resO.OK || resO.BackupDir == "" {
		t.Fatalf("initial Orca apply failed: %+v", resO)
	}
	// Truncate/corrupt backup DB file.
	if err := os.WriteFile(filepath.Join(resO.BackupDir, filepath.Base(o.OrcaDBPath)), []byte("NOT_SQLITE_CORRUPT"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Re-mark running before rollback.
	_ = os.WriteFile(pgrepState, []byte("1"), 0o644)
	optsLive := sb.opts
	optsLive.SkipProcessControl = false
	rbO := RollbackOrca(optsLive, true)
	if rbO.OK || !rbO.Restarted {
		t.Fatalf("expected corrupt Orca rollback to fail AND attempt app restart, got %+v", rbO)
	}
	// Healthy production Orca DB must remain intact and inspectable!
	if st := InspectOrca(sb.cfg, sb.opts); st.Status != "integrated" || !st.InSync {
		t.Fatalf("corrupt Orca backup must NOT destroy healthy production DB, got %+v", st)
	}

	// 2. T3 Code: apply, then corrupt backup settings.json, then RollbackT3Code.
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(ud, 0o755)
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(`{"keep":"t3-healthy"}`), 0o644)
	resT3 := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude"}})
	if !resT3.OK || resT3.BackupDir == "" {
		t.Fatalf("initial T3 apply failed: %+v", resT3)
	}
	if err := os.WriteFile(filepath.Join(resT3.BackupDir, "settings.json"), []byte(`null`), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(pgrepState, []byte("1"), 0o644)
	rbT3 := RollbackT3Code(optsLive, true)
	if rbT3.OK || !rbT3.Restarted {
		t.Fatalf("expected corrupt T3 rollback to fail AND attempt app restart, got %+v", rbT3)
	}
	if st := InspectT3Code(sb.cfg, sb.opts); st.Status != "integrated" || !st.InSync {
		t.Fatalf("corrupt T3 backup must NOT destroy healthy production settings, got %+v", st)
	}
	openRaw, _ := os.ReadFile(openLog)
	if !strings.Contains(string(openRaw), o.OrcaAppPath) || !strings.Contains(string(openRaw), o.T3AppPaths[0]) {
		t.Fatalf("expected open called for both Orca and T3 Code after failed rollback, log=%q", string(openRaw))
	}
}

func TestClaudeCLISingleQuoteHomeZshrcSymlinkAndCustomBinPath(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "bob's home")
	t.Setenv("PEACEGATE_HOME", filepath.Join(home, ".peaceclaude"))
	_ = os.MkdirAll(home, 0o755)

	// Dotfiles symlink for ~/.zshrc
	dotfilesDir := filepath.Join(root, "dotfiles")
	_ = os.MkdirAll(dotfilesDir, 0o755)
	dotZshrc := filepath.Join(dotfilesDir, "my.zshrc")
	origZsh := "export MY_VAR=hello\n"
	if err := os.WriteFile(dotZshrc, []byte(origZsh), 0o644); err != nil {
		t.Fatal(err)
	}
	zshrcLink := filepath.Join(home, ".zshrc")
	if err := os.Symlink(dotZshrc, zshrcLink); err != nil {
		t.Fatal(err)
	}

	// Custom ClaudeBinPath + fake real claude in another PATH directory (simulating Homebrew/npm without versions/*)
	customBinDir := filepath.Join(home, "custom_bin")
	customClaudeBin := filepath.Join(customBinDir, "claude")
	_ = os.MkdirAll(customBinDir, 0o755)

	brewSimDir := filepath.Join(root, "brew_bin")
	_ = os.MkdirAll(brewSimDir, 0o755)
	brewClaude := filepath.Join(brewSimDir, "claude")
	if err := os.WriteFile(brewClaude, []byte("#!/bin/sh\necho \"FROM_BREW:$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", customBinDir+":"+brewSimDir+":"+os.Getenv("PATH"))

	cfg := config.Default()
	opts := EnvOptions{
		HomeDir:            home,
		ClaudeBinPath:      customClaudeBin,
		ZshrcPath:          zshrcLink,
		PeaceBinPath:       "/bin/echo",
		SkipProcessControl: true,
	}

	res := ApplyClaudeCLI(cfg, opts)
	if !res.OK || !res.Changed {
		t.Fatalf("ApplyClaudeCLI with single-quote HOME & symlink zshrc failed: %+v", res)
	}

	// 1. bash -n on generated wrapper must pass!
	if out, err := exec.Command("bash", "-n", customClaudeBin).CombinedOutput(); err != nil {
		t.Fatalf("bash -n failed on generated wrapper: %v\n%s", err, out)
	}

	// 2. PEACECLAUDE_ACTIVE=1 must resolve and execute the fallback real claude without versions/*.
	cmd := exec.Command(customClaudeBin, "--version")
	cmd.Env = append(os.Environ(), "PEACECLAUDE_ACTIVE=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "FROM_BREW:--version") {
		t.Fatalf("wrapper with PEACECLAUDE_ACTIVE=1 failed to execute fallback real claude: err=%v out=%q", err, string(out))
	}

	// 3. ~/.zshrc must STILL be a symlink pointing to dotZshrc, and dotZshrc must inject custom_bin (NOT ~/.local/bin).
	li, err := os.Lstat(zshrcLink)
	if err != nil || li.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("ApplyClaudeCLI destroyed ~/.zshrc symlink! lstat=%v err=%v", li, err)
	}
	linkTarget, _ := os.Readlink(zshrcLink)
	if linkTarget != dotZshrc {
		t.Fatalf("~/.zshrc symlink target changed: got %q want %q", linkTarget, dotZshrc)
	}
	dotAfter, _ := os.ReadFile(dotZshrc)
	if !strings.Contains(string(dotAfter), customBinDir) || strings.Contains(string(dotAfter), "$HOME/.local/bin") {
		t.Fatalf("expected customBinDir %q in zshrc instead of hardcoded ~/.local/bin:\n%s", customBinDir, string(dotAfter))
	}

	// 4. Rollback must preserve ~/.zshrc as a symlink and restore dotZshrc content.
	rb := RollbackClaudeCLI(opts)
	if !rb.OK {
		t.Fatalf("RollbackClaudeCLI failed: %+v", rb)
	}
	liAfter, err := os.Lstat(zshrcLink)
	if err != nil || liAfter.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("RollbackClaudeCLI failed to preserve ~/.zshrc symlink! lstat=%v err=%v", liAfter, err)
	}
	dotRestored, _ := os.ReadFile(dotZshrc)
	if string(dotRestored) != origZsh {
		t.Fatalf("RollbackClaudeCLI did not restore symlink target content: got %q want %q", string(dotRestored), origZsh)
	}
	if slices.Contains(InspectClaudeCLI(cfg, opts).Providers, "claude") {
		t.Fatal("expected claude wrapper removed after rollback")
	}
}

func TestClaudeWrapperIsRealClaudeAndTrailingSlashPath(t *testing.T) {
	sb := newSandbox(t)
	o := sb.opts.Resolved()
	binDir := filepath.Dir(o.ClaudeBinPath)
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Ensure no real claude is discovered during wrapper generation.
	t.Setenv("PATH", binDir+"/:/usr/bin:/bin")

	opts := sb.opts
	opts.PeaceBinPath = "/bin/echo"
	res := ApplyClaudeCLI(sb.cfg, opts)
	if !res.OK || !res.Changed {
		t.Fatalf("ApplyClaudeCLI failed: %+v", res)
	}
	wrapperRaw, err := os.ReadFile(o.ClaudeBinPath)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("bash", "-n", o.ClaudeBinPath).CombinedOutput(); err != nil {
		t.Fatalf("bash -n failed on wrapper: %v\n%s", err, out)
	}

	// Extract _is_real_claude function definition from the generated wrapper and test it directly.
	wrapperStr := string(wrapperRaw)
	fnStart := strings.Index(wrapperStr, "_is_real_claude()")
	fnEnd := strings.Index(wrapperStr, "if [[ \"${PEACECLAUDE_ACTIVE:-}\"")
	if fnStart < 0 || fnEnd <= fnStart {
		t.Fatalf("failed to locate _is_real_claude in wrapper:\n%s", wrapperStr)
	}
	fnDef := wrapperStr[fnStart:fnEnd]

	// Prepare test candidates:
	// 1) generated wrapper itself
	// 2) wrapper with >600 bytes padding before PEACECLAUDE_ACTIVE (beyond legacy 512-byte head)
	// 3) file bearing only "PeaceGate Fail-Closed launcher" marker
	// 4) real claude binary stub
	paddedWrapper := filepath.Join(t.TempDir(), "padded-claude")
	paddedContent := "#!/usr/bin/env bash\n" + strings.Repeat("# padding-line-for-head-window-test\n", 20) + "PEACECLAUDE_ACTIVE=1\n"
	if err := os.WriteFile(paddedWrapper, []byte(paddedContent), 0o755); err != nil {
		t.Fatal(err)
	}
	markerOnly := filepath.Join(t.TempDir(), "marker-only-claude")
	if err := os.WriteFile(markerOnly, []byte("#!/usr/bin/env bash\n# PeaceGate Fail-Closed launcher\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(t.TempDir(), "real_bin")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realClaude := filepath.Join(realDir, "claude")
	if err := os.WriteFile(realClaude, []byte("#!/bin/sh\necho \"REAL_CLAUDE:$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	runIsReal := func(cand string) int {
		cmd := exec.Command("bash", "-c", fnDef+"\n_is_real_claude \"$1\"", "bash", cand)
		err := cmd.Run()
		if err == nil {
			return 0
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		t.Fatalf("unexpected error running _is_real_claude(%q): %v", cand, err)
		return -1
	}

	if code := runIsReal(o.ClaudeBinPath); code == 0 {
		t.Fatalf("_is_real_claude must reject generated PeaceGate wrapper itself (got exit 0)")
	}
	if code := runIsReal(paddedWrapper); code == 0 {
		t.Fatalf("_is_real_claude must reject wrapper with PEACECLAUDE_ACTIVE beyond 512 bytes (got exit 0)")
	}
	if code := runIsReal(markerOnly); code == 0 {
		t.Fatalf("_is_real_claude must reject wrapper with PeaceGate Fail-Closed launcher marker (got exit 0)")
	}
	if code := runIsReal(realClaude); code != 0 {
		t.Fatalf("_is_real_claude must accept real claude binary, got exit %d", code)
	}

	// Trailing-slash PATH without real claude must exit 1 safely without self-recursion.
	// Also place a duplicate copy of the wrapper in another PATH dir to prove _is_real_claude blocks fallback to another wrapper.
	dupDir := filepath.Join(t.TempDir(), "dup_bin")
	if err := os.MkdirAll(dupDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dupDir, "claude"), wrapperRaw, 0o755); err != nil {
		t.Fatal(err)
	}

	_, errBrew := os.Stat("/opt/homebrew/bin/claude")
	_, errUsr := os.Stat("/usr/local/bin/claude")
	if os.IsNotExist(errBrew) && os.IsNotExist(errUsr) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmdNoReal := exec.CommandContext(ctx, o.ClaudeBinPath, "--version")
		cmdNoReal.Env = []string{
			"HOME=" + sb.home,
			"PEACECLAUDE_ACTIVE=1",
			"PATH=" + binDir + "/:" + dupDir + "/:/usr/bin:/bin",
		}
		out, err := cmdNoReal.CombinedOutput()
		if ctx.Err() == context.DeadlineExceeded {
			t.Fatalf("wrapper entered infinite recursion on trailing-slash PATH! output=%q", string(out))
		}
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			t.Fatalf("expected exit code 1 when no real claude exists, got err=%v out=%q", err, string(out))
		}
		if !strings.Contains(string(out), "real claude binary not found") {
			t.Fatalf("expected 'real claude binary not found' message, got %q", string(out))
		}
	}

	// Trailing-slash PATH with a real claude binary must skip wrapper dir and exec the real binary.
	ctxReal, cancelReal := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelReal()
	cmdReal := exec.CommandContext(ctxReal, o.ClaudeBinPath, "--version")
	cmdReal.Env = []string{
		"HOME=" + sb.home,
		"PEACECLAUDE_ACTIVE=1",
		"PATH=" + binDir + "/:" + realDir + "/:/usr/bin:/bin",
	}
	outReal, errReal := cmdReal.CombinedOutput()
	if errReal != nil || !strings.Contains(string(outReal), "REAL_CLAUDE:--version") {
		t.Fatalf("wrapper failed to resolve real claude with trailing-slash PATH: err=%v out=%q", errReal, string(outReal))
	}
}

func TestWorkbenchesStrictIdempotencyAndCLIAuthAndCodexProfile(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI not available")
	}
	t.Setenv("PEACECLAUDE_DISABLE_KEYCHAIN", "1")
	sb := newSandbox(t)
	o := sb.opts.Resolved()

	// Seed Orca DB
	if err := os.MkdirAll(filepath.Dir(o.OrcaDBPath), 0o755); err != nil {
		t.Fatal(err)
	}
	origOrca := `{"agentDefaultEnv":{}}`
	sum := sha256.Sum256([]byte(origOrca))
	seed := filepath.Join(t.TempDir(), "seed-idem.json")
	_ = os.WriteFile(seed, []byte(origOrca), 0o600)
	script := "CREATE TABLE profile_state_documents (domain TEXT PRIMARY KEY NOT NULL, payload TEXT NOT NULL, domain_version INTEGER NOT NULL, revision INTEGER NOT NULL, updated_at INTEGER NOT NULL, content_hash TEXT NOT NULL);" +
		"INSERT INTO profile_state_documents VALUES('settings', CAST(readfile('" + seed + "') AS TEXT), 1, 3, 1, '" + hex.EncodeToString(sum[:]) + "');"
	if out, err := exec.Command("sqlite3", o.OrcaDBPath, script).CombinedOutput(); err != nil {
		t.Skipf("sqlite3 cannot seed: %v %s", err, out)
	}

	// Seed T3 Code settings
	ud := filepath.Join(o.T3HomeDir, "userdata")
	_ = os.MkdirAll(ud, 0o755)
	_ = os.WriteFile(filepath.Join(ud, "settings.json"), []byte(`{"providerInstances":{}}`), 0o644)

	// Seed Claude CLI wrapper target + .zshrc
	realDir := filepath.Join(t.TempDir(), "real_claude_bin")
	_ = os.MkdirAll(realDir, 0o755)
	realClaude := filepath.Join(realDir, "claude")
	_ = os.WriteFile(realClaude, []byte("#!/bin/sh\necho real\n"), 0o755)
	sb.cfg.Binaries.ClaudeCLIPath = realClaude
	_ = os.WriteFile(o.ClaudeBinPath, []byte("#!/bin/sh\necho orig\n"), 0o755)
	_ = os.MkdirAll(filepath.Dir(o.ClaudeBinPath), 0o755)
	_ = os.WriteFile(o.ClaudeBinPath, []byte("#!/bin/sh\necho orig\n"), 0o755)
	_ = os.WriteFile(o.ZshrcPath, []byte("export PATH=/usr/bin:$PATH\n"), 0o644)

	// Activate isolated Codex profile too.
	sb.cfg.ActiveProductProfiles = map[string]string{"codex": "codex-work"}

	// First Apply -> should make changes and create 1 backup each.
	rOrca1 := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "codex"}, RestartApp: true})
	if !rOrca1.OK || !rOrca1.Changed || rOrca1.BackupDir == "" {
		t.Fatalf("first ApplyOrca = %+v", rOrca1)
	}
	rT31 := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "codex"}, RestartApp: true})
	if !rT31.OK || !rT31.Changed || rT31.BackupDir == "" {
		t.Fatalf("first ApplyT3Code = %+v", rT31)
	}
	rCLI1 := ApplyClaudeCLI(sb.cfg, sb.opts)
	if !rCLI1.OK || !rCLI1.Changed || rCLI1.BackupDir == "" {
		t.Fatalf("first ApplyClaudeCLI = %+v", rCLI1)
	}

	orcaBackupsBefore := len(listBackups(ClientOrca))
	t3BackupsBefore := len(listBackups(ClientT3Code))
	cliBackupsBefore := len(listBackups(ClientClaudeCLI))

	// Check CLI auth status before login -> CLIAuthChecked=true, CLIAuthLoggedIn=false.
	stOrca := InspectOrca(sb.cfg, sb.opts)
	if !stOrca.CLIAuthChecked || stOrca.CLIAuthLoggedIn || stOrca.CLIAuthCommand != "peaceclaude cli auth login" {
		t.Fatalf("expected unauthenticated CLI hint on Orca, got %+v", stOrca)
	}
	if stOrca.CodexBoundProfile != "codex-work" {
		t.Fatalf("expected CodexBoundProfile=codex-work, got %+v", stOrca)
	}
	stT3 := InspectT3Code(sb.cfg, sb.opts)
	if !stT3.CLIAuthChecked || stT3.CLIAuthLoggedIn || stT3.CodexBoundProfile != "codex-work" {
		t.Fatalf("expected unauthenticated CLI + codex-work on T3, got %+v", stT3)
	}

	// Second Apply with identical settings -> strictly idempotent no-op (Changed=false, BackupDir="").
	rOrca2 := ApplyOrca(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "codex"}, RestartApp: true})
	if !rOrca2.OK || rOrca2.Changed || rOrca2.BackupDir != "" || rOrca2.Restarted {
		t.Fatalf("second ApplyOrca must be strict no-op, got %+v", rOrca2)
	}
	rT32 := ApplyT3Code(sb.cfg, sb.opts, ApplyOptions{Providers: []string{"claude", "codex"}, RestartApp: true})
	if !rT32.OK || rT32.Changed || rT32.BackupDir != "" || rT32.Restarted {
		t.Fatalf("second ApplyT3Code must be strict no-op, got %+v", rT32)
	}
	rCLI2 := ApplyClaudeCLI(sb.cfg, sb.opts)
	if !rCLI2.OK || rCLI2.Changed || rCLI2.BackupDir != "" {
		t.Fatalf("second ApplyClaudeCLI must be strict no-op, got %+v", rCLI2)
	}

	if len(listBackups(ClientOrca)) != orcaBackupsBefore ||
		len(listBackups(ClientT3Code)) != t3BackupsBefore ||
		len(listBackups(ClientClaudeCLI)) != cliBackupsBefore {
		t.Fatalf("idempotent re-apply must not create extra backup dirs")
	}

	// Write isolated profile credentials -> Inspect reports CLIAuthLoggedIn=true.
	cliDir := filepath.Join(profile.Dir("work"), "claude-config")
	_ = os.MkdirAll(cliDir, 0o700)
	_ = os.WriteFile(filepath.Join(cliDir, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"tok-test"}}`), 0o600)
	stAfterCred := InspectOrca(sb.cfg, sb.opts)
	if !stAfterCred.CLIAuthLoggedIn {
		t.Fatalf("expected CLIAuthLoggedIn=true after writing isolated creds, got %+v", stAfterCred)
	}

	// Switch codex back to default -> flags out_of_sync and Sync removes PeaceGate CODEX_HOME.
	sb.cfg.ActiveProductProfiles = nil
	if st := InspectOrca(sb.cfg, sb.opts); st.InSync || st.Status != "out_of_sync" {
		t.Fatalf("switching codex back to default must flag out_of_sync: %+v", st)
	}
	if sr := SyncOrcaProfile(sb.cfg, sb.opts, false); !sr.OK || !sr.Changed {
		t.Fatalf("SyncOrcaProfile back to default failed: %+v", sr)
	}
	if st := InspectOrca(sb.cfg, sb.opts); !st.InSync || st.CodexBoundProfile != "default" {
		t.Fatalf("after codex sync back to default: %+v", st)
	}
}
