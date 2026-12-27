package proxy

import (
	"fmt"
	"net"
	"strings"

	"peaceclaude/internal/config"
	"peaceclaude/internal/policy"
)

const pacIPHelpersJS = `function _pcParseIPv4(s) {
  if (!s || s.indexOf(":") !== -1) return "";
  var parts = s.split(".");
  if (parts.length < 1 || parts.length > 4) return "";
  var vals = [];
  var i, p, v;
  for (i = 0; i < parts.length; i++) {
    p = parts[i];
    if (!p) return "";
    if (/^0x[0-9a-f]+$/.test(p)) {
      v = parseInt(p.slice(2), 16);
    } else if (/^0[0-7]+$/.test(p)) {
      v = parseInt(p.slice(1), 8);
    } else if (/^(0|[1-9][0-9]*)$/.test(p)) {
      v = parseInt(p, 10);
    } else {
      return "";
    }
    if (!isFinite(v) || v < 0) return "";
    if (i < parts.length - 1 && v > 255) return "";
    vals.push(v);
  }
  var last = vals[vals.length - 1];
  if (vals.length === 1) {
    if (last > 4294967295) return "";
    return ((last >>> 24) & 255) + "." + ((last >>> 16) & 255) + "." + ((last >>> 8) & 255) + "." + (last & 255);
  }
  if (vals.length === 2) {
    if (last > 16777215) return "";
    return vals[0] + "." + ((last >>> 16) & 255) + "." + ((last >>> 8) & 255) + "." + (last & 255);
  }
  if (vals.length === 3) {
    if (last > 65535) return "";
    return vals[0] + "." + vals[1] + "." + ((last >>> 8) & 255) + "." + (last & 255);
  }
  if (last > 255) return "";
  return vals[0] + "." + vals[1] + "." + vals[2] + "." + last;
}
function _pcExpandIPv6(h) {
  if (!h || h.indexOf(":") === -1) return null;
  var z = h.indexOf("%");
  if (z >= 0) h = h.slice(0, z);
  var m = h.match(/^(.*:)(\d+\.\d+\.\d+\.\d+)$/);
  var prefix = h;
  var tailNums = null;
  var i;
  if (m) {
    prefix = m[1].slice(-2) === "::" ? m[1] : m[1].replace(/:$/, "");
    var octets = m[2].split(".");
    tailNums = [];
    for (i = 0; i < 4; i++) {
      var n = Number(octets[i]);
      if (!/^\d{1,3}$/.test(octets[i]) || n < 0 || n > 255) return null;
      tailNums.push(n);
    }
  }
  var halves = prefix.split("::");
  if (halves.length > 2) return null;
  var left = halves[0] ? halves[0].split(":") : [];
  var right = halves.length === 2 && halves[1] ? halves[1].split(":") : [];
  var target = tailNums ? 6 : 8;
  if (halves.length === 1 && left.length !== target) return null;
  if (halves.length === 2 && left.length + right.length >= target) return null;
  var groups = [];
  for (i = 0; i < left.length; i++) groups.push(left[i]);
  if (halves.length === 2) {
    for (i = 0; i < target - left.length - right.length; i++) groups.push("0");
    for (i = 0; i < right.length; i++) groups.push(right[i]);
  }
  if (groups.length !== target) return null;
  for (i = 0; i < groups.length; i++) {
    if (!/^[0-9a-f]{1,4}$/.test(groups[i])) return null;
    groups[i] = parseInt(groups[i], 16);
  }
  if (tailNums) {
    groups.push((tailNums[0] << 8) | tailNums[1]);
    groups.push((tailNums[2] << 8) | tailNums[3]);
  }
  return groups;
}
function _pcMappedIPv4FromGroups(groups) {
  if (!groups || groups.length !== 8) return "";
  for (var i = 0; i < 5; i++) {
    if (groups[i] !== 0) return "";
  }
  if (groups[5] !== 0xffff) return "";
  return ((groups[6] >> 8) & 255) + "." + (groups[6] & 255) + "." + ((groups[7] >> 8) & 255) + "." + (groups[7] & 255);
}
function _pcIsAnthropicV6(groups) {
  return !!groups && groups.length === 8 && groups[0] === 0x2607 && groups[1] === 0x6bc0;
}
function _pcIsLocalOrPrivateIPv6(groups) {
  if (!groups || groups.length !== 8) return false;
  var zero6 = groups[0] === 0 && groups[1] === 0 && groups[2] === 0 && groups[3] === 0 && groups[4] === 0 && groups[5] === 0;
  if (zero6) return true;
  if ((groups[0] & 0xffc0) === 0xfe80) return true;
  if ((groups[0] & 0xfe00) === 0xfc00) return true;
  if ((groups[0] & 0xff00) === 0xff00) return true;
  if (groups[0] === 0 && groups[1] === 0 && groups[2] === 0 && groups[3] === 0 && groups[4] === 0xffff && groups[5] === 0) return true;
  return false;
}
function _pcIsLocalOrPrivateIPv4(ip) {
  return isInNet(ip, "127.0.0.0", "255.0.0.0") ||
    isInNet(ip, "10.0.0.0", "255.0.0.0") ||
    isInNet(ip, "172.16.0.0", "255.240.0.0") ||
    isInNet(ip, "192.168.0.0", "255.255.0.0") ||
    isInNet(ip, "169.254.0.0", "255.255.0.0") ||
    isInNet(ip, "0.0.0.0", "255.0.0.0") ||
    isInNet(ip, "100.64.0.0", "255.192.0.0");
}`

// RenderPAC generates a PAC script routing Claude/Anthropic/Auth domains & CIDRs
// through PeaceGate's local fail-closed gateway. When mode=="all", all public traffic
// (everything except loopback and corporate allowlist) routes through PeaceGate, while
// protected AI domains & Anthropic CIDRs always take precedence over corporate allowlists.
func RenderPAC(cfg *config.Config, mode string) string {
	if cfg == nil {
		cfg = config.Default()
	}
	proxyLine := fmt.Sprintf("PROXY %s:%d; SOCKS5 %s:%d",
		cfg.Listen.BindAddr, cfg.Listen.HTTPPort,
		cfg.Listen.BindAddr, cfg.Listen.SOCKS5Port,
	)

	var cidrChecks []string
	for _, c := range policy.AnthropicV4CIDRs {
		_, ipNet, err := net.ParseCIDR(c)
		if err != nil {
			continue
		}
		mask := net.IP(ipNet.Mask).String()
		cidrChecks = append(cidrChecks, fmt.Sprintf(`    if (isInNet(host, "%s", "%s")) return PROXY;`, ipNet.IP.String(), mask))
	}

	bypassChecks := renderCorporateBypassJS(cfg)

	modeTrim := strings.TrimSpace(mode)
	if strings.EqualFold(modeTrim, "all") {
		seenProtected := make(map[string]struct{})
		var protectedChecks []string
		for _, raw := range policy.EffectiveProtectedDomains(cfg) {
			clean, ok := policy.ParseSafePACDomain(raw)
			if !ok {
				continue
			}
			if _, dup := seenProtected[clean]; dup {
				continue
			}
			seenProtected[clean] = struct{}{}
			protectedChecks = append(protectedChecks, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return PROXY;`, clean, clean))
		}

		return fmt.Sprintf(`// PeaceClaude PAC (mode=all) — routes all non-local traffic via PeaceClaude Fail-Closed Gateway
%s
function FindProxyForURL(url, host) {
  var PROXY = "%s";
  host = host.toLowerCase().replace(/\.+$/, "");
  var bare = host.replace(/^\[|\]$/g, "");
  var z = bare.indexOf("%%");
  var bareNoZone = z >= 0 ? bare.slice(0, z) : bare;
  var v6 = _pcExpandIPv6(bareNoZone);
  var mapped4 = _pcMappedIPv4FromGroups(v6);
  var normV4 = mapped4 || _pcParseIPv4(bare);
  if (normV4) host = normV4;
%s
  if (normV4) {
%s
  }
  if (_pcIsAnthropicV6(v6)) return PROXY;
%s
  return PROXY;
}
`, pacIPHelpersJS, proxyLine, strings.Join(protectedChecks, "\n"), strings.Join(cidrChecks, "\n"), bypassChecks)
	}

	seen := make(map[string]struct{})
	var domains []string
	addDomain := func(raw string) {
		clean, ok := policy.ParseSafePACDomain(raw)
		if !ok {
			return
		}
		if _, ok := seen[clean]; ok {
			return
		}
		seen[clean] = struct{}{}
		domains = append(domains, clean)
	}

	for _, d := range policy.EffectiveProtectedDomains(cfg) {
		addDomain(d)
	}
	// Only route third-party OAuth/verification domains (Google/Apple/Cloudflare) through
	// PeaceGate when explicitly requested; by default keep PAC strictly Claude-only so
	// Google login and regular browsing always use the normal host network (DIRECT).
	if cfg.Shield.ProxyAuthDomains {
		for _, d := range policy.AuthDomains() {
			addDomain(d)
		}
	}
	// Route only Anthropic-specific telemetry sinks into PeaceGate's telemetry shield
	// so third-party websites using sentry.io or statsigapi.net stay DIRECT for host browsers.
	for _, d := range []string{
		"o1158394.ingest.us.sentry.io",
		"o1158394.ingest.sentry.io",
		"o298668.ingest.sentry.io",
		"statsig.anthropic.com",
	} {
		addDomain(d)
	}
	isDesktop := strings.EqualFold(modeTrim, "desktop")
	isLogin := strings.EqualFold(modeTrim, "login")
	if isDesktop || isLogin {
		// Isolated Claude Desktop and login browser sessions must exit through the same
		// static residential IP for embedded captcha/payment/session flows to prevent split-IP blocks.
		for _, d := range policy.ChallengeBillingDomains() {
			addDomain(d)
		}
		if cfg.Shield.TelemetryShield {
			for _, d := range policy.TelemetryDomains() {
				addDomain(d)
			}
		}
		for _, extra := range cfg.Shield.ExtraBlockedDomains {
			addDomain(extra)
		}
	}

	var domainChecks []string
	for _, d := range domains {
		domainChecks = append(domainChecks, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return PROXY;`, d, d))
	}

	modeLabel := "claude"
	if isLogin {
		modeLabel = "login"
	} else if isDesktop {
		modeLabel = "desktop"
	}

	fallbackReturn := `return "DIRECT";`
	fallbackBypass := ""
	fallbackComment := "everything else DIRECT"
	if modeLabel == "claude" {
		if fb, err := config.NormalizeLoopbackProxyAddr(cfg.Shield.PACFallbackProxy); err == nil && fb != "" {
			fallbackReturn = fmt.Sprintf(`return "PROXY %s; DIRECT";`, fb)
			fallbackBypass = "\n" + bypassChecks
			fallbackComment = "private/corporate DIRECT, other hosts fallback via " + fb
		}
	}

	return fmt.Sprintf(`// PeaceClaude PAC (mode=%s) — fail-closed AI routing, %s
%s
function FindProxyForURL(url, host) {
  var PROXY = "%s";
  host = host.toLowerCase().replace(/\.+$/, "");
  var bare = host.replace(/^\[|\]$/g, "");
  var z = bare.indexOf("%%");
  var bareNoZone = z >= 0 ? bare.slice(0, z) : bare;
  var v6 = _pcExpandIPv6(bareNoZone);
  var mapped4 = _pcMappedIPv4FromGroups(v6);
  var normV4 = mapped4 || _pcParseIPv4(bare);
  if (normV4) host = normV4;
%s
  if (normV4) {
%s
  }
  if (_pcIsAnthropicV6(v6)) return PROXY;%s
  %s
}
`, modeLabel, fallbackComment, pacIPHelpersJS, proxyLine, strings.Join(domainChecks, "\n"), strings.Join(cidrChecks, "\n"), fallbackBypass, fallbackReturn)
}

func renderCorporateBypassJS(cfg *config.Config) string {
	lines := []string{
		`  if (normV4 && _pcIsLocalOrPrivateIPv4(normV4)) return "DIRECT";`,
		`  if (v6 && !mapped4 && _pcIsLocalOrPrivateIPv6(v6)) return "DIRECT";`,
		`  if ((host.indexOf(":") === -1 && !normV4 && isPlainHostName(host)) || host === "localhost" || dnsDomainIs(host, ".localhost") || dnsDomainIs(host, ".local")) return "DIRECT";`,
	}
	seen := make(map[string]struct{})
	for _, rule := range policy.SafeCorporateDomains(cfg) {
		key := fmt.Sprintf("%s|%t", rule.Domain, rule.IsSuffix)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		if rule.IsSuffix {
			lines = append(lines, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return "DIRECT";`, rule.Domain, rule.Domain))
		} else {
			lines = append(lines, fmt.Sprintf(`  if (host === "%s") return "DIRECT";`, rule.Domain))
		}
	}
	return strings.Join(lines, "\n")
}

// RenderMobilePAC generates an iOS NEProxySettings-compatible PAC script that routes only
// PeaceClaude's enabled AI domains and Anthropic CIDRs through the mobile static proxy
// without EVER falling back to DIRECT on protected domains (uses loopback blackhole port 9
// when upstream is unavailable or fail-closed locked).
func RenderMobilePAC(cfg *config.Config, upstreamMode, proxyHost string, proxyPort int, directDomains []string, failClosedLocked bool) string {
	if cfg == nil {
		cfg = config.Default()
	}

	proxyAction := "PROXY 127.0.0.1:9"
	if !failClosedLocked && strings.TrimSpace(proxyHost) != "" && proxyPort > 0 && proxyPort <= 65535 {
		switch strings.ToLower(strings.TrimSpace(upstreamMode)) {
		case "direct-socks5", "socks5":
			proxyAction = fmt.Sprintf("SOCKS5 %s:%d; SOCKS %s:%d", proxyHost, proxyPort, proxyHost, proxyPort)
		case "direct-http", "http":
			proxyAction = fmt.Sprintf("PROXY %s:%d", proxyHost, proxyPort)
		}
	}

	var directChecks []string
	seenDirect := map[string]struct{}{}
	if !cfg.Shield.ProxyAuthDomains {
		for _, raw := range directDomains {
			clean, ok := policy.ParseSafePACDomain(raw)
			if !ok {
				continue
			}
			if _, dup := seenDirect[clean]; dup {
				continue
			}
			seenDirect[clean] = struct{}{}
			directChecks = append(directChecks, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return "DIRECT";`, clean, clean))
		}
	}

	var domainChecks []string
	seen := map[string]struct{}{}
	for _, raw := range policy.EffectiveProtectedDomains(cfg) {
		clean, ok := policy.ParseSafePACDomain(raw)
		if !ok {
			continue
		}
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		domainChecks = append(domainChecks, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return PROXY;`, clean, clean))
	}
	if cfg.Shield.ProxyAuthDomains {
		for _, raw := range policy.AuthDomains() {
			clean, ok := policy.ParseSafePACDomain(raw)
			if !ok {
				continue
			}
			if _, dup := seen[clean]; dup {
				continue
			}
			seen[clean] = struct{}{}
			domainChecks = append(domainChecks, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return PROXY;`, clean, clean))
		}
	}
	for _, d := range []string{
		"o1158394.ingest.us.sentry.io",
		"o1158394.ingest.sentry.io",
		"o298668.ingest.sentry.io",
		"statsig.anthropic.com",
	} {
		if _, dup := seen[d]; !dup {
			seen[d] = struct{}{}
			domainChecks = append(domainChecks, fmt.Sprintf(`  if (dnsDomainIs(host, ".%s") || host === "%s") return PROXY;`, d, d))
		}
	}

	var cidrChecks []string
	for _, c := range policy.AnthropicV4CIDRs {
		_, ipNet, err := net.ParseCIDR(c)
		if err != nil {
			continue
		}
		mask := net.IP(ipNet.Mask).String()
		cidrChecks = append(cidrChecks, fmt.Sprintf(`    if (isInNet(host, "%s", "%s")) return PROXY;`, ipNet.IP.String(), mask))
	}

	return fmt.Sprintf(`// PeaceClaude Mobile PAC (iOS Fail-Closed) — AI domains via static IP only, all other apps DIRECT
%s
function FindProxyForURL(url, host) {
  var PROXY = "%s";
  host = host.toLowerCase().replace(/\.+$/, "");
  var bare = host.replace(/^\[|\]$/g, "");
  var z = bare.indexOf("%%");
  var bareNoZone = z >= 0 ? bare.slice(0, z) : bare;
  var v6 = _pcExpandIPv6(bareNoZone);
  var mapped4 = _pcMappedIPv4FromGroups(v6);
  var normV4 = mapped4 || _pcParseIPv4(bare);
  if (normV4) host = normV4;
%s
%s
  if (normV4) {
%s
  }
  if (_pcIsAnthropicV6(v6)) return PROXY;
  return "DIRECT";
}
`, pacIPHelpersJS, proxyAction, strings.Join(directChecks, "\n"), strings.Join(domainChecks, "\n"), strings.Join(cidrChecks, "\n"))
}
