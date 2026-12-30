package multiprofile

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makeTestJWT(payload map[string]any) string {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	b, _ := json.Marshal(payload)
	pl := base64.RawURLEncoding.EncodeToString(b)
	return hdr + "." + pl + ".sig"
}

func protoVarint(v uint64) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(buf[:], v)
	return buf[:n]
}

func protoBytesField(num uint64, data []byte) []byte {
	var out []byte
	out = append(out, protoVarint((num<<3)|2)...)
	out = append(out, protoVarint(uint64(len(data)))...)
	out = append(out, data...)
	return out
}

func seedItemTable(t *testing.T, dbPath string, kv map[string]string) {
	t.Helper()
	bin := resolveSQLiteBin()
	if bin == "" {
		t.Skip("sqlite3 not available")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	sb.WriteString("CREATE TABLE IF NOT EXISTS ItemTable (key TEXT UNIQUE ON CONFLICT REPLACE, value BLOB);\n")
	for k, v := range kv {
		ek := strings.ReplaceAll(k, "'", "''")
		ev := strings.ReplaceAll(v, "'", "''")
		sb.WriteString("INSERT INTO ItemTable (key, value) VALUES ('" + ek + "', '" + ev + "');\n")
	}
	cmd := exec.Command(bin, dbPath, sb.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("seed sqlite %s failed: %v\n%s", dbPath, err, string(out))
	}
}

func TestInspectCodexAccount(t *testing.T) {
	// 1. OAuth JWT
	dir := t.TempDir()
	idTok := makeTestJWT(map[string]any{
		"name":          "Alice Example",
		"email":         "alice@example.com",
		"auth_provider": "google",
		"https://api.openai.com/auth": map[string]any{
			"chatgpt_plan_type":                 "pro",
			"chatgpt_account_id":                "12345678-abcd-ef01-2345-6789abcdef01",
			"chatgpt_subscription_active_until": "2027-01-15T00:00:00+00:00",
		},
	})
	raw, _ := json.Marshal(map[string]any{
		"auth_mode":    "chatgpt",
		"last_refresh": "2026-12-20T10:00:00Z",
		"tokens": map[string]any{
			"id_token":      idTok,
			"access_token":  "secret-should-never-surface",
			"refresh_token": "refresh-should-never-surface",
		},
	})
	authPath := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(authPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	got := InspectProductAccount("codex", dir, dir)
	if got == nil {
		t.Fatal("expected codex account info")
	}
	if got.DisplayName != "Alice Example" || got.Email != "alice@example.com" || got.Plan != "Pro" || got.PlanTier != "max" || got.AuthMethod != "Google OAuth" || got.AccountID != "12345678" || got.SubscriptionUntil != "2027-01-15T00:00:00+00:00" {
		t.Fatalf("unexpected codex account info: %+v", got)
	}

	// Cache invalidation on file update (switch to API key mode)
	apiRaw, _ := json.Marshal(map[string]any{"OPENAI_API_KEY": "sk-test-placeholder"})
	if err := os.WriteFile(authPath, apiRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(authPath, future, future)
	got2 := InspectProductAccount("codex", dir, dir)
	if got2 == nil || got2.AuthMethod != "OpenAI API Key" || got2.Email != "" {
		t.Fatalf("expected cache invalidated API key info, got %+v", got2)
	}

	// Corrupt JSON gracefully returns nil
	badDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(badDir, "auth.json"), []byte("{not-json"), 0o600)
	if bad := InspectProductAccount("codex", badDir, badDir); bad != nil {
		t.Fatalf("expected nil for corrupt json, got %+v", bad)
	}
}

func TestInspectCursorAccount(t *testing.T) {
	home := t.TempDir()
	dbPath := filepath.Join(home, "Library", "Application Support", "Cursor", "User", "globalStorage", "state.vscdb")
	seedItemTable(t, dbPath, map[string]string{
		"cursorAuth/cachedEmail":              "bob@example.com",
		"cursorAuth/cachedSignUpType":         "Google",
		"cursorAuth/cachedScopedProfile":      `{"authId":"google-oauth2|user_01ABCDEF123456","displayName":"Bob Tester","pictureUrl":"javascript:alert(1)"}`,
		"cursorAuth/stripeMembershipType":     "ultra",
		"cursorAuth/stripeSubscriptionStatus": "active",
		"cursor.agentsWindow.requestAccount":  `{"authId":"google-oauth2|user_01ABCDEF123456","privacyMode":true}`,
	})
	got := InspectProductAccount("cursor", home, filepath.Join(home, ".cursor"))
	if got == nil {
		t.Fatal("expected cursor account info")
	}
	if got.DisplayName != "Bob Tester" || got.Email != "bob@example.com" || got.Plan != "Ultra" || got.PlanTier != "max" || got.SubscriptionStatus != "active" || got.AuthMethod != "Google OAuth" || got.AccountID != "user_01A" {
		t.Fatalf("unexpected cursor info: %+v", got)
	}
	if got.AvatarURL != "" {
		t.Fatalf("non-https avatar URL must be dropped, got %q", got.AvatarURL)
	}
	if got.PrivacyMode == nil || !*got.PrivacyMode {
		t.Fatalf("expected privacy_mode=true, got %+v", got.PrivacyMode)
	}
}

func TestInspectAntigravityAccount(t *testing.T) {
	home := t.TempDir()
	dbPath := filepath.Join(home, "Library", "Application Support", "Antigravity", "User", "globalStorage", "state.vscdb")

	var planMsg []byte
	planMsg = append(planMsg, protoBytesField(1, []byte("g1-ultra-tier"))...)
	planMsg = append(planMsg, protoBytesField(2, []byte("Google AI Ultra"))...)

	var innerUser []byte
	innerUser = append(innerUser, protoBytesField(3, []byte("Carol Demo"))...)
	innerUser = append(innerUser, protoBytesField(7, []byte("carol@example.com"))...)
	innerUser = append(innerUser, protoBytesField(36, planMsg)...)
	innerUser = append(innerUser, protoBytesField(38, []byte("https://example.com/avatar.png"))...)

	innerB64 := base64.StdEncoding.EncodeToString(innerUser)
	f2 := protoBytesField(1, []byte(innerB64))
	var f1 []byte
	f1 = append(f1, protoBytesField(1, []byte("userStatusSentinelKey"))...)
	f1 = append(f1, protoBytesField(2, f2)...)
	outer := protoBytesField(1, f1)

	seedItemTable(t, dbPath, map[string]string{
		"antigravityUnifiedStateSync.userStatus": base64.StdEncoding.EncodeToString(outer),
	})

	got := InspectProductAccount("antigravity", home, filepath.Join(home, ".gemini", "antigravity"))
	if got == nil {
		t.Fatal("expected antigravity account info")
	}
	if got.DisplayName != "Carol Demo" || got.Email != "carol@example.com" || got.Plan != "Google AI Ultra" || got.PlanTier != "max" || got.AuthMethod != "Google OAuth" || got.AvatarURL != "https://example.com/avatar.png" {
		t.Fatalf("unexpected antigravity info: %+v", got)
	}

	// Corrupt base64 degrades to nil without error
	badHome := t.TempDir()
	badDB := filepath.Join(badHome, "Library", "Application Support", "Antigravity", "User", "globalStorage", "state.vscdb")
	seedItemTable(t, badDB, map[string]string{
		"antigravityUnifiedStateSync.userStatus": "%%%corrupt%%%",
	})
	if bad := InspectProductAccount("antigravity", badHome, filepath.Join(badHome, ".gemini", "antigravity")); bad != nil {
		t.Fatalf("expected nil for corrupt protobuf, got %+v", bad)
	}
}

func makeAntigravityUserStatusB64(name, email, plan, avatar string) string {
	var planMsg []byte
	planMsg = append(planMsg, protoBytesField(2, []byte(plan))...)
	var innerUser []byte
	innerUser = append(innerUser, protoBytesField(3, []byte(name))...)
	innerUser = append(innerUser, protoBytesField(7, []byte(email))...)
	innerUser = append(innerUser, protoBytesField(36, planMsg)...)
	innerUser = append(innerUser, protoBytesField(38, []byte(avatar))...)
	innerB64 := base64.StdEncoding.EncodeToString(innerUser)
	f2 := protoBytesField(1, []byte(innerB64))
	var f1 []byte
	f1 = append(f1, protoBytesField(1, []byte("userStatusSentinelKey"))...)
	f1 = append(f1, protoBytesField(2, f2)...)
	return base64.StdEncoding.EncodeToString(protoBytesField(1, f1))
}

func TestInspectAntigravityPrefersNewestSourceAndPreventsCrossAccountMerge(t *testing.T) {
	now := time.Now().UTC()
	stale := now.Add(-30 * 24 * time.Hour)

	// 场景 1: 旧 IDE state.vscdb (30天前) + 新版 app_storage.json & token_usage_archive_v2.json (当前)
	home1 := t.TempDir()
	active1 := filepath.Join(home1, ".gemini", "antigravity")
	_ = os.MkdirAll(active1, 0o700)
	db1 := filepath.Join(home1, "Library", "Application Support", "Antigravity", "User", "globalStorage", "state.vscdb")
	seedItemTable(t, db1, map[string]string{
		"antigravityUnifiedStateSync.userStatus": makeAntigravityUserStatusB64("Old IDE User", "old@example.com", "Google AI Pro", "https://example.com/old.png"),
	})
	_ = os.Chtimes(db1, stale, stale)

	as1 := filepath.Join(home1, "Library", "Application Support", "Antigravity", "app_storage.json")
	_ = os.WriteFile(as1, []byte(`{"agy.onboarding.lastLoginUsername":"current@example.com"}`), 0o600)
	_ = os.Chtimes(as1, now, now)

	tu1 := filepath.Join(active1, "token_usage_archive_v2.json")
	tuRaw, _ := json.Marshal(map[string]any{
		"planStatus": map[string]any{
			"email":     "current@example.com",
			"tierKey":   "ultra",
			"tierName":  "Google AI Ultra 5x",
			"planName":  "Pro",
			"updatedAt": now.Format(time.RFC3339),
		},
	})
	_ = os.WriteFile(tu1, tuRaw, 0o600)
	_ = os.Chtimes(tu1, now, now)

	got1 := InspectProductAccount("antigravity", home1, active1)
	if got1 == nil {
		t.Fatal("expected antigravity account info")
	}
	if got1.Email != "current@example.com" || got1.Plan != "Google AI Ultra 5x" || got1.PlanTier != "max" {
		t.Fatalf("expected newest account + ultra 5x plan, got %+v", got1)
	}
	if got1.DisplayName != "" || got1.AvatarURL != "" {
		t.Fatalf("must NOT merge DisplayName/AvatarURL from stale different email, got %+v", got1)
	}

	// 场景 2a: 同邮箱时允许安全互补 DisplayName + AvatarURL + Plan
	home2 := t.TempDir()
	active2 := filepath.Join(home2, ".gemini", "antigravity")
	_ = os.MkdirAll(active2, 0o700)
	db2 := filepath.Join(home2, "Library", "Application Support", "Antigravity", "User", "globalStorage", "state.vscdb")
	seedItemTable(t, db2, map[string]string{
		"antigravityUnifiedStateSync.userStatus": makeAntigravityUserStatusB64("Same User", "same@example.com", "Google AI Ultra", "https://example.com/same.png"),
	})
	_ = os.Chtimes(db2, stale, stale)
	as2 := filepath.Join(home2, "Library", "Application Support", "Antigravity", "app_storage.json")
	_ = os.WriteFile(as2, []byte(`{"agy.onboarding.lastLoginUsername":"SAME@example.com"}`), 0o600)
	_ = os.Chtimes(as2, now, now)

	got2 := InspectProductAccount("antigravity", home2, active2)
	if got2 == nil || !strings.EqualFold(got2.Email, "same@example.com") || got2.DisplayName != "Same User" || got2.AvatarURL != "https://example.com/same.png" || got2.Plan != "Google AI Ultra" {
		t.Fatalf("expected same-email field merge, got %+v", got2)
	}

	// 场景 2b: state.vscdb 更新时优先采用 state.vscdb
	home3 := t.TempDir()
	active3 := filepath.Join(home3, ".gemini", "antigravity")
	_ = os.MkdirAll(active3, 0o700)
	as3 := filepath.Join(home3, "Library", "Application Support", "Antigravity", "app_storage.json")
	_ = os.MkdirAll(filepath.Dir(as3), 0o700)
	_ = os.WriteFile(as3, []byte(`{"agy.onboarding.lastLoginUsername":"older@example.com"}`), 0o600)
	_ = os.Chtimes(as3, stale, stale)
	db3 := filepath.Join(home3, "Library", "Application Support", "Antigravity", "User", "globalStorage", "state.vscdb")
	seedItemTable(t, db3, map[string]string{
		"antigravityUnifiedStateSync.userStatus": makeAntigravityUserStatusB64("Newer IDE", "newer@example.com", "Google AI Pro", "https://example.com/newer.png"),
	})
	_ = os.Chtimes(db3, now, now)

	got3 := InspectProductAccount("antigravity", home3, active3)
	if got3 == nil || got3.Email != "newer@example.com" || got3.DisplayName != "Newer IDE" || got3.Plan != "Google AI Pro" {
		t.Fatalf("expected newer state.vscdb to win, got %+v", got3)
	}
}

func TestInspectGeminiAccount(t *testing.T) {
	// Case 1: active=null + gemini-api-key must NOT fake logged-in email
	dir1 := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir1, "google_accounts.json"), []byte(`{"active":null,"old":["old@example.com"]}`), 0o600)
	_ = os.WriteFile(filepath.Join(dir1, "settings.json"), []byte(`{"security":{"auth":{"selectedType":"gemini-api-key"}}}`), 0o600)
	g1 := InspectProductAccount("gemini", dir1, dir1)
	if g1 == nil || g1.Email != "" || g1.AuthMethod != "Gemini API Key" {
		t.Fatalf("unexpected gemini api-key info: %+v", g1)
	}
	ok1, hint1 := detectProductAuthWithAccount("gemini", dir1, dir1, g1)
	if !ok1 || !strings.Contains(hint1, "Gemini API Key") {
		t.Fatalf("unexpected gemini auth hint: ok=%v hint=%q", ok1, hint1)
	}

	// Case 2: active email in google_accounts.json
	dir2 := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir2, "google_accounts.json"), []byte(`{"active":"dave@example.com","old":[]}`), 0o600)
	g2 := InspectProductAccount("gemini", dir2, dir2)
	if g2 == nil || g2.Email != "dave@example.com" || g2.AuthMethod != "Google OAuth" {
		t.Fatalf("unexpected gemini active oauth info: %+v", g2)
	}

	// Case 3: oauth_creds.json JWT fallback
	dir3 := t.TempDir()
	tok := makeTestJWT(map[string]any{"email": "eve@example.com", "name": "Eve OAuth"})
	raw, _ := json.Marshal(map[string]any{"id_token": tok})
	_ = os.WriteFile(filepath.Join(dir3, "oauth_creds.json"), raw, 0o600)
	g3 := InspectProductAccount("gemini", dir3, dir3)
	if g3 == nil || g3.Email != "eve@example.com" || g3.DisplayName != "Eve OAuth" || g3.Source != "oauth_creds.json" {
		t.Fatalf("unexpected gemini jwt info: %+v", g3)
	}
}
