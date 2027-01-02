package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readUIAsset(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("assets", name))
	if err != nil {
		t.Fatalf("read assets/%s: %v", name, err)
	}
	return string(b)
}

func TestUIStaticInvariants(t *testing.T) {
	html := readUIAsset(t, "index.html")
	js := readUIAsset(t, "app.js")
	css := readUIAsset(t, "styles.css")

	// 1. 禁止残留陈旧硬编码版本号 (0.3.x / 0.4.x)
	staleRe := regexp.MustCompile(`\bv?0\.[34]\.\d+\b`)
	if m := staleRe.FindString(html); m != "" {
		t.Fatalf("index.html contains stale hardcoded version %q", m)
	}
	if m := staleRe.FindString(js); m != "" {
		t.Fatalf("app.js contains stale hardcoded version %q", m)
	}

	// 2. HTML DOM ID 严格唯一
	idRe := regexp.MustCompile(`\bid="([^"]+)"`)
	seen := map[string]int{}
	for _, m := range idRe.FindAllStringSubmatch(html, -1) {
		seen[m[1]]++
	}
	for id, count := range seen {
		if count > 1 {
			t.Fatalf("duplicate HTML id %q (%d occurrences)", id, count)
		}
	}

	// 3. JS 静态 $('...') 引用完整性（零悬空死引用）
	refRe := regexp.MustCompile(`\$\('([a-zA-Z0-9_-]+)'\)`)
	for _, m := range refRe.FindAllStringSubmatch(js, -1) {
		id := m[1]
		if seen[id] > 0 {
			continue
		}
		if strings.Contains(js, `id="`+id+`"`) || strings.Contains(js, `id='`+id+`'`) {
			continue
		}
		t.Fatalf("app.js references missing DOM id %q (not in index.html or dynamic templates)", id)
	}

	// 4. 全量 .modal-backdrop 必须覆盖 Escape 关闭
	modalRe := regexp.MustCompile(`<div[^>]*class="[^"]*modal-backdrop[^"]*"[^>]*>`)
	modalIDRe := regexp.MustCompile(`\bid="([^"]+)"`)
	modalCloseAliases := map[string]string{
		"self-update-modal":            "closeSelfUpdateModal",
		"onestop-setup-modal":          "closeOneStopModal",
		"cmdk-modal":                   "closeCmdK",
		"restart-confirm-modal":        "closeRestartConfirmModal",
		"welcome-tour-modal":           "closeWelcomeTour",
		"desktop-router-precheck-modal": "closeDesktopRouterPrecheckModal",
		"setup-wizard-modal":           "closeSetupWizard",
	}
	escBlocks := extractEscapeCoverage(js)
	for _, tag := range modalRe.FindAllString(html, -1) {
		idm := modalIDRe.FindStringSubmatch(tag)
		if len(idm) != 2 {
			t.Fatalf("modal-backdrop missing id: %s", tag)
		}
		id := idm[1]
		covered := strings.Contains(escBlocks, id)
		if !covered {
			if alias, ok := modalCloseAliases[id]; ok {
				covered = strings.Contains(escBlocks, alias)
			}
		}
		if !covered {
			t.Fatalf("modal %q is not covered by any Escape key handler in app.js", id)
		}
	}

	// 5. 浅色毛玻璃模式下弹窗卡片必须保持不透明背景，禁止透出暗色遮罩
	if !strings.Contains(css, `html[data-theme="light"][data-texture="glass"] .modal-backdrop .card`) {
		t.Fatalf("styles.css missing opaque modal card guard for light glass texture")
	}

	// 6. ⌘K AI 产品账号视图关键词必须按产品隔离，禁止拼接全产品名导致搜索串味
	if strings.Contains(js, "codex gpt chatgpt cursor gemini antigravity claude") {
		t.Fatalf("app.js still concatenates all product keywords into every cmdk product item")
	}
}

func extractEscapeCoverage(js string) string {
	var b strings.Builder
	lines := strings.Split(js, "\n")
	for i, ln := range lines {
		if strings.Contains(ln, "'Escape'") || strings.Contains(ln, `"Escape"`) {
			end := i + 24
			if end > len(lines) {
				end = len(lines)
			}
			b.WriteString(strings.Join(lines[i:end], "\n"))
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func TestUIRuntimeLogicAndXSSGuards(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available in PATH")
	}

	// 1. JS 语法门禁
	chk := exec.Command(nodePath, "--check", filepath.Join("assets", "app.js"))
	if out, err := chk.CombinedOutput(); err != nil {
		t.Fatalf("node --check app.js failed: %v\n%s", err, string(out))
	}

	// 2. 纯函数运行时断言与 XSS 守卫
	script := `
const fs = require('fs');
const vm = require('vm');
const src = fs.readFileSync('assets/app.js', 'utf8');

function sliceFn(startMarker, endMarker, tweak) {
  const s = src.indexOf(startMarker);
  const e = src.indexOf(endMarker, s);
  if (s < 0 || e <= s) throw new Error('marker not found: ' + startMarker);
  const code = src.slice(s, e);
  return tweak ? tweak(code) : code;
}

const escCode = sliceFn('  const esc = (s) =>', '  // Unified 16px', (c) => c.replace('const esc =', 'var esc ='));
const fmtBytesCode = sliceFn('  const fmtBytes = (n) =>', '  // --- Color Math Helpers ---', (c) => c.replace('const fmtBytes =', 'var fmtBytes ='));
const humanLeakCode = sliceFn('  function humanLeakKind(kind)', '  function humanCaptureAction(action)');
const shortDevCode = sliceFn('  function formatShortDeviceName(raw)', '  function leaseBadgeHTML(acct, opts)');
const semverCode = sliceFn('  function compareSemverSimple(a, b)', '  function cliToolCardHTML(t)');
const mdCode = sliceFn('  function renderInlineReleaseMd(escapedLine)', '  function compactHomePath(p)');

const ctx = {};
vm.createContext(ctx);
vm.runInContext([escCode, fmtBytesCode, humanLeakCode, shortDevCode, semverCode, mdCode].join('\n'), ctx);

// fmtBytes
if (!ctx.fmtBytes(17150.3 * 1024 * 1024).endsWith('GB')) throw new Error('fmtBytes GB failed');
if (ctx.fmtBytes(512) !== '512 B') throw new Error('fmtBytes B failed');

// formatShortDeviceName
if (ctx.formatShortDeviceName('Michaels-MacBook-Pro-M1.local') !== 'Michaels-MacBook-Pro-M1') throw new Error('formatShortDeviceName .local failed');
if (ctx.formatShortDeviceName('  office-mac.LAN ') !== 'office-mac') throw new Error('formatShortDeviceName .LAN failed');
if (ctx.formatShortDeviceName('') !== '其他设备') throw new Error('formatShortDeviceName empty failed');

// humanLeak*, humanLeakStory & formatCaptureProto
if (ctx.humanLeakKind('blocked_failclosed')[0] !== '门禁熔断拦截') throw new Error('humanLeakKind failclosed failed');
if (ctx.humanLeakKind('auto_peace_takeover')[0] !== '自动隔离接管') throw new Error('humanLeakKind auto_peace failed');
if (ctx.humanLeakAction('block_failclosed') !== '已强制拦下') throw new Error('humanLeakAction block_failclosed failed');
if (ctx.humanLeakAction('auto-peace') !== '已自动切换隔离') throw new Error('humanLeakAction auto-peace failed');
if (!ctx.humanLeakReason('fail-closed: initializing egress check').includes('未走本机直连')) throw new Error('humanLeakReason init failed');
const timeoutReason = ctx.humanLeakReason('fail-closed: upstream probe failed: ipify: Get "https://api.ipify.org/": context deadline exceeded');
if (!timeoutReason.includes('未走本机直连')) throw new Error('humanLeakReason timeout missing reassurance');
for (const rawTok of ['context deadline exceeded', 'upstream probe failed', 'ipify.org']) {
  if (timeoutReason.includes(rawTok)) throw new Error('humanLeakReason leaked raw stack token: ' + rawTok);
}
const telReason = ctx.humanLeakReason('blocked by telemetry shield');
if (telReason.includes('telemetry shield') || !telReason.includes('隐私')) throw new Error('humanLeakReason telemetry failed: ' + telReason);
const story = ctx.humanLeakStory({
  kind: 'blocked_failclosed',
  action: 'block_failclosed',
  reason: 'fail-closed: upstream probe failed: ipify: Get "https://api.ipify.org/": context deadline exceeded',
});
if (story.tone !== 'safe' || !story.headline || !story.valueBadge || !story.nextStep) throw new Error('humanLeakStory incomplete');
if (/context deadline exceeded|upstream probe failed|ipify\.org/i.test(JSON.stringify(story))) throw new Error('humanLeakStory leaked raw error');
if (ctx.formatCaptureProto('CONNECT', 'CONNECT') !== 'HTTPS 隧道') throw new Error('formatCaptureProto CONNECT CONNECT failed');
if (ctx.formatCaptureProto('SOCKS5', '') !== 'SOCKS5') throw new Error('formatCaptureProto SOCKS5 failed');

// compareSemverSimple
if (ctx.compareSemverSimple('20.9373.0', '19.39161.8') <= 0) throw new Error('semver desktop compare failed');
if (ctx.compareSemverSimple('2.1.100', '2.1.99') <= 0) throw new Error('semver cli compare failed');

// renderReleaseNotesMarkdown + XSS guard
const BT = String.fromCharCode(96).repeat(3);
const sample = "## PeaceClaude v0.5.0 — 标题\n\n> 摘要\n\n### 核心更新\n- **亮点**：内容\n" + BT + "bash\necho ok\n" + BT + "\n### Highlights (English)\n- **Item**: ok";
const out = ctx.renderReleaseNotesMarkdown(sample);
for (const cls of ['su-md-hero', 'su-md-ver-pill', 'su-md-quote', 'su-md-codeblock', 'su-md-details']) {
  if (!out.includes(cls)) throw new Error('missing md class: ' + cls);
}
const textOnly = out.replace(/<[^>]+>/g, '');
for (const bad of [BT, '## ', '### ', '**']) {
  if (textOnly.includes(bad)) throw new Error('leaked raw md: ' + bad);
}
const xss = "<script>alert(1)</script>\n[bad](javascript:alert(1))\n" + BT + "html\n<img src=x onerror=alert(1)>\n" + BT + "\n## v1.0.0 <svg onload=alert(1)>";
const xssOut = ctx.renderReleaseNotesMarkdown(xss);
if (/<script\b/i.test(xssOut) || /href="javascript:/i.test(xssOut) || /<img\b/i.test(xssOut) || /<svg\b/i.test(xssOut)) {
  throw new Error('XSS guard failed');
}
console.log('UI_RUNTIME_OK');
`
	cmd := exec.Command(nodePath, "-e", script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("UI runtime invariant checks failed: %v\n%s", err, string(out))
	}
}
