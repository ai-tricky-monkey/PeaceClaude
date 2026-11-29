package policy

import (
	"net/netip"
	"net/url"
	"strings"
	"unicode"

	"peaceclaude/internal/config"
)

// CorporateDomainRule represents a validated, non-conflicting corporate allowlist entry.
type CorporateDomainRule struct {
	Domain   string // normalized bare hostname, e.g. "corp.example"
	IsSuffix bool   // true if configured with leading "*." or "."
}

var overbroadPublicSuffixes = map[string]bool{
	"com.cn": true, "net.cn": true, "org.cn": true, "gov.cn": true, "edu.cn": true, "ac.cn": true,
	"co.uk": true, "org.uk": true, "ac.uk": true, "gov.uk": true, "net.uk": true, "me.uk": true,
	"co.jp": true, "ne.jp": true, "or.jp": true, "ac.jp": true, "go.jp": true,
	"com.hk": true, "org.hk": true, "net.hk": true, "edu.hk": true, "gov.hk": true,
	"com.tw": true, "org.tw": true, "net.tw": true, "edu.tw": true, "gov.tw": true,
	"com.au": true, "net.au": true, "org.au": true, "edu.au": true, "gov.au": true,
	"com.sg": true, "net.sg": true, "org.sg": true, "edu.sg": true, "gov.sg": true,
	"com.my": true, "net.my": true, "org.my": true, "edu.my": true, "gov.my": true,
	"co.za": true, "org.za": true, "net.za": true, "gov.za": true, "ac.za": true,
	"co.nz": true, "net.nz": true, "org.nz": true, "ac.nz": true, "govt.nz": true,
	"co.kr": true, "ne.kr": true, "or.kr": true,
	"com.br": true, "net.br": true, "org.br": true, "gov.br": true, "edu.br": true,
	"com.mx": true,
	"co.in": true, "net.in": true, "org.in": true, "ac.in": true, "gov.in": true,
	"co.id": true, "or.id": true, "ac.id": true, "go.id": true,
	"com.vn": true, "net.vn": true, "org.vn": true,
	"co.th": true, "in.th": true, "ac.th": true, "go.th": true,
	"com.tr": true, "org.tr": true,
}

// ParseSafeCorporateDomain validates and normalizes a corporate allowlist rule.
// It rejects empty strings, whitespace/control chars, injection delimiters,
// wildcards outside leading "*.", IP/CIDR literals, single-label TLDs/hostnames,
// and overbroad multi-label public suffixes.
func ParseSafeCorporateDomain(rule string) (clean string, isSuffix bool, ok bool) {
	raw := strings.ToLower(strings.TrimSpace(rule))
	if raw == "" {
		return "", false, false
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || unicode.IsControl(r) || isUnsafeRuleDelimiter(r) {
			return "", false, false
		}
	}

	rest := raw
	if strings.HasPrefix(rest, "*.") {
		isSuffix = true
		rest = rest[2:]
	} else if strings.HasPrefix(rest, ".") {
		isSuffix = true
		rest = rest[1:]
	}
	if strings.ContainsRune(rest, '*') {
		return "", false, false
	}

	clean = strings.TrimSuffix(rest, ".")
	if clean == "" || len(clean) > 253 || strings.Contains(clean, "..") {
		return "", false, false
	}
	if _, err := netip.ParseAddr(clean); err == nil {
		return "", false, false
	}

	labels := strings.Split(clean, ".")
	if len(labels) < 2 {
		return "", false, false
	}
	for _, label := range labels {
		if !isValidHostnameLabel(label) {
			return "", false, false
		}
	}
	if isAllDigits(labels[len(labels)-1]) {
		return "", false, false
	}
	if overbroadPublicSuffixes[clean] {
		return "", false, false
	}
	return clean, isSuffix, true
}

// ConflictsWithProtectedDomain reports whether clean overlaps with any protected AI domain
// (exact match, subdomain of a protected domain, or parent domain of a protected domain).
func ConflictsWithProtectedDomain(clean string, protected []string) bool {
	clean = cleanDomain(clean)
	if clean == "" {
		return false
	}
	for _, raw := range protected {
		cd := cleanDomain(raw)
		if cd == "" {
			continue
		}
		if clean == cd || strings.HasSuffix(clean, "."+cd) || strings.HasSuffix(cd, "."+clean) {
			return true
		}
	}
	return false
}

// SafeCorporateDomains returns deduplicated, validated corporate allowlist rules
// when cfg != nil && cfg.Shield.AllowCorporateDirect.
func SafeCorporateDomains(cfg *config.Config) []CorporateDomainRule {
	if cfg == nil || !cfg.Shield.AllowCorporateDirect {
		return nil
	}
	return safeCorporateRulesRaw(cfg)
}

func safeCorporateRulesRaw(cfg *config.Config) []CorporateDomainRule {
	if cfg == nil || len(cfg.Shield.CorporateDomains) == 0 {
		return nil
	}
	protected := EffectiveProtectedDomains(cfg)
	type ruleKey struct {
		domain   string
		isSuffix bool
	}
	seen := make(map[ruleKey]struct{}, len(cfg.Shield.CorporateDomains))
	out := make([]CorporateDomainRule, 0, len(cfg.Shield.CorporateDomains))
	for _, raw := range cfg.Shield.CorporateDomains {
		clean, isSuffix, ok := ParseSafeCorporateDomain(raw)
		if !ok || ConflictsWithProtectedDomain(clean, protected) {
			continue
		}
		k := ruleKey{domain: clean, isSuffix: isSuffix}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, CorporateDomainRule{Domain: clean, IsSuffix: isSuffix})
	}
	return out
}

// ParseSafePACDomain validates and normalizes a domain or URL entry for safe embedding
// inside generated PAC JavaScript rules, rejecting control characters and JS injection delimiters.
func ParseSafePACDomain(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", false
	}
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) || isUnsafeJSDelimiter(r) {
			return "", false
		}
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		u, err := url.Parse(s)
		if err != nil {
			return "", false
		}
		s = strings.ToLower(strings.TrimSpace(u.Hostname()))
		if s == "" {
			return "", false
		}
	} else if strings.ContainsRune(s, '/') {
		return "", false
	}

	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimPrefix(s, ".")
	s = strings.TrimSuffix(s, ".")
	if s == "" || strings.ContainsRune(s, '*') {
		return "", false
	}
	hasLeftBracket := strings.HasPrefix(s, "[")
	hasRightBracket := strings.HasSuffix(s, "]")
	if hasLeftBracket != hasRightBracket {
		return "", false
	}
	ipCandidate := s
	if hasLeftBracket && hasRightBracket {
		ipCandidate = s[1 : len(s)-1]
		if strings.ContainsAny(ipCandidate, "[]") {
			return "", false
		}
	} else if strings.ContainsAny(s, "[]") {
		return "", false
	}
	if addr, err := netip.ParseAddr(ipCandidate); err == nil {
		unmapped := addr.Unmap().WithZone("")
		if unmapped.IsLoopback() || unmapped.IsPrivate() || unmapped.IsLinkLocalUnicast() ||
			unmapped.IsLinkLocalMulticast() || unmapped.IsInterfaceLocalMulticast() ||
			unmapped.IsMulticast() || unmapped.IsUnspecified() || IsPrivateNonLoopbackIP(unmapped.String()) {
			return "", false
		}
		return unmapped.String(), true
	}
	if _, ok := parseFlexibleIPv4(ipCandidate); ok {
		return "", false
	}
	if strings.ContainsRune(s, ':') || len(s) > 253 || strings.Contains(s, "..") {
		return "", false
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return "", false
	}
	for _, label := range labels {
		if !isValidHostnameLabel(label) {
			return "", false
		}
	}
	if isAllDigits(labels[len(labels)-1]) {
		return "", false
	}
	return s, true
}

func isUnsafeRuleDelimiter(r rune) bool {
	switch r {
	case ';', ',', '<', '>', '/', ':', '\\', '"', '\'', '`', '(', ')', '[', ']':
		return true
	}
	return false
}

func isUnsafeJSDelimiter(r rune) bool {
	switch r {
	case ';', ',', '<', '>', '\\', '"', '\'', '`', '(', ')':
		return true
	}
	return false
}

func isValidHostnameLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
		return false
	}
	for _, r := range label {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
			return false
		}
	}
	return true
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
