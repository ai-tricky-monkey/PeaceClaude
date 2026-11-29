package clitools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	ansiPattern       = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	exactSemverLine   = regexp.MustCompile(`^v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)(?:\+[0-9A-Za-z.-]+)?$`)
	inlineSemverToken = regexp.MustCompile(`(?:^|[^0-9A-Za-z._/-])v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)(?:\+[0-9A-Za-z.-]+)?(?:$|[^0-9A-Za-z.-])`)

	redactNPMToken    = regexp.MustCompile(`npm_[A-Za-z0-9_-]{6,}`)
	redactAuthTokenKV = regexp.MustCompile(`(?i)(_authToken\s*=\s*)(\S+)`)
	redactBearer      = regexp.MustCompile(`(?i)(Bearer\s+)(\S+)`)
	redactBasicAuth   = regexp.MustCompile(`(://)([^/\s:@]+:[^/\s@]+)(@)`)
)

// StripANSI removes ANSI escape sequences from command output.
func StripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

type semver struct {
	major int
	minor int
	patch int
	pre   []string
}

func parseSemver(raw string) (semver, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V")
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	core := s
	var preStr string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		core = s[:idx]
		preStr = s[idx+1:]
		if preStr == "" {
			return semver{}, false
		}
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	nums := make([]int, 3)
	for i, p := range parts {
		if p == "" || (len(p) > 1 && p[0] == '0') {
			return semver{}, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return semver{}, false
		}
		nums[i] = n
	}
	var pre []string
	if preStr != "" {
		pre = strings.Split(preStr, ".")
		for _, id := range pre {
			if id == "" {
				return semver{}, false
			}
			for i := 0; i < len(id); i++ {
				c := id[i]
				if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '-') {
					return semver{}, false
				}
			}
		}
	}
	return semver{major: nums[0], minor: nums[1], patch: nums[2], pre: pre}, true
}

// IsValidSemver reports whether s is a valid semantic version string.
func IsValidSemver(s string) bool {
	_, ok := parseSemver(s)
	return ok
}

// ExtractVersion extracts a canonical semantic version (without leading "v")
// from multi-line or noisy CLI version output.
func ExtractVersion(raw string) string {
	clean := strings.ReplaceAll(StripANSI(raw), "\r\n", "\n")
	clean = strings.ReplaceAll(clean, "\r", "\n")
	lines := strings.Split(clean, "\n")

	// Prefer standalone version lines from bottom to top (handles config warnings above the version line).
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if m := exactSemverLine.FindStringSubmatch(line); len(m) == 2 {
			if _, ok := parseSemver(m[1]); ok {
				return m[1]
			}
		}
	}

	// Fall back to inline version tokens from bottom to top.
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		matches := inlineSemverToken.FindAllStringSubmatch(line, -1)
		for j := len(matches) - 1; j >= 0; j-- {
			if len(matches[j]) >= 2 {
				if _, ok := parseSemver(matches[j][1]); ok {
					return matches[j][1]
				}
			}
		}
	}
	return ""
}

// CompareSemver compares two semantic versions numerically.
// Returns -1 if a < b, 0 if a == b, and 1 if a > b.
func CompareSemver(a, b string) int {
	sa, oka := parseSemver(a)
	sb, okb := parseSemver(b)
	if !oka || !okb {
		switch {
		case oka && !okb:
			return 1
		case !oka && okb:
			return -1
		case a < b:
			return -1
		case a > b:
			return 1
		default:
			return 0
		}
	}
	if sa.major != sb.major {
		return cmpInt(sa.major, sb.major)
	}
	if sa.minor != sb.minor {
		return cmpInt(sa.minor, sb.minor)
	}
	if sa.patch != sb.patch {
		return cmpInt(sa.patch, sb.patch)
	}
	if len(sa.pre) == 0 && len(sb.pre) == 0 {
		return 0
	}
	if len(sa.pre) == 0 {
		return 1
	}
	if len(sb.pre) == 0 {
		return -1
	}
	limit := len(sa.pre)
	if len(sb.pre) < limit {
		limit = len(sb.pre)
	}
	for i := 0; i < limit; i++ {
		if c := comparePreIdent(sa.pre[i], sb.pre[i]); c != 0 {
			return c
		}
	}
	return cmpInt(len(sa.pre), len(sb.pre))
}

func comparePreIdent(a, b string) int {
	na, oka := parseDigits(a)
	nb, okb := parseDigits(b)
	switch {
	case oka && okb:
		return cmpInt(na, nb)
	case oka && !okb:
		return -1
	case !oka && okb:
		return 1
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func parseDigits(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// IsUpdateAvailable reports true only when both current and latest are valid semvers
// and latest is strictly newer than current.
func IsUpdateAvailable(current, latest string) bool {
	if !IsValidSemver(current) || !IsValidSemver(latest) {
		return false
	}
	return CompareSemver(current, latest) < 0
}

// SanitizeOutput strips ANSI sequences, redacts credentials/tokens, and keeps the trailing maxBytes/20 lines.
func SanitizeOutput(raw string, maxBytes int) string {
	if maxBytes <= 0 {
		maxBytes = 2048
	}
	s := StripANSI(raw)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = redactNPMToken.ReplaceAllString(s, "[REDACTED]")
	s = redactAuthTokenKV.ReplaceAllString(s, "${1}[REDACTED]")
	s = redactBearer.ReplaceAllString(s, "${1}[REDACTED]")
	s = redactBasicAuth.ReplaceAllString(s, "${1}[REDACTED]${3}")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > 20 {
		lines = append([]string{"..."}, lines[len(lines)-19:]...)
		s = strings.Join(lines, "\n")
	}
	if len(s) > maxBytes {
		tail := s[len(s)-maxBytes:]
		if idx := strings.IndexByte(tail, '\n'); idx > 0 && idx < len(tail)-1 {
			tail = tail[idx+1:]
		}
		s = fmt.Sprintf("...\n%s", tail)
	}
	return s
}
