package multiprofile

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

// ProductAccountInfo contains non-sensitive account identity metadata parsed
// read-only from local product state files. Secrets (tokens, keys, cookies)
// are never extracted, cached, or returned.
type ProductAccountInfo struct {
	DisplayName        string `json:"display_name,omitempty"`
	Email              string `json:"email,omitempty"`
	Plan               string `json:"plan,omitempty"`
	PlanTier           string `json:"plan_tier,omitempty"` // "free" | "pro" | "max"
	SubscriptionStatus string `json:"subscription_status,omitempty"`
	AuthMethod         string `json:"auth_method,omitempty"`
	AccountID          string `json:"account_id,omitempty"`
	AvatarURL          string `json:"avatar_url,omitempty"`
	PrivacyMode        *bool  `json:"privacy_mode,omitempty"`
	LastRefresh        string `json:"last_refresh,omitempty"`
	SubscriptionUntil  string `json:"subscription_until,omitempty"`
	Source             string `json:"source,omitempty"`
}

type accountCacheKey struct {
	product string
	path    string
}

type accountCacheEntry struct {
	modTimeNano int64
	size        int64
	info        *ProductAccountInfo
}

var (
	accountCacheMu sync.RWMutex
	accountCache   = map[accountCacheKey]accountCacheEntry{}
)

func cloneAccountInfo(in *ProductAccountInfo) *ProductAccountInfo {
	if in == nil {
		return nil
	}
	cp := *in
	if in.PrivacyMode != nil {
		v := *in.PrivacyMode
		cp.PrivacyMode = &v
	}
	return &cp
}

func hasUsefulAccountInfo(a *ProductAccountInfo) bool {
	if a == nil {
		return false
	}
	return a.DisplayName != "" || a.Email != "" || a.Plan != "" || a.AuthMethod != "" || a.AccountID != ""
}

// InspectProductAccount parses non-sensitive local account metadata for the given
// product profile without making any network requests.
func InspectProductAccount(product, rootDir, activeDir string) *ProductAccountInfo {
	switch product {
	case "codex":
		return inspectCodexAccount(activeDir)
	case "antigravity":
		return inspectAntigravityAccount(rootDir, activeDir)
	case "cursor":
		home := rootDir
		if filepath.Base(activeDir) == ".cursor" {
			home = filepath.Dir(activeDir)
		}
		return inspectCursorAccount(home)
	case "gemini":
		return inspectGeminiAccount(activeDir)
	default:
		return nil
	}
}

func lookupAccountCache(product, filePath string) (info *ProductAccountInfo, hit bool, modNano, size int64) {
	fi, err := os.Stat(filePath)
	if err != nil || fi.IsDir() {
		return nil, false, 0, 0
	}
	modNano = fi.ModTime().UnixNano()
	size = fi.Size()
	accountCacheMu.RLock()
	entry, ok := accountCache[accountCacheKey{product: product, path: filePath}]
	accountCacheMu.RUnlock()
	if ok && entry.modTimeNano == modNano && entry.size == size {
		return cloneAccountInfo(entry.info), true, modNano, size
	}
	return nil, false, modNano, size
}

func storeAccountCache(product, filePath string, modNano, size int64, info *ProductAccountInfo) {
	if modNano == 0 && size == 0 {
		return
	}
	accountCacheMu.Lock()
	accountCache[accountCacheKey{product: product, path: filePath}] = accountCacheEntry{
		modTimeNano: modNano,
		size:        size,
		info:        cloneAccountInfo(info),
	}
	accountCacheMu.Unlock()
}

func sanitizeAvatarURL(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "https://") {
		return ""
	}
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return ""
		}
	}
	return s
}

func decodeJWTPayload(token string) map[string]any {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 || parts[1] == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func strField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func mapField(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}

func shortID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if idx := strings.LastIndex(s, "|"); idx >= 0 && idx+1 < len(s) {
		s = s[idx+1:]
	}
	if len(s) > 12 {
		return s[:8]
	}
	return s
}

func normalizeCodexPlan(raw string) (label, tier string) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pro":
		return "Pro", "max"
	case "plus":
		return "Plus", "pro"
	case "team":
		return "Team", "max"
	case "enterprise":
		return "Enterprise", "max"
	case "edu":
		return "Edu", "pro"
	case "free":
		return "Free", "free"
	default:
		t := strings.TrimSpace(raw)
		if t == "" {
			return "", ""
		}
		return t, ""
	}
}

func normalizeCursorPlan(raw string) (label, tier string) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ultra":
		return "Ultra", "max"
	case "pro":
		return "Pro", "pro"
	case "pro_trial":
		return "Pro Trial", "pro"
	case "business":
		return "Business", "max"
	case "enterprise":
		return "Enterprise", "max"
	case "free":
		return "Free", "free"
	default:
		t := strings.TrimSpace(raw)
		if t == "" {
			return "", ""
		}
		return t, ""
	}
}

func inferPlanTier(plan string) string {
	low := strings.ToLower(strings.TrimSpace(plan))
	switch {
	case strings.Contains(low, "ultra") || strings.Contains(low, "max") || strings.Contains(low, "enterprise"):
		return "max"
	case strings.Contains(low, "pro") || strings.Contains(low, "plus") || strings.Contains(low, "team") || strings.Contains(low, "premium"):
		return "pro"
	case strings.Contains(low, "free"):
		return "free"
	default:
		return ""
	}
}

func formatOAuthProvider(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "google", "google-oauth2":
		return "Google OAuth"
	case "github":
		return "GitHub OAuth"
	case "apple":
		return "Apple OAuth"
	case "microsoft":
		return "Microsoft OAuth"
	case "auth0":
		return "Email / Auth0"
	default:
		return strings.TrimSpace(raw)
	}
}

func inspectCodexAccount(activeDir string) *ProductAccountInfo {
	fp := filepath.Join(activeDir, "auth.json")
	if cached, hit, modNano, size := lookupAccountCache("codex", fp); hit {
		return cached
	} else if modNano == 0 && size == 0 {
		return nil
	} else {
		raw, err := os.ReadFile(fp)
		if err != nil {
			storeAccountCache("codex", fp, modNano, size, nil)
			return nil
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			storeAccountCache("codex", fp, modNano, size, nil)
			return nil
		}
		tokens := mapField(doc, "tokens")
		idPayload := decodeJWTPayload(strField(tokens, "id_token"))
		accessPayload := decodeJWTPayload(strField(tokens, "access_token"))
		idAuth := mapField(idPayload, "https://api.openai.com/auth")
		accessAuth := mapField(accessPayload, "https://api.openai.com/auth")
		accessProfile := mapField(accessPayload, "https://api.openai.com/profile")

		info := &ProductAccountInfo{
			DisplayName:       firstNonEmpty(strField(idPayload, "name"), strField(accessProfile, "name")),
			Email:             firstNonEmpty(strField(idPayload, "email"), strField(accessProfile, "email")),
			LastRefresh:       strField(doc, "last_refresh"),
			SubscriptionUntil: firstNonEmpty(strField(idAuth, "chatgpt_subscription_active_until"), strField(accessAuth, "chatgpt_subscription_active_until")),
			Source:            "auth.json",
		}
		planRaw := firstNonEmpty(strField(idAuth, "chatgpt_plan_type"), strField(accessAuth, "chatgpt_plan_type"))
		info.Plan, info.PlanTier = normalizeCodexPlan(planRaw)

		if prov := formatOAuthProvider(strField(idPayload, "auth_provider")); prov != "" {
			info.AuthMethod = prov
		} else if strings.EqualFold(strField(doc, "auth_mode"), "chatgpt") {
			info.AuthMethod = "ChatGPT OAuth"
		} else if strField(doc, "OPENAI_API_KEY") != "" {
			info.AuthMethod = "OpenAI API Key"
		}

		accID := firstNonEmpty(
			strField(tokens, "account_id"),
			strField(idAuth, "chatgpt_account_id"),
			strField(accessAuth, "chatgpt_account_id"),
			strField(idAuth, "user_id"),
			strField(accessAuth, "user_id"),
		)
		info.AccountID = shortID(accID)

		if !hasUsefulAccountInfo(info) {
			info = nil
		}
		storeAccountCache("codex", fp, modNano, size, info)
		return cloneAccountInfo(info)
	}
}

func resolveSQLiteBin() string {
	const sysSQLite = "/usr/bin/sqlite3"
	if fi, err := os.Stat(sysSQLite); err == nil && !fi.IsDir() {
		return sysSQLite
	}
	if p, err := exec.LookPath("sqlite3"); err == nil {
		return p
	}
	return ""
}

func querySQLiteItemTable(dbPath string, keys []string) map[string]string {
	if len(keys) == 0 {
		return nil
	}
	bin := resolveSQLiteBin()
	if bin == "" {
		return nil
	}
	quoted := make([]string, 0, len(keys))
	for _, k := range keys {
		quoted = append(quoted, "'"+strings.ReplaceAll(k, "'", "''")+"'")
	}
	query := "SELECT key, hex(CAST(value AS BLOB)) FROM ItemTable WHERE key IN (" + strings.Join(quoted, ",") + ");"
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-cmd", ".timeout 600", "-readonly", "-batch", "-noheader", dbPath, query)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	res := make(map[string]string, len(keys))
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, h, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		if b, derr := hex.DecodeString(strings.TrimSpace(h)); derr == nil {
			res[k] = string(b)
		}
	}
	return res
}

func vscdbCandidates(homeDir, appName string) []string {
	return []string{
		filepath.Join(homeDir, "Library", "Application Support", appName, "User", "globalStorage", "state.vscdb"),
		filepath.Join(homeDir, ".config", appName, "User", "globalStorage", "state.vscdb"),
		filepath.Join(homeDir, "AppData", "Roaming", appName, "User", "globalStorage", "state.vscdb"),
	}
}

func findFirstExistingFile(paths []string) string {
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

// Lightweight protobuf wire reader (no external dependencies).
type protoField struct {
	num  uint64
	wire uint64
	data []byte
}

func readVarint(b []byte, idx int) (uint64, int, bool) {
	var val uint64
	var shift uint
	for idx < len(b) && shift < 64 {
		c := b[idx]
		idx++
		val |= uint64(c&0x7f) << shift
		if c&0x80 == 0 {
			return val, idx, true
		}
		shift += 7
	}
	return 0, idx, false
}

func parseProtoFields(b []byte) ([]protoField, bool) {
	var out []protoField
	idx := 0
	for idx < len(b) {
		key, next, ok := readVarint(b, idx)
		if !ok {
			return nil, false
		}
		idx = next
		num := key >> 3
		wire := key & 7
		if num == 0 {
			return nil, false
		}
		switch wire {
		case 0: // varint
			_, next, ok = readVarint(b, idx)
			if !ok {
				return nil, false
			}
			idx = next
		case 1: // fixed64
			if idx+8 > len(b) {
				return nil, false
			}
			idx += 8
		case 2: // length-delimited
			ln, next, ok := readVarint(b, idx)
			if !ok || next+int(ln) > len(b) || int(ln) < 0 {
				return nil, false
			}
			out = append(out, protoField{num: num, wire: wire, data: b[next : next+int(ln)]})
			idx = next + int(ln)
		case 5: // fixed32
			if idx+4 > len(b) {
				return nil, false
			}
			idx += 4
		default:
			return nil, false
		}
	}
	return out, true
}

func findProtoBytes(fields []protoField, num uint64) []byte {
	for _, f := range fields {
		if f.num == num && f.wire == 2 {
			return f.data
		}
	}
	return nil
}

func decodeBase64Flexible(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(strings.TrimRight(s, "="))
}

func appFileCandidates(rootDir, appName, fileName string) []string {
	return []string{
		filepath.Join(rootDir, "Library", "Application Support", appName, fileName),
		filepath.Join(rootDir, ".config", appName, fileName),
		filepath.Join(rootDir, "AppData", "Roaming", appName, fileName),
	}
}

type antigravityCandidate struct {
	info     *ProductAccountInfo
	ts       time.Time
	priority int // smaller wins tie: app_storage(0) < token_usage(1) < state.vscdb(2) < cli(3)
}

func inspectAntigravityAppStorage(rootDir string) (*ProductAccountInfo, time.Time) {
	fp := findFirstExistingFile(appFileCandidates(rootDir, "Antigravity", "app_storage.json"))
	if fp == "" {
		return nil, time.Time{}
	}
	if cached, hit, modNano, size := lookupAccountCache("antigravity-app-storage", fp); hit {
		if modNano > 0 {
			return cached, time.Unix(0, modNano)
		}
		return cached, time.Time{}
	} else if modNano == 0 && size == 0 {
		return nil, time.Time{}
	} else {
		var info *ProductAccountInfo
		if raw, err := os.ReadFile(fp); err == nil {
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err == nil {
				email := strField(doc, "agy.onboarding.lastLoginUsername")
				if email != "" {
					info = &ProductAccountInfo{
						Email:      email,
						AuthMethod: "Google OAuth",
						Source:     "app_storage.json",
					}
				}
			}
		}
		storeAccountCache("antigravity-app-storage", fp, modNano, size, info)
		return cloneAccountInfo(info), time.Unix(0, modNano)
	}
}

func inspectAntigravityTokenUsageArchive(activeDir string) (*ProductAccountInfo, time.Time) {
	fp := filepath.Join(activeDir, "token_usage_archive_v2.json")
	if cached, hit, modNano, size := lookupAccountCache("antigravity-usage-archive", fp); hit {
		ts := time.Unix(0, modNano)
		if cached != nil && cached.LastRefresh != "" {
			if parsed, err := time.Parse(time.RFC3339Nano, cached.LastRefresh); err == nil {
				ts = parsed
			}
		}
		return cached, ts
	} else if modNano == 0 && size == 0 {
		return nil, time.Time{}
	} else {
		var info *ProductAccountInfo
		ts := time.Unix(0, modNano)
		if raw, err := os.ReadFile(fp); err == nil {
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err == nil {
				ps := mapField(doc, "planStatus")
				email := strField(ps, "email")
				plan := firstNonEmpty(strField(ps, "tierName"), strField(ps, "planName"))
				tier := firstNonEmpty(inferPlanTier(strField(ps, "tierKey")), inferPlanTier(plan))
				updatedAt := strField(ps, "updatedAt")
				if updatedAt != "" {
					if parsed, perr := time.Parse(time.RFC3339Nano, updatedAt); perr == nil {
						ts = parsed
					}
				}
				cand := &ProductAccountInfo{
					Email:       email,
					Plan:        plan,
					PlanTier:    tier,
					LastRefresh: updatedAt,
					Source:      "token_usage_archive_v2.json",
				}
				if cand.Email != "" {
					cand.AuthMethod = "Google OAuth"
				}
				if hasUsefulAccountInfo(cand) {
					info = cand
				}
			}
		}
		storeAccountCache("antigravity-usage-archive", fp, modNano, size, info)
		return cloneAccountInfo(info), ts
	}
}

func inspectAntigravityVSCDB(rootDir string) (*ProductAccountInfo, time.Time) {
	dbPath := findFirstExistingFile(vscdbCandidates(rootDir, "Antigravity"))
	if dbPath == "" {
		return nil, time.Time{}
	}
	if cached, hit, modNano, size := lookupAccountCache("antigravity", dbPath); hit {
		return cached, time.Unix(0, modNano)
	} else if modNano == 0 && size == 0 {
		return nil, time.Time{}
	} else {
		rows := querySQLiteItemTable(dbPath, []string{
			"antigravityUnifiedStateSync.userStatus",
			"antigravity.profileUrl",
		})
		var info *ProductAccountInfo
		if usRaw := strings.TrimSpace(rows["antigravityUnifiedStateSync.userStatus"]); usRaw != "" {
			if outer, err := decodeBase64Flexible(usRaw); err == nil {
				if topFields, ok := parseProtoFields(outer); ok {
					if f1 := findProtoBytes(topFields, 1); len(f1) > 0 {
						if f1Fields, ok := parseProtoFields(f1); ok {
							if f2 := findProtoBytes(f1Fields, 2); len(f2) > 0 {
								if f2Fields, ok := parseProtoFields(f2); ok {
									if innerB64 := string(findProtoBytes(f2Fields, 1)); innerB64 != "" {
										if inner, err := decodeBase64Flexible(innerB64); err == nil {
											if uf, ok := parseProtoFields(inner); ok {
												cand := &ProductAccountInfo{
													DisplayName: strings.TrimSpace(string(findProtoBytes(uf, 3))),
													Email:       strings.TrimSpace(string(findProtoBytes(uf, 7))),
													AvatarURL:   sanitizeAvatarURL(firstNonEmpty(string(findProtoBytes(uf, 38)), rows["antigravity.profileUrl"])),
													Source:      "state.vscdb",
												}
												if planMsg := findProtoBytes(uf, 36); len(planMsg) > 0 {
													if pf, ok := parseProtoFields(planMsg); ok {
														cand.Plan = firstNonEmpty(
															string(findProtoBytes(pf, 2)),
															string(findProtoBytes(pf, 3)),
															string(findProtoBytes(pf, 1)),
														)
														cand.PlanTier = inferPlanTier(cand.Plan)
													}
												}
												if cand.Email != "" || cand.DisplayName != "" {
													cand.AuthMethod = "Google OAuth"
												}
												if hasUsefulAccountInfo(cand) {
													info = cand
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
		storeAccountCache("antigravity", dbPath, modNano, size, info)
		return cloneAccountInfo(info), time.Unix(0, modNano)
	}
}

func inspectAntigravityCLIAuth(rootDir string) (*ProductAccountInfo, time.Time) {
	cliAuth := filepath.Join(rootDir, ".gemini", "antigravity-cli", "auth.json")
	if cached, hit, modNano, size := lookupAccountCache("antigravity-cli", cliAuth); hit {
		return cached, time.Unix(0, modNano)
	} else if modNano == 0 && size == 0 {
		return nil, time.Time{}
	} else {
		var info *ProductAccountInfo
		if raw, err := os.ReadFile(cliAuth); err == nil {
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err == nil {
				cand := &ProductAccountInfo{
					DisplayName: strField(doc, "name"),
					Email:       strField(doc, "email"),
					Source:      "antigravity-cli/auth.json",
				}
				if cand.Email != "" || cand.DisplayName != "" {
					cand.AuthMethod = "Google OAuth"
					info = cand
				}
			}
		}
		storeAccountCache("antigravity-cli", cliAuth, modNano, size, info)
		return cloneAccountInfo(info), time.Unix(0, modNano)
	}
}

func inspectAntigravityAccount(rootDir, activeDir string) *ProductAccountInfo {
	var cands []antigravityCandidate
	if info, ts := inspectAntigravityAppStorage(rootDir); hasUsefulAccountInfo(info) {
		cands = append(cands, antigravityCandidate{info: info, ts: ts, priority: 0})
	}
	if info, ts := inspectAntigravityTokenUsageArchive(activeDir); hasUsefulAccountInfo(info) {
		cands = append(cands, antigravityCandidate{info: info, ts: ts, priority: 1})
	}
	if info, ts := inspectAntigravityVSCDB(rootDir); hasUsefulAccountInfo(info) {
		cands = append(cands, antigravityCandidate{info: info, ts: ts, priority: 2})
	}
	if info, ts := inspectAntigravityCLIAuth(rootDir); hasUsefulAccountInfo(info) {
		cands = append(cands, antigravityCandidate{info: info, ts: ts, priority: 3})
	}
	if len(cands) == 0 {
		return nil
	}

	// Select the newest source as primary; tie-break by priority (app_storage > token_usage > vscdb > cli).
	bestIdx := 0
	for i := 1; i < len(cands); i++ {
		if cands[i].ts.After(cands[bestIdx].ts) ||
			(cands[i].ts.Equal(cands[bestIdx].ts) && cands[i].priority < cands[bestIdx].priority) {
			bestIdx = i
		}
	}
	merged := cloneAccountInfo(cands[bestIdx].info)

	// Merge complementary fields ONLY from sources matching the primary email (never mix accounts).
	for i := range cands {
		if i == bestIdx {
			continue
		}
		other := cands[i].info
		if merged.Email != "" {
			if other.Email == "" || !strings.EqualFold(merged.Email, other.Email) {
				continue
			}
		} else if other.Email != "" {
			continue
		}
		if merged.DisplayName == "" && other.DisplayName != "" {
			merged.DisplayName = other.DisplayName
		}
		if merged.Plan == "" && other.Plan != "" {
			merged.Plan = other.Plan
		}
		if merged.PlanTier == "" && other.PlanTier != "" {
			merged.PlanTier = other.PlanTier
		}
		if merged.AvatarURL == "" && other.AvatarURL != "" {
			merged.AvatarURL = other.AvatarURL
		}
		if merged.LastRefresh == "" && other.LastRefresh != "" {
			merged.LastRefresh = other.LastRefresh
		}
		if merged.AuthMethod == "" && other.AuthMethod != "" {
			merged.AuthMethod = other.AuthMethod
		}
	}
	return merged
}

func inspectCursorAccount(homeDir string) *ProductAccountInfo {
	dbPath := findFirstExistingFile(vscdbCandidates(homeDir, "Cursor"))
	if dbPath == "" {
		return nil
	}
	if cached, hit, modNano, size := lookupAccountCache("cursor", dbPath); hit {
		return cached
	} else if modNano == 0 && size == 0 {
		return nil
	} else {
		rows := querySQLiteItemTable(dbPath, []string{
			"cursorAuth/cachedEmail",
			"cursorAuth/cachedSignUpType",
			"cursorAuth/cachedScopedProfile",
			"cursorAuth/stripeMembershipType",
			"cursorAuth/stripeSubscriptionStatus",
			"cursor.agentsWindow.requestAccount",
		})
		if len(rows) == 0 {
			storeAccountCache("cursor", dbPath, modNano, size, nil)
			return nil
		}
		info := &ProductAccountInfo{
			Email:              strings.TrimSpace(rows["cursorAuth/cachedEmail"]),
			AuthMethod:         formatOAuthProvider(rows["cursorAuth/cachedSignUpType"]),
			SubscriptionStatus: strings.TrimSpace(rows["cursorAuth/stripeSubscriptionStatus"]),
			Source:             "state.vscdb",
		}
		info.Plan, info.PlanTier = normalizeCursorPlan(rows["cursorAuth/stripeMembershipType"])

		if profRaw := strings.TrimSpace(rows["cursorAuth/cachedScopedProfile"]); profRaw != "" {
			var prof map[string]any
			if err := json.Unmarshal([]byte(profRaw), &prof); err == nil {
				info.DisplayName = firstNonEmpty(strField(prof, "displayName"), info.DisplayName)
				info.AvatarURL = sanitizeAvatarURL(strField(prof, "pictureUrl"))
				info.AccountID = firstNonEmpty(shortID(strField(prof, "authId")), info.AccountID)
			}
		}
		if reqRaw := strings.TrimSpace(rows["cursor.agentsWindow.requestAccount"]); reqRaw != "" {
			var req map[string]any
			if err := json.Unmarshal([]byte(reqRaw), &req); err == nil {
				if pm, ok := req["privacyMode"].(bool); ok {
					info.PrivacyMode = &pm
				}
				if info.AccountID == "" {
					info.AccountID = shortID(strField(req, "authId"))
				}
			}
		}
		if !hasUsefulAccountInfo(info) {
			info = nil
		}
		storeAccountCache("cursor", dbPath, modNano, size, info)
		return cloneAccountInfo(info)
	}
}

func inspectGeminiAccount(activeDir string) *ProductAccountInfo {
	info := &ProductAccountInfo{}
	gaPath := filepath.Join(activeDir, "google_accounts.json")
	if raw, err := os.ReadFile(gaPath); err == nil {
		var ga map[string]any
		if err := json.Unmarshal(raw, &ga); err == nil {
			if active := strField(ga, "active"); active != "" {
				info.Email = active
				info.AuthMethod = "Google OAuth"
				info.Source = "google_accounts.json"
			}
		}
	}
	if info.Email == "" {
		ocPath := filepath.Join(activeDir, "oauth_creds.json")
		if raw, err := os.ReadFile(ocPath); err == nil {
			var oc map[string]any
			if err := json.Unmarshal(raw, &oc); err == nil {
				if pl := decodeJWTPayload(strField(oc, "id_token")); pl != nil {
					info.Email = strField(pl, "email")
					info.DisplayName = strField(pl, "name")
					info.AvatarURL = sanitizeAvatarURL(strField(pl, "picture"))
					if info.Email != "" || info.DisplayName != "" {
						info.AuthMethod = "Google OAuth"
						info.Source = "oauth_creds.json"
					}
				}
			}
		}
	}
	stPath := filepath.Join(activeDir, "settings.json")
	if raw, err := os.ReadFile(stPath); err == nil {
		var st map[string]any
		if err := json.Unmarshal(raw, &st); err == nil {
			authType := strField(mapField(mapField(st, "security"), "auth"), "selectedType")
			if authType == "" {
				authType = strField(st, "selectedAuthType")
			}
			switch strings.ToLower(authType) {
			case "gemini-api-key":
				if info.AuthMethod == "" {
					info.AuthMethod = "Gemini API Key"
				}
				if info.Source == "" {
					info.Source = "settings.json"
				}
			case "vertex-ai":
				if info.AuthMethod == "" {
					info.AuthMethod = "Vertex AI"
				}
				if info.Source == "" {
					info.Source = "settings.json"
				}
			}
		}
	}
	if !hasUsefulAccountInfo(info) {
		return nil
	}
	return info
}
