package policy

import (
	"sync"
	"testing"

	"peaceclaude/internal/config"
)

func TestPolicyDecisions(t *testing.T) {
	cfg := config.Default()
	cfg.Upstream.Mode = "local-proxy"
	cfg.Shield.TelemetryShield = true
	cfg.Shield.CorporateDomains = []string{".corp.internal", "git.corp.internal"}
	cfg.Egress.FailClosed = true
	eng := NewEngine(cfg)

	// 1. Anthropic allowed when gate is open
	d := eng.Evaluate("api.anthropic.com:443", true, "")
	if d.Category != CategoryAnthropic || d.Action != ActionProxy || !d.IsClaudeStream {
		t.Fatalf("unexpected open anthropic decision: %+v", d)
	}

	// 2. Anthropic MUST fail-closed when gate is locked
	d = eng.Evaluate("api.anthropic.com:443", false, "ip mismatch")
	if d.Action != ActionBlockFailClosed {
		t.Fatalf("expected fail-closed block, got: %+v", d)
	}

	// 3. Literal Anthropic IPv4 & IPv6 CIDRs must be classified as Anthropic
	for _, target := range []string{"160.79.104.10:443", "[2607:6bc0::10]:443"} {
		d = eng.Evaluate(target, false, "locked")
		if d.Category != CategoryAnthropic || d.Action != ActionBlockFailClosed {
			t.Fatalf("target %s expected anthropic fail-closed, got %+v", target, d)
		}
	}

	// 4. Telemetry blocked regardless of gate state
	for _, host := range []string{"o1158394.ingest.us.sentry.io:443", "statsig.anthropic.com:443", "statsigapi.net:443"} {
		d = eng.Evaluate(host, true, "")
		if d.Category != CategoryTelemetry || d.Action != ActionBlockTelemetry {
			t.Fatalf("telemetry %s expected block, got %+v", host, d)
		}
	}

	// 5. Loopback & corporate bypass allowed even when gate is locked
	d = eng.Evaluate("127.0.0.1:3000", false, "locked")
	if d.Action != ActionDirectLocal {
		t.Fatalf("loopback expected direct_local, got %+v", d)
	}
	d = eng.Evaluate("git.corp.internal:443", false, "locked")
	if d.Action != ActionDirectCorporate {
		t.Fatalf("corporate expected direct_corporate, got %+v", d)
	}

	// 6. Split-IP warning on non-Claude public domain in local-proxy mode
	d = eng.Evaluate("ipwho.is:443", true, "")
	if d.Action != ActionProxy || !d.SplitIPWarning {
		t.Fatalf("expected split-IP warning under local-proxy, got %+v", d)
	}

	// 7. Strict domain isolation blocks non-Claude public host under local-proxy
	cfg.Egress.StrictDomainIsolation = true
	d = eng.Evaluate("ipwho.is:443", true, "")
	if d.Action != ActionBlockStrictSplit {
		t.Fatalf("expected strict split block, got %+v", d)
	}

	// 8. Under direct-socks5 (standalone Webshare), public domains have NO split-IP warning
	cfg.Upstream.Mode = "direct-socks5"
	d = eng.Evaluate("ipwho.is:443", true, "")
	if d.Action != ActionProxy || d.SplitIPWarning {
		t.Fatalf("direct-socks5 should proxy without split-IP warning, got %+v", d)
	}
}

func TestAuthDomainsContainGoogleOAuthAssetsAndExcludeWWWGoogle(t *testing.T) {
	cfg := config.Default()
	eng := NewEngine(cfg)

	for _, authHost := range []string{
		"accounts.google.com:443",
		"oauthaccountmanager.googleapis.com:443",
		"www.googleapis.com:443",
		"fonts.gstatic.com:443",
		"lh3.googleusercontent.com:443",
		"newassets.hcaptcha.com:443",
		"b.stripe.network:443",
	} {
		if cat := eng.Classify(authHost[:len(authHost)-4]); cat != CategoryAuth {
			t.Fatalf("expected %s to classify as auth, got %s", authHost, cat)
		}
	}

	// Regular Google Search & Chrome background domains MUST NOT be forced into auth/proxy list so PAC stays DIRECT.
	for _, pubHost := range []string{"www.google.com", "google.com", "mail.google.com", "update.googleapis.com", "safebrowsing.googleapis.com"} {
		if cat := eng.Classify(pubHost); cat != CategoryPublic {
			t.Fatalf("expected %s to remain public/direct, got %s", pubHost, cat)
		}
	}

	// Default strict Claude-only mode (ProxyAuthDomains=false) MUST keep auth/OAuth domains DIRECT.
	dAuthDirect := eng.Evaluate("accounts.google.com:443", true, "")
	if dAuthDirect.Action != ActionDirectLocal {
		t.Fatalf("expected accounts.google.com to route direct in default Claude-only mode, got %+v", dAuthDirect)
	}

	// Opt-in ProxyAuthDomains=true routes CategoryAuth through static-IP upstream.
	cfgOpt := config.Default()
	cfgOpt.Shield.ProxyAuthDomains = true
	engOpt := NewEngine(cfgOpt)
	dAuthProxy := engOpt.Evaluate("accounts.google.com:443", true, "")
	if dAuthProxy.Action != ActionProxy {
		t.Fatalf("expected accounts.google.com to route proxy when ProxyAuthDomains=true, got %+v", dAuthProxy)
	}
}

func TestEngineConcurrentUpdateAndEvaluate(t *testing.T) {
	cfg := config.Default()
	eng := NewEngine(cfg)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if idx%2 == 0 {
					next := config.Default()
					next.Shield.AllowCorporateDirect = (j%2 == 0)
					eng.UpdateConfig(next)
				} else {
					_ = eng.Evaluate("api.anthropic.com:443", true, "")
					_ = eng.Classify("accounts.google.com")
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestChallengeBillingDomainsAlwaysProxyEvenWhenProxyAuthDisabled(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.ProxyAuthDomains = false
	cfg.Egress.FailClosed = true
	eng := NewEngine(cfg)

	// Interactive OAuth domains stay DIRECT when ProxyAuthDomains=false.
	for _, oauthHost := range []string{"accounts.google.com:443", "oauth2.googleapis.com:443", "appleid.apple.com:443"} {
		dec := eng.Evaluate(oauthHost, true, "")
		if dec.Action != ActionDirectLocal {
			t.Fatalf("expected OAuth %s direct when ProxyAuthDomains=false, got %+v", oauthHost, dec)
		}
	}

	// Embedded captcha/billing/session domains MUST exit via static-IP proxy when reaching gateway
	// so Desktop & login browsers never suffer split-IP blocks on Turnstile/hCaptcha/Stripe/Stytch.
	for _, embedded := range []string{
		"challenges.cloudflare.com:443",
		"turnstile.cloudflare.com:443",
		"hcaptcha.com:443",
		"newassets.hcaptcha.com:443",
		"js.stripe.com:443",
		"b.stripe.network:443",
		"stytch.com:443",
	} {
		dec := eng.Evaluate(embedded, true, "")
		if dec.Category != CategoryAuth || dec.Action != ActionProxy {
			t.Fatalf("expected embedded challenge/billing %s to ActionProxy, got %+v", embedded, dec)
		}
		locked := eng.Evaluate(embedded, false, "egress locked")
		if locked.Action != ActionBlockFailClosed {
			t.Fatalf("expected embedded %s to fail-closed when gate locked, got %+v", embedded, locked)
		}
	}
}

func TestParseSafeCorporateDomainAndConflicts(t *testing.T) {
	badRules := []string{
		"", " ", ".com", ".cn", ".net", ".org", ".io", ".ai", ".dev", "com", "cn", "localhost",
		".com.cn", "com.cn", ".co.uk", "co.uk", "ac.uk", "gov.uk", "net.uk",
		".org.cn", "co.jp", "com.au", "org.au", "edu.au", "gov.au",
		"com.my", "*.com.my", "co.za", "*.co.za", "co.nz", "net.nz", "org.nz",
		"160.79.104.10", "10.0.0.1", "10.0.0.0/8", "2607:6bc0::1", "127.0.0.1", "1.2.3.4",
		"bad;evil.com", "bad\nline.com", "bad\x00null.com", "bad host.com", "<local>",
		`bad"quote.com`, "bad'quote.com", "a.*.b.example", "*bad.example", "-bad.example", "bad-.example",
	}
	for _, r := range badRules {
		if clean, _, ok := ParseSafeCorporateDomain(r); ok {
			t.Fatalf("ParseSafeCorporateDomain(%q) unexpectedly accepted as %q", r, clean)
		}
	}

	if clean, isSuffix, ok := ParseSafeCorporateDomain("*.Corp.Internal."); !ok || !isSuffix || clean != "corp.internal" {
		t.Fatalf("expected *.Corp.Internal. -> (corp.internal, true, true), got (%q, %v, %v)", clean, isSuffix, ok)
	}
	if clean, isSuffix, ok := ParseSafeCorporateDomain("git.corp.org"); !ok || isSuffix || clean != "git.corp.org" {
		t.Fatalf("expected git.corp.org -> (git.corp.org, false, true), got (%q, %v, %v)", clean, isSuffix, ok)
	}

	cfg := config.Default()
	cfg.Shield.AllowCorporateDirect = true
	cfg.Shield.EnabledProviderPacks = []string{"claude", "openai", "antigravity", "cursor"}
	cfg.Shield.ExtraClaudeDomains = []string{"custom.claude.example"}
	cfg.Shield.CorporateDomains = []string{
		"claude.ai",
		"api.anthropic.com",
		"openai.com",
		"googleapis.com", // parent of oauth2.googleapis.com -> bidirectional conflict!
		"claude.example", // parent of custom.claude.example -> bidirectional conflict!
		".cn",
		"160.79.104.10",
		".corp.internal",
		"git.corp.org",
	}
	rules := SafeCorporateDomains(cfg)
	if len(rules) != 2 || rules[0].Domain != "corp.internal" || !rules[0].IsSuffix || rules[1].Domain != "git.corp.org" || rules[1].IsSuffix {
		t.Fatalf("unexpected SafeCorporateDomains result: %+v", rules)
	}
}

func TestClassifyIgnoresOverbroadCorporateDomains(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.AllowCorporateDirect = true
	cfg.Shield.CorporateDomains = []string{".cn", "com.cn", "160.79.104.10", "googleapis.com", ".corp.internal"}
	eng := NewEngine(cfg)

	if cat := eng.Classify("example.cn"); cat != CategoryPublic {
		t.Fatalf("overbroad .cn must not classify example.cn as corporate, got %s", cat)
	}
	if cat := eng.Classify("example.com.cn"); cat != CategoryPublic {
		t.Fatalf("overbroad com.cn must not classify example.com.cn as corporate, got %s", cat)
	}
	if cat := eng.Classify("160.79.104.10"); cat != CategoryAnthropic {
		t.Fatalf("160.79.104.10 must classify as CategoryAnthropic, got %s", cat)
	}
	if cat := eng.Classify("sub.corp.internal"); cat != CategoryCorporate {
		t.Fatalf("sub.corp.internal must classify as CategoryCorporate, got %s", cat)
	}
}

func TestParseSafePACDomainRejectsNonPublicIPs(t *testing.T) {
	rejected := []string{
		"127.0.0.1",
		"http://127.0.0.1:8080/admin",
		"::1",
		"[::1]",
		"https://[::1]:8080/",
		"::ffff:127.0.0.1",
		"https://[::ffff:127.0.0.1]:8080/",
		"169.254.169.254",
		"10.0.0.1",
		"172.16.0.1",
		"192.168.1.1",
		"0.0.0.0",
		"::",
		"fe80::1",
		"fc00::1",
		"ff02::1",
		"100.64.0.1",
		"198.51.100.10",
	}
	for _, raw := range rejected {
		if clean, ok := ParseSafePACDomain(raw); ok {
			t.Fatalf("ParseSafePACDomain(%q) unexpectedly accepted non-public IP as %q", raw, clean)
		}
	}

	accepted := map[string]string{
		"160.79.104.10":                   "160.79.104.10",
		"2607:6bc0::1":                    "2607:6bc0::1",
		"https://custom.example.org:8443": "custom.example.org",
		"*.Claude.AI.":                    "claude.ai",
	}
	for raw, want := range accepted {
		got, ok := ParseSafePACDomain(raw)
		if !ok || got != want {
			t.Fatalf("ParseSafePACDomain(%q) = (%q, %t), want (%q, true)", raw, got, ok, want)
		}
	}
}

func TestEvaluateWithGateManualLockOverridesFailClosedFalse(t *testing.T) {
	cfg := config.Default()
	cfg.Egress.FailClosed = false
	cfg.Shield.AllowCorporateDirect = true
	cfg.Shield.CorporateDomains = []string{".corp.internal"}
	eng := NewEngine(cfg)

	// Automatic lock (not manual) with FailClosed=false does not block proxy evaluation.
	autoDec := eng.EvaluateWithGate("api.anthropic.com:443", false, false, "probe timeout")
	if autoDec.Action != ActionProxy {
		t.Fatalf("expected ActionProxy when FailClosed=false and manualLock=false, got %+v", autoDec)
	}

	// Explicit administrator ManualLock MUST force ActionBlockFailClosed even with FailClosed=false.
	for _, target := range []string{"api.anthropic.com:443", "challenges.cloudflare.com:443", "example.org:443"} {
		dec := eng.EvaluateWithGate(target, false, true, "emergency manual lock")
		if dec.Action != ActionBlockFailClosed {
			t.Fatalf("expected ActionBlockFailClosed for %s under manualLock even when FailClosed=false, got %+v", target, dec)
		}
	}

	// Local loopback and corporate allowlist remain direct under ManualLock.
	if dec := eng.EvaluateWithGate("127.0.0.1:18899", false, true, "emergency"); dec.Action != ActionDirectLocal {
		t.Fatalf("loopback must stay ActionDirectLocal, got %+v", dec)
	}
	if dec := eng.EvaluateWithGate("git.corp.internal:443", false, true, "emergency"); dec.Action != ActionDirectCorporate {
		t.Fatalf("corporate allowlist must stay ActionDirectCorporate, got %+v", dec)
	}
}

func TestNormalizeHostStripsMultipleTrailingDots(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.TelemetryShield = true
	eng := NewEngine(cfg)

	if cat := eng.Classify("sentry.io..."); cat != CategoryTelemetry {
		t.Fatalf("expected sentry.io... to classify as CategoryTelemetry, got %s", cat)
	}
	if dec := eng.Evaluate("sentry.io...:443", true, ""); dec.Action != ActionBlockTelemetry {
		t.Fatalf("expected sentry.io...:443 ActionBlockTelemetry, got %+v", dec)
	}
	if cat := eng.Classify("claude.ai..."); cat != CategoryAnthropic {
		t.Fatalf("expected claude.ai... to classify as CategoryAnthropic, got %s", cat)
	}
	if dec := eng.Evaluate("claude.ai...:443", true, ""); dec.Action != ActionProxy {
		t.Fatalf("expected claude.ai...:443 ActionProxy, got %+v", dec)
	}
	if cat := eng.Classify("accounts.google.com..."); cat != CategoryAuth {
		t.Fatalf("expected accounts.google.com... CategoryAuth, got %s", cat)
	}
}

func TestParseSafePACDomainRejectsAsymmetricBracketsAndNonCanonicalIPs(t *testing.T) {
	rejected := []string{
		"[160.79.104.10",
		"160.79.104.10]",
		"[2607:6bc0::1",
		"2607:6bc0::1]",
		"[[160.79.104.10]]",
		"2690541578",
		"0xa04f680a",
		"0177.0.0.1",
		"10.0.0.0x1",
		"::ffff:0:127.0.0.1",
	}
	for _, raw := range rejected {
		if clean, ok := ParseSafePACDomain(raw); ok {
			t.Fatalf("ParseSafePACDomain(%q) unexpectedly accepted as %q", raw, clean)
		}
	}
	for raw, want := range map[string]string{
		"[160.79.104.10]": "160.79.104.10",
		"[2607:6bc0::1]":  "2607:6bc0::1",
	} {
		if got, ok := ParseSafePACDomain(raw); !ok || got != want {
			t.Fatalf("ParseSafePACDomain(%q) = (%q, %t), want (%q, true)", raw, got, ok, want)
		}
	}
}

func TestEvaluateNonStandardNumericIPAndIPv6ZoneClassifications(t *testing.T) {
	cfg := config.Default()
	cfg.Shield.BlockPrivateTargets = true
	eng := NewEngine(cfg)

	for _, loop := range []string{
		"2130706433:8080",
		"127.1:8080",
		"0177.0.0.1:8080",
		"0x7f000001:8080",
		"[::1%lo0]:8080",
		"[0:0:0:0:0:0:0:1]:8080",
	} {
		dec := eng.Evaluate(loop, true, "")
		if dec.Category != CategoryLoopback || dec.Action != ActionDirectLocal {
			t.Fatalf("expected loopback %s -> CategoryLoopback/ActionDirectLocal, got %+v", loop, dec)
		}
	}

	for _, ant := range []string{
		"2689558538:443",
		"0xa04f680a:443",
		"160.0117.104.10:443",
	} {
		dec := eng.Evaluate(ant, true, "")
		if dec.Category != CategoryAnthropic || dec.Action != ActionProxy {
			t.Fatalf("expected Anthropic IP form %s -> CategoryAnthropic/ActionProxy, got %+v", ant, dec)
		}
		locked := eng.Evaluate(ant, false, "locked")
		if locked.Action != ActionBlockFailClosed {
			t.Fatalf("expected Anthropic IP form %s fail-closed when locked, got %+v", ant, locked)
		}
	}
	// 2690541578 is 160.94.104.10 (non-Anthropic public IP)
	if dec := eng.Evaluate("2690541578:443", true, ""); dec.Category != CategoryPublic {
		t.Fatalf("expected 2690541578 (160.94.104.10) CategoryPublic, got %+v", dec)
	}

	for _, priv := range []string{
		"167772161:80",
		"10.1:80",
		"0x0a000001:80",
		"[fe80::1%en0]:80",
		"[fc00::1]:80",
		"[::ffff:0:127.0.0.1]:8080",
	} {
		dec := eng.Evaluate(priv, true, "")
		if dec.Category != CategoryPrivate || dec.Action != ActionBlockPrivate {
			t.Fatalf("expected private target %s -> CategoryPrivate/ActionBlockPrivate, got %+v", priv, dec)
		}
	}
}
