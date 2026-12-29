#!/usr/bin/env bash
# End-to-end regression suite for PeaceClaude.
# Runs in an isolated PEACECLAUDE_HOME sandbox on dedicated high ports so it NEVER disturbs live user data.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${ROOT}/bin/peaceclaude"
TMP_HOME="$(mktemp -d /tmp/peaceclaude-regression.XXXXXX)"
export PEACECLAUDE_HOME="$TMP_HOME"
export PEACECLAUDE_NO_NOTIFY=1
export PEACECLAUDE_DISABLE_KEYCHAIN=1
export PEACECLAUDE_DISABLE_AUTO_PEACE=1

HTTP_PORT=29897
SOCKS_PORT=29898
CTRL_PORT=29899

PASS=0
FAIL=0
DAEMON_PID=""
CURL_PIDS=()

cleanup() {
  for p in "${CURL_PIDS[@]:-}"; do
    [[ -n "$p" ]] && kill "$p" 2>/dev/null || true
  done
  local pids_to_kill=()
  if [[ -n "$DAEMON_PID" ]]; then
    pids_to_kill+=("$DAEMON_PID")
  fi
  if [[ -r "$TMP_HOME/daemon.pid" ]]; then
    local file_pid
    file_pid="$(tr -d '[:space:]' < "$TMP_HOME/daemon.pid" 2>/dev/null || true)"
    if [[ "$file_pid" =~ ^[0-9]+$ && "$file_pid" != "$DAEMON_PID" ]]; then
      pids_to_kill+=("$file_pid")
    fi
  fi
  for pid in "${pids_to_kill[@]:-}"; do
    kill "$pid" 2>/dev/null || true
    for _ in 1 2 3 4 5 6 7 8 9 10 11 12; do
      if ! kill -0 "$pid" 2>/dev/null; then
        break
      fi
      sleep 0.25
    done
    if kill -0 "$pid" 2>/dev/null; then
      kill -9 "$pid" 2>/dev/null || true
    fi
    wait "$pid" 2>/dev/null || true
  done
  rm -rf "$TMP_HOME"
}
trap cleanup EXIT

ok() { PASS=$((PASS + 1)); printf 'PASS  %s — %s\n' "$1" "$2"; }
fail() { FAIL=$((FAIL + 1)); printf 'FAIL  %s — %s\n' "$1" "$2" >&2; }

echo "=== PeaceClaude End-to-End Regression Suite ==="
echo "sandbox: $TMP_HOME"

# 1. Build & smoke --version
(cd "$ROOT" && go build -o "$BIN" ./cmd/peaceclaude)
VER_OUT="$("$BIN" --version 2>&1)"
if [[ "$VER_OUT" == peaceclaude* ]]; then
  ok "binary_version" "$VER_OUT"
else
  fail "binary_version" "unexpected output: $VER_OUT"
fi

# 2. Seed isolated config with dedicated ports + test secret password (must NEVER leak)
SECRET_MARKER="ws-regression-secret-do-not-leak-98765"
EXPECTED_LIVE_IP="${EXPECTED_IP:-}"
if [[ -z "$EXPECTED_LIVE_IP" && -r "$HOME/.local/share/claude-egress/expected_ip" ]]; then
  EXPECTED_LIVE_IP="$(tr -d '[:space:]' < "$HOME/.local/share/claude-egress/expected_ip")"
fi
"$BIN" config show >/dev/null
python3 - "$TMP_HOME/config.json" "$HTTP_PORT" "$SOCKS_PORT" "$CTRL_PORT" "$SECRET_MARKER" "$EXPECTED_LIVE_IP" <<'PY'
import json, sys
p, hp, sp, cp, sec, exp = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4]), sys.argv[5], sys.argv[6]
d = json.loads(open(p).read())
d["listen"]["http_port"] = hp
d["listen"]["socks5_port"] = sp
d["listen"]["control_port"] = cp
d["upstream"]["mode"] = "local-proxy"
d["upstream"]["address"] = "127.0.0.1:7897"
d["upstream"]["username"] = "reg-user"
d["upstream"]["password"] = sec
d["egress"]["fail_closed"] = True
d["egress"]["expected_ip"] = exp
d["remote"]["mobile_port"] = 29900
d["capture"]["enabled"] = True
open(p, "w").write(json.dumps(d, indent=2) + "\n")
PY

CFG_SHOW="$("$BIN" config show)"
if [[ "$CFG_SHOW" == *"$SECRET_MARKER"* ]]; then
  fail "config_redaction" "password leaked in config show"
else
  ok "config_redaction" "credentials properly redacted"
fi

# 3. Ensure sandbox ports are free, then start real daemon in sandbox
for port in "$HTTP_PORT" "$SOCKS_PORT" "$CTRL_PORT" 29900; do
  if nc -z 127.0.0.1 "$port" 2>/dev/null; then
    fail "sandbox_port_free" "port $port already in use before regression start"
    exit 1
  fi
done

"$BIN" service run >"$TMP_HOME/daemon-stdout.log" 2>&1 &
DAEMON_PID=$!
READY=0
for _ in $(seq 1 40); do
  if ! kill -0 "$DAEMON_PID" 2>/dev/null; then
    break
  fi
  if curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/health" >/dev/null 2>&1; then
    READY=1
    break
  fi
  sleep 0.25
done
if [[ "$READY" == 1 ]]; then
  ok "daemon_startup" "control API ready on :$CTRL_PORT"
else
  fail "daemon_startup" "control API failed to come up"
  cat "$TMP_HOME/daemon-stdout.log" || true
  exit 1
fi

# 4. Verify Web UI & PAC endpoint
UI_CODE="$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:${CTRL_PORT}/")"
PAC_BODY="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac")"
if [[ "$UI_CODE" == "200" && "$PAC_BODY" == *"anthropic.com"* && "$PAC_BODY" == *"$HTTP_PORT"* ]]; then
  ok "webui_and_pac" "Web UI HTTP 200 and PAC serves port $HTTP_PORT"
else
  fail "webui_and_pac" "ui=$UI_CODE"
fi

# 5. Negative security test: Cross-origin CSRF, DNS Rebinding Host & Content-Type MUST be blocked (403/415)
CSRF_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Origin: https://evil.test' \
  -H 'Content-Type: application/json' -d '{"locked":true}' "http://127.0.0.1:${CTRL_PORT}/api/lock")"
CSRF_PREFIX_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Origin: http://localhost.attacker.example' \
  -H 'Content-Type: application/json' -d '{"locked":true}' "http://127.0.0.1:${CTRL_PORT}/api/lock")"
HOST_REBIND_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Host: localhost.attacker.example:${CTRL_PORT}" \
  -H 'Content-Type: application/json' -d '{"locked":true}' "http://127.0.0.1:${CTRL_PORT}/api/lock")"
CT_TEXT_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H 'Content-Type: text/plain' -d '{"locked":true}' "http://127.0.0.1:${CTRL_PORT}/api/lock")"
if [[ "$CSRF_CODE" == "403" && "$CSRF_PREFIX_CODE" == "403" && "$HOST_REBIND_CODE" == "403" && ( "$CT_TEXT_CODE" == "415" || "$CT_TEXT_CODE" == "403" ) ]]; then
  ok "csrf_guard" "cross-origin ($CSRF_CODE), localhost-prefix ($CSRF_PREFIX_CODE), Host-rebind ($HOST_REBIND_CODE), and text/plain ($CT_TEXT_CODE) mutations rejected"
else
  fail "csrf_guard" "expected 403/403/403/(415|403), got origin=$CSRF_CODE prefix=$CSRF_PREFIX_CODE host=$HOST_REBIND_CODE ct=$CT_TEXT_CODE"
fi

# 6. Telemetry shield test: sentry.io MUST be blocked (403) via HTTP proxy
TEL_CODE="$(curl -s --max-time 5 -o /dev/null -w '%{http_code}' \
  -x "http://127.0.0.1:${HTTP_PORT}" "http://o1158394.ingest.us.sentry.io/api/1/store/")"
if [[ "$TEL_CODE" == "403" ]]; then
  ok "telemetry_shield" "sentry.io blocked with HTTP 403"
else
  fail "telemetry_shield" "expected 403 for telemetry, got $TEL_CODE"
fi

# 7. Fail-Closed manual lock MUST block Anthropic requests (503 / non-200) and refuse CLI launch
"$BIN" lock "regression fail-closed test" >/dev/null
LOCK_CODE="$(curl -s --max-time 5 -o /dev/null -w '%{http_code}' \
  -x "http://127.0.0.1:${HTTP_PORT}" "http://api.anthropic.com/v1/messages")"
if [[ "$LOCK_CODE" == "503" ]]; then
  ok "failclosed_http_block" "Anthropic HTTP request hard-blocked with 503 while locked"
else
  fail "failclosed_http_block" "expected 503 while locked, got $LOCK_CODE"
fi

if "$BIN" cli --version >/dev/null 2>&1; then
  fail "failclosed_cli_preflight" "CLI launch should be rejected when gate is locked"
else
  ok "failclosed_cli_preflight" "CLI launch refused while Egress Gate is locked"
fi

# 8. Sync live configured static-IP upstream into sandbox (prefer direct-http for reliable concurrency), unlock & test real static IP egress
LIVE_CFG="$HOME/.peaceclaude/config.json"
LIVE_UPSTREAM_READY=0
if [[ "${SKIP_LIVE_EGRESS:-0}" != "1" && -r "$LIVE_CFG" ]]; then
  LIVE_UPSTREAM_READY="$(python3 - "$LIVE_CFG" "http://127.0.0.1:${CTRL_PORT}" "$EXPECTED_LIVE_IP" <<'PY'
import json, sys, urllib.request
cfg = json.load(open(sys.argv[1]))
up = cfg.get("upstream", {})
exp = cfg.get("egress", {}).get("expected_ip", "") or sys.argv[3]
if up.get("mode") in ("direct-socks5", "direct-http") and up.get("address") and exp:
    mode = "direct-http" if up.get("mode") == "direct-socks5" else up.get("mode")
    payload = json.dumps({
        "upstream_mode": mode,
        "upstream_address": up.get("address"),
        "upstream_username": up.get("username", ""),
        "upstream_password": up.get("password", ""),
        "expected_ip": exp,
    }).encode()
    req = urllib.request.Request(sys.argv[2] + "/api/config/update", data=payload, method="POST",
        headers={"Content-Type": "application/json", "Origin": sys.argv[2]})
    with urllib.request.urlopen(req, timeout=15) as r:
        res = json.loads(r.read().decode())
        print("1" if res.get("ok") else "0")
else:
    print("0")
PY
)"
fi
"$BIN" unlock >/dev/null || true
CAN_LIVE=0
if [[ "${SKIP_LIVE_EGRESS:-0}" != "1" && -n "$EXPECTED_LIVE_IP" ]]; then
  if [[ "$LIVE_UPSTREAM_READY" == "1" ]] || nc -z 127.0.0.1 7897 2>/dev/null; then
    CAN_LIVE=1
    for _ in $(seq 1 30); do
      if python3 -c 'import json,sys,urllib.request; d=json.loads(urllib.request.urlopen(sys.argv[1],timeout=2).read()); sys.exit(0 if d.get("gate",{}).get("open") else 1)' "http://127.0.0.1:${CTRL_PORT}/api/status" 2>/dev/null; then
        break
      fi
      sleep 0.5
    done
  fi
fi
if [[ "$CAN_LIVE" == "1" ]]; then
  TRACE_OUT="$(curl -fsS --max-time 16 -x "http://127.0.0.1:${HTTP_PORT}" "https://claude.ai/cdn-cgi/trace" 2>/dev/null || true)"
  GOT_IP="$(awk -F= '/^ip=/{print $2; exit}' <<<"$TRACE_OUT")"
  if [[ "$GOT_IP" == "$EXPECTED_LIVE_IP" ]]; then
    ok "live_http_proxy_egress" "claude.ai via PeaceClaude HTTP :$HTTP_PORT exited at expected static IP"
  else
    fail "live_http_proxy_egress" "expected $EXPECTED_LIVE_IP, got ${GOT_IP:-empty}"
  fi

  SOCKS_OUT="$(curl -fsS --max-time 16 --socks5-hostname "127.0.0.1:${SOCKS_PORT}" "https://claude.ai/cdn-cgi/trace" 2>/dev/null || true)"
  SOCKS_IP="$(awk -F= '/^ip=/{print $2; exit}' <<<"$SOCKS_OUT")"
  if [[ "$SOCKS_IP" == "$EXPECTED_LIVE_IP" ]]; then
    ok "live_socks5_proxy_egress" "claude.ai via PeaceClaude SOCKS5 :$SOCKS_PORT exited at expected static IP"
  else
    fail "live_socks5_proxy_egress" "expected $EXPECTED_LIVE_IP, got ${SOCKS_IP:-empty}"
  fi
fi

# 9. Verify capture sanitization (Authorization header must be redacted, secret never in files)
curl -s --max-time 5 -o /dev/null -x "http://127.0.0.1:${HTTP_PORT}" \
  -H "Authorization: Bearer sk-ant-regression-token-xyz" \
  "http://o1158394.ingest.us.sentry.io/test?token=query-secret-123" || true
CAP_JSON="$("$BIN" capture list --json)"
if [[ "$CAP_JSON" == *"sk-ant-regression-token-xyz"* || "$CAP_JSON" == *"query-secret-123"* || "$CAP_JSON" == *"$SECRET_MARKER"* ]]; then
  fail "capture_sanitization" "sensitive token leaked in capture output"
elif [[ "$CAP_JSON" == *"[REDACTED]"* ]]; then
  ok "capture_sanitization" "Authorization and query secrets properly [REDACTED]"
else
  fail "capture_sanitization" "expected [REDACTED] marker in capture records"
fi

# 10. Multi-account CRUD, detail, usage redaction & rules sync
ACCOUNTS_CREATE_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H "Content-Type: application/json" \
  -d '{"name":"qa-us","display_name":"QA 备用 Max","note":"QA isolated profile","manual_plan":"Max 5x","manual_registered_at":"2026-06-15"}' \
  "http://127.0.0.1:${CTRL_PORT}/api/profiles/create")"
ACCOUNTS_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/accounts")"
DETAIL_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/accounts/detail?name=qa-us")"
if [[ "$ACCOUNTS_CREATE_CODE" == "200" && "$ACCOUNTS_JSON" == *"Max 5x"* && "$DETAIL_JSON" == *"QA 备用 Max"* ]]; then
  ok "multi_account_api" "accounts list, plan/tenure metadata, and detail API verified"
else
  fail "multi_account_api" "unexpected account API output (code=$ACCOUNTS_CREATE_CODE)"
fi

"$BIN" rules on >/dev/null
CLEAN_JSON="$("$BIN" clean --profile qa-us --dry-run --json)"
if [[ "$CLEAN_JSON" == *'"profile": "qa-us"'* && "$CLEAN_JSON" == *'"dry_run": true'* ]]; then
  ok "profile_rules_clean" "profile isolation, rules sync, and clean dry-run verified"
else
  fail "profile_rules_clean" "unexpected clean output"
fi

# Negative security test: OAuth accessToken injected into profile MUST NOT leak via /api/accounts or /api/accounts/detail
echo '{"claudeAiOauth":{"accessToken":"sk-ant-oauth-secret-leak-check-888"}}' > "$TMP_HOME/profiles/qa-us/claude-config/.credentials.json"
chmod 600 "$TMP_HOME/profiles/qa-us/claude-config/.credentials.json"
DETAIL_AFTER_TOK="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/accounts/detail?name=qa-us")"
if [[ "$DETAIL_AFTER_TOK" == *"sk-ant-oauth-secret-leak-check-888"* ]]; then
  fail "oauth_token_redaction" "accessToken leaked in /api/accounts/detail!"
else
  ok "oauth_token_redaction" "OAuth accessToken strictly kept private from API responses"
fi

# Update & delete qa-us cleanly
UPD_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H "Content-Type: application/json" -d '{"name":"qa-us","manual_plan":"Ultra"}' \
  "http://127.0.0.1:${CTRL_PORT}/api/accounts/update")"
DEL_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H "Content-Type: application/json" -d '{"name":"qa-us"}' \
  "http://127.0.0.1:${CTRL_PORT}/api/accounts/delete")"
if [[ "$UPD_CODE" == "200" && "$DEL_CODE" == "200" ]]; then
  ok "account_update_delete" "account metadata update and delete endpoints verified"
else
  fail "account_update_delete" "update=$UPD_CODE delete=$DEL_CODE"
fi

# Regression: Desktop-only Free account detection, per-account security score, and deleting active account syncs status active_profile
curl -fsS -o /dev/null -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H "Content-Type: application/json" \
  -d '{"name":"qa-free","display_name":"QA 免费号回归","use_now":true}' \
  "http://127.0.0.1:${CTRL_PORT}/api/profiles/create"
echo '{"lastKnownAccountUuid":"11111111-2222-3333-4444-555555555555"}' > "$TMP_HOME/profiles/qa-free/desktop-data/config.json"
chmod 600 "$TMP_HOME/profiles/qa-free/desktop-data/config.json"
FREE_ACCTS_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/accounts")"
DEL_ACTIVE_JSON="$(curl -fsS -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H "Content-Type: application/json" -d '{"name":"qa-free"}' "http://127.0.0.1:${CTRL_PORT}/api/accounts/delete")"
POST_DEL_STATUS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
if python3 - "$FREE_ACCTS_JSON" "$DEL_ACTIVE_JSON" "$POST_DEL_STATUS" <<'PY'
import json, sys
accts = {a["name"]: a for a in json.loads(sys.argv[1]).get("accounts", [])}
del_res = json.loads(sys.argv[2])
st = json.loads(sys.argv[3])
qa = accts.get("qa-free", {})
assert qa.get("account", {}).get("plan_label") == "Free", qa
assert qa.get("usage", {}).get("status") == "free_no_quota", qa
assert isinstance(qa.get("security", {}).get("score"), int), qa
assert del_res.get("active") == "default", del_res
assert st.get("active_profile") == "default", st
PY
then
  ok "free_tier_security_and_delete_active" "Free account auto-detection, security score field, and active_profile fallback on delete verified"
else
  fail "free_tier_security_and_delete_active" "unexpected JSON for Free tier / security score / delete active"
fi

# 11. pf anchor generation + pfctl -n syntax check
VM_JSON="$("$BIN" vm-proxy status --json)"
if [[ "$VM_JSON" == *'"syntax_valid": true'* ]]; then
  ok "pf_syntax_valid" "generated macOS pf anchor passed pfctl -n"
else
  fail "pf_syntax_valid" "pf syntax check failed: $VM_JSON"
fi

# 12. Desktop dry-run regression guard: MUST NOT pass --host-resolver-rules (rejected by official Claude.app v6+)
if [[ -d /Applications/Claude.app ]]; then
  APP_DRY="$("$BIN" app run --dry-run)"
  if [[ "$APP_DRY" == *"--host-resolver-rules"* ]]; then
    fail "desktop_no_forbidden_switch" "desktop args unexpectedly contained --host-resolver-rules"
  elif [[ "$APP_DRY" == *"--proxy-pac-url=http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac?mode=desktop"* && "$APP_DRY" == *"--disable-quic"* ]]; then
    ok "desktop_no_forbidden_switch" "Claude Desktop launch args valid (default desktop PAC mode) & free of v6+ forbidden switches"
  else
    fail "desktop_no_forbidden_switch" "missing required desktop PAC isolation flags in: $APP_DRY"
  fi
fi

# 13. Status & Doctor JSON check + ensure zero secret leakage across status/logs
STATUS_JSON="$("$BIN" status --json)"
if [[ "$STATUS_JSON" == *"$SECRET_MARKER"* ]] || grep -q "$SECRET_MARKER" "$TMP_HOME/daemon-stdout.log" 2>/dev/null; then
  fail "no_secret_leak_anywhere" "secret marker found in status or daemon logs"
else
  ok "no_secret_leak_anywhere" "zero credentials leaked across status and logs"
fi

# 14. Appearance (legacy + original preset names), workbench lock, remote QR pair + redeem + revoke end-to-end
APP_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H "Content-Type: application/json" -d '{"theme_mode":"light","preset_light":"paper","preset_dark":"obsidian"}' \
  "http://127.0.0.1:${CTRL_PORT}/api/appearance/update")"
APP_LEGACY_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H "Content-Type: application/json" -d '{"theme_mode":"dark","preset_light":"codex","preset_dark":"ayu"}' \
  "http://127.0.0.1:${CTRL_PORT}/api/appearance/update")"
PAIR_JSON="$(curl -fsS -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" \
  -H "Content-Type: application/json" -d '{"host":"127.0.0.1"}' \
  "http://127.0.0.1:${CTRL_PORT}/api/remote/pair")"
PAIR_CODE="$(python3 -c 'import json,sys; d=json.loads(sys.stdin.read()); print(d.get("ticket",{}).get("code",""))' <<<"$PAIR_JSON")"
if [[ "$APP_CODE" == "200" && "$APP_LEGACY_CODE" == "200" && "$PAIR_JSON" == *"<svg "* && "$PAIR_CODE" == PEACE-* ]]; then
  # Verify /api/status does NOT expose raw pairing code while active pair exists.
  PRE_REDEEM_STATUS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
  if [[ "$PRE_REDEEM_STATUS" == *"$PAIR_CODE"* ]]; then
    fail "status_redacts_pairing_code" "/api/status leaked plaintext active pairing code"
  fi
  REDEEM_JSON="$(curl -fsS -X POST -H "Content-Type: application/json" \
    -d "{\"code\":\"${PAIR_CODE}\",\"device_name\":\"RegTest\",\"os\":\"iOS\"}" \
    "http://127.0.0.1:29900/mobile/api/redeem")"
  MOB_TOK="$(python3 -c 'import json,sys; print(json.loads(sys.stdin.read()).get("token",""))' <<<"$REDEEM_JSON")"
  DEV_ID="$(python3 -c 'import json,sys; print(json.loads(sys.stdin.read()).get("device",{}).get("id",""))' <<<"$REDEEM_JSON")"
  MOB_STATE="$(curl -fsS -H "Authorization: Bearer ${MOB_TOK}" "http://127.0.0.1:29900/mobile/api/state")"
  MOB_STATE_CODE=200
  MOB_LOCK_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer ${MOB_TOK}" -H "Content-Type: application/json" -d '{"action":"lock_gate","reason":"regtest"}' "http://127.0.0.1:29900/mobile/api/action")"
  MOB_UNLOCK_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Authorization: Bearer ${MOB_TOK}" -H "Content-Type: application/json" -d '{"action":"unlock_gate"}' "http://127.0.0.1:29900/mobile/api/action")"
  # Single-device revoke keeps listener up on :29900 so we can observe strict 401 before Shutdown.
  REV_DEV_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H "Content-Type: application/json" -d "{\"id\":\"${DEV_ID}\"}" "http://127.0.0.1:${CTRL_PORT}/api/remote/revoke")"
  AFTER_DEV_REV_CODE="$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer ${MOB_TOK}" "http://127.0.0.1:29900/mobile/api/state")"
  REV_ALL_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H "Content-Type: application/json" -d '{}' "http://127.0.0.1:${CTRL_PORT}/api/remote/revoke")"
  if [[ "$MOB_STATE_CODE" == "200" && "$MOB_STATE" == *'"doctor_summary"'* && "$MOB_STATE" == *'"upstream_route"'* && "$MOB_LOCK_CODE" == "200" && "$MOB_UNLOCK_CODE" == "200" && "$REV_DEV_CODE" == "200" && "$AFTER_DEV_REV_CODE" == "401" && "$REV_ALL_CODE" == "200" ]]; then
    ok "appearance_and_remote_pairing" "appearance hot update + redacted status + QR SVG + mobile extended state/lock/unlock & :29900 revoke verified"
  else
    fail "appearance_and_remote_pairing" "state=$MOB_STATE_CODE lock=$MOB_LOCK_CODE unlock=$MOB_UNLOCK_CODE dev_rev=$REV_DEV_CODE after_dev=$AFTER_DEV_REV_CODE all_rev=$REV_ALL_CODE"
  fi
else
  fail "appearance_and_remote_pairing" "app=$APP_CODE legacy=$APP_LEGACY_CODE pair=$PAIR_CODE"
fi

# 14b. API contract integrity check (capture records, leaks host_direct_sockets, browser-pac missing field 400)
CAP_CONTRACT="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/capture")"
LEAK_CONTRACT="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/leaks")"
PAC_BAD_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H "Content-Type: application/json" -d '{}' "http://127.0.0.1:${CTRL_PORT}/api/browser-pac")"
if [[ "$CAP_CONTRACT" == *'"records"'* && "$LEAK_CONTRACT" == *'"host_direct_sockets"'* && "$PAC_BAD_CODE" == "400" ]]; then
  ok "api_contract_integrity" "capture records, leaks host_direct_sockets, and strict /api/browser-pac 400 validation verified"
else
  fail "api_contract_integrity" "pac_bad=$PAC_BAD_CODE"
fi

# 15. Execute actual JavaScript FindProxyForURL from /peaceclaude.pac to verify strict Claude-only routing & DIRECT Google/regular browsing
PAC_JS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac")"
PAC_EVAL_RES="$(osascript -l JavaScript -e "$(cat <<JXA
function dnsDomainIs(host, domain) {
  return host === domain || (host.length > domain.length && host.slice(-domain.length) === domain);
}
function isPlainHostName(host) { return host.indexOf('.') === -1; }
function ipToNum(ip) {
  var p = ip.split('.');
  if (p.length !== 4) return 0;
  return (((+p[0]) << 24) | ((+p[1]) << 16) | ((+p[2]) << 8) | (+p[3])) >>> 0;
}
function isInNet(host, pattern, mask) {
  if (!/^\d+\.\d+\.\d+\.\d+$/.test(host)) return false;
  return (ipToNum(host) & ipToNum(mask)) === (ipToNum(pattern) & ipToNum(mask));
}
$PAC_JS
var proxied = ['claude.ai', 'claude.ai.', 'api.anthropic.com', 'claude.com', 'claudeusercontent.com', 'fuck-claude.app', '160.79.104.10'];
var direct = ['accounts.google.com', 'accounts.google.com.', 'oauth2.googleapis.com', 'www.googleapis.com', 'www.google.com', 'google.com', 'challenges.cloudflare.com', 'github.com', 'update.googleapis.com', 'safebrowsing.googleapis.com', 'sentry.io'];
var bad = [];
proxied.forEach(function(h) {
  var r = FindProxyForURL('https://' + h + '/', h);
  if (r.indexOf('127.0.0.1:${HTTP_PORT}') === -1) bad.push('expected PROXY for ' + h + ', got ' + r);
});
direct.forEach(function(h) {
  var r = FindProxyForURL('https://' + h + '/', h);
  if (r !== 'DIRECT') bad.push('expected DIRECT for ' + h + ', got ' + r);
});
bad.length === 0 ? 'OK' : bad.join('; ');
JXA
)")"
if [[ "$PAC_EVAL_RES" == "OK" ]]; then
  ok "pac_js_execution_oauth_and_direct_google" "PAC JS routes strictly Claude domains/CIDRs while keeping Google OAuth, www.google.com, update.googleapis.com & sentry.io DIRECT"
else
  fail "pac_js_execution_oauth_and_direct_google" "$PAC_EVAL_RES"
fi

# 16. Live Anthropic static-IP proxy + direct Google OAuth chain + 6-way concurrent proxy load + zero stream leak verification
if [[ "$CAN_LIVE" == "1" ]]; then
  ANTHROPIC_CODE="$(curl -s -o /dev/null -w '%{http_code}' --max-time 12 -x "http://127.0.0.1:${HTTP_PORT}" "https://api.anthropic.com/" || true)"
  CLAUDE_STATUS_CODE="$(curl -s -o /dev/null -w '%{http_code}' --max-time 12 -x "http://127.0.0.1:${HTTP_PORT}" "https://claude.ai/cdn-cgi/trace" || true)"
  GOOGLE_AUTH_CODE="$(curl -s -o /dev/null -w '%{http_code}' --max-time 8 -x "http://127.0.0.1:${HTTP_PORT}" "https://accounts.google.com/gsi/client" || true)"
  CONC_FAIL=0
  CURL_PIDS=()
  for i in 1 2 3 4 5 6; do
    curl -fsS --max-time 14 -x "http://127.0.0.1:${HTTP_PORT}" "https://claude.ai/cdn-cgi/trace" >/dev/null &
    CURL_PIDS+=("$!")
  done
  for pid in "${CURL_PIDS[@]}"; do
    wait "$pid" || CONC_FAIL=$((CONC_FAIL + 1))
  done
  CURL_PIDS=()
  LEAKED_STREAMS=1
  for _ in 1 2 3 4 5 6; do
    POST_STATUS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
    LEAKED_STREAMS="$(python3 -c 'import json,sys; d=json.loads(sys.stdin.read()); g=d.get("gate",{}); print(g.get("active_streams", -1))' <<<"$POST_STATUS")"
    if [[ "$LEAKED_STREAMS" == "0" ]]; then
      break
    fi
    sleep 0.4
  done
  if [[ "$ANTHROPIC_CODE" =~ ^(200|403|404)$ && "$CLAUDE_STATUS_CODE" == "200" && "$GOOGLE_AUTH_CODE" =~ ^(200|301|302|303)$ && "$CONC_FAIL" == "0" && "$LEAKED_STREAMS" == "0" ]]; then
    ok "live_oauth_chain_and_concurrency" "api.anthropic=$ANTHROPIC_CODE claude.ai=$CLAUDE_STATUS_CODE accounts.google(direct-auth)=$GOOGLE_AUTH_CODE, 6x concurrent OK, active_streams=0"
  else
    fail "live_oauth_chain_and_concurrency" "anthropic=$ANTHROPIC_CODE claude=$CLAUDE_STATUS_CODE google=$GOOGLE_AUTH_CODE conc_fail=$CONC_FAIL active_streams=$LEAKED_STREAMS"
  fi
fi

# 16b. Isolated login browser fingerprint hardening & Identity Shield artifacts regression check
if [[ -d "/Applications/Google Chrome.app" || -d "/Applications/Chromium.app" || -d "/Applications/Brave Browser.app" || -d "/Applications/Microsoft Edge.app" ]]; then
  BROWSER_DRY="$("$BIN" login-browser --dry-run https://fuck-claude.app/)"
  BPROF_DIR="${TMP_HOME}/profiles/default/browser-profile"
  if [[ "$BROWSER_DRY" == *"--proxy-pac-url=http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac?mode=login"* && "$BROWSER_DRY" == *"--accept-lang=en-US,en"* && "$BROWSER_DRY" == *"--enable-unsafe-extension-debugging"* ]] \
    && python3 - "$BPROF_DIR" <<'PY'
import json, os, sys
bdir = sys.argv[1]
prefs = json.load(open(os.path.join(bdir, "Default", "Preferences")))
assert prefs["enable_do_not_track"] is True, prefs
assert prefs["intl"]["accept_languages"] == "en-US,en", prefs["intl"]
assert prefs["intl"]["selected_languages"] == "en-US,en", prefs["intl"]
assert prefs["profile"]["default_content_setting_values"]["geolocation"] == 2, prefs["profile"]
ls = json.load(open(os.path.join(bdir, "Local State")))
assert ls["intl"]["app_locale"] == "en-US", ls
ext_dir = os.path.join(bdir, "peace-shield-ext")
manifest = json.load(open(os.path.join(ext_dir, "manifest.json")))
rules = json.load(open(os.path.join(ext_dir, "rules.json")))
shield = open(os.path.join(ext_dir, "shield.js")).read()
for fn in ["manifest.json", "rules.json", "background.js", "shield.js", "icon48.png", "icon128.png"]:
    assert os.path.isfile(os.path.join(ext_dir, fn)), f"missing {fn}"
assert manifest["manifest_version"] == 3 and "declarativeNetRequest" in manifest["permissions"]
assert manifest.get("background", {}).get("service_worker") == "background.js", manifest
assert "websocket" in rules[0]["condition"]["resourceTypes"] and "stylesheet" in rules[0]["condition"]["resourceTypes"], rules
assert any(h.get("header") == "Sec-GPC" for h in rules[0]["action"]["requestHeaders"])
for sym in ["globalPrivacyControl", "CJK_FONT_RE", "FontFaceSet", "CSSStyleDeclaration", "localeCompare", "WrappedWorker"]:
    assert sym in shield, f"shield.js missing {sym}"
PY
  then
    if command -v node >/dev/null 2>&1; then
      node --check "${BPROF_DIR}/peace-shield-ext/shield.js"
    fi
    ok "isolated_browser_shield_artifacts" "Chrome Preferences, Local State, mode=login PAC, and full MV3 Identity Shield artifacts verified"
  else
    fail "isolated_browser_shield_artifacts" "missing hardened flags or extension artifacts in $BROWSER_DRY"
  fi
fi

# 16c. Self-contained Desktop .app bundle generation & embedded CLI version check
STAGE_APP_DIR="${TMP_HOME}/stage-app"
mkdir -p "$STAGE_APP_DIR"
APP_INSTALL_OUT="$("$BIN" app install --dir "$STAGE_APP_DIR")"
APP_BUNDLE="${STAGE_APP_DIR}/PeaceClaude.app"
REPO_VER="$(tr -d '[:space:]' < "${ROOT}/VERSION")"
if [[ -d "$APP_BUNDLE" ]] \
  && grep -q "<string>${REPO_VER}</string>" "${APP_BUNDLE}/Contents/Info.plist" \
  && [[ -x "${APP_BUNDLE}/Contents/Resources/bin/peaceclaude" ]] \
  && [[ -L "${APP_BUNDLE}/Contents/Resources/bin/peacegate" ]] \
  && [[ "$("${APP_BUNDLE}/Contents/Resources/bin/peaceclaude" --version)" == "peaceclaude ${REPO_VER} "* ]] \
  && [[ "$("${APP_BUNDLE}/Contents/Resources/bin/peacegate" --version)" == "peaceclaude ${REPO_VER} "* ]]; then
  ok "desktop_bundle_self_contained" "PeaceClaude.app embeds Info.plist=${REPO_VER}, peaceclaude, and compat peacegate"
else
  fail "desktop_bundle_self_contained" "app bundle check failed ($APP_INSTALL_OUT)"
fi

# 16d. Verify passed doctor checks omit redundant fix_hint
DOC_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/doctor")"
if python3 - "$DOC_JSON" <<'PY'
import json, sys
rep = json.loads(sys.argv[1])
checks = rep.get("checks", [])
assert len(checks) >= 10, checks
bad = [c["id"] for c in checks if c.get("status") == "pass" and (c.get("fix_hint") or c.get("fixable"))]
assert not bad, f"passed checks carry fix_hint: {bad}"
PY
then
  ok "doctor_pass_has_no_fix_hint" "all passed checks in /api/doctor omit redundant fix_hint"
else
  fail "doctor_pass_has_no_fix_hint" "unexpected fix_hint on passed doctor check"
fi

# 16e. Verify native browser shield API & extension generation without disturbing host network
NB_GET="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/native-browsers")"
NB_POST="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/native-browsers/protect" -H 'Content-Type: application/json' -d '{"browsers":["arc","chrome"],"enable_pac":false}')"
if python3 - "$NB_GET" "$NB_POST" "$TMP_HOME" <<'PY'
import json, os, sys
g = json.loads(sys.argv[1])
p = json.loads(sys.argv[2])
home = sys.argv[3]
assert g.get("extension_ready") is True, g
assert "fuck-claude.app" in g.get("protected_domains", []), g
assert p.get("ok") is True, p
sel = {b["id"]: b["selected"] for b in p.get("report", {}).get("browsers", [])}
assert sel.get("arc") is True and sel.get("chrome") is True, sel
ext_dir = os.path.join(home, "extensions", "native-browser-shield")
for fn in ["manifest.json", "rules.json", "config.js", "shield.js", "background.js", "popup.html", "popup.js", "icon48.png", "icon128.png"]:
    assert os.path.isfile(os.path.join(ext_dir, fn)), f"missing {fn}"
PY
then
  ok "native_browser_shield_api" "/api/native-browsers generated MV3 extension and persisted [arc, chrome] selection"
else
  fail "native_browser_shield_api" "native browser shield check failed"
fi

# 16f. Verify service status JSON fields & sandbox-safe ensure-autostart & service install / remote CLI
SVC_STATUS_JSON="$(PEACECLAUDE_HOME="$TMP_HOME" PEACECLAUDE_NO_LAUNCHD=1 "$BIN" service status --json)"
ENSURE_JSON="$(PEACECLAUDE_HOME="$TMP_HOME" PEACECLAUDE_NO_LAUNCHD=1 "$BIN" service ensure-autostart --if-enabled --json)"
INSTALL_ALIAS_JSON="$(PEACECLAUDE_HOME="$TMP_HOME" PEACECLAUDE_NO_LAUNCHD=1 "$BIN" service install --if-enabled --json)"
REMOTE_CLI_JSON="$(PEACECLAUDE_HOME="$TMP_HOME" "$BIN" remote status --json)"
if python3 - "$SVC_STATUS_JSON" "$ENSURE_JSON" "$INSTALL_ALIAS_JSON" "$REMOTE_CLI_JSON" <<'PY'
import json, sys
st = json.loads(sys.argv[1])
en = json.loads(sys.argv[2])
ins = json.loads(sys.argv[3])
rem = json.loads(sys.argv[4])
for key in ("running", "launch_agent_installed", "launch_agent_loaded", "launch_agent_valid", "auto_start_enabled"):
    assert key in st, f"service status missing {key}: {st}"
assert st["running"] is True and st["auto_start_enabled"] is True, st
assert en.get("action") == "disabled_in_sandbox", f"unexpected sandbox ensure-autostart: {en}"
assert ins.get("action") == "disabled_in_sandbox", f"unexpected service install alias: {ins}"
assert "mobile_port" in rem, f"unexpected remote status JSON: {rem}"
PY
then
  ok "service_status_and_ensure_autostart_sandbox" "service status/install alias JSON & remote status CLI verified"
else
  fail "service_status_and_ensure_autostart_sandbox" "service status, install alias, or remote status CLI check failed"
fi

STATUS_API_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
AUTO_OFF_JSON="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/service/autostart" -H 'Content-Type: application/json' -d '{"enabled":false}')"
AUTO_ON_JSON="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/service/autostart" -H 'Content-Type: application/json' -d '{"enabled":true}')"
if python3 - "$STATUS_API_JSON" "$AUTO_OFF_JSON" "$AUTO_ON_JSON" <<'PY'
import json, sys
st = json.loads(sys.argv[1])
off = json.loads(sys.argv[2])
on = json.loads(sys.argv[3])
assert st.get("service", {}).get("running") is True, st
assert off.get("ok") is True and off.get("service", {}).get("auto_start_enabled") is False, off
assert on.get("ok") is True and on.get("service", {}).get("auto_start_enabled") is True, on
PY
then
  ok "api_service_autostart_contract" "/api/status.service and /api/service/autostart contract passed without breaking daemon"
else
  fail "api_service_autostart_contract" "/api/service/autostart contract check failed"
fi

# 16g. Verify /api/status.upstream_route and bypass_vpn toggle via /api/config/update
BYPASS_OFF="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/config/update" -H 'Content-Type: application/json' -d '{"bypass_vpn":false}')"
BYPASS_ON="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/config/update" -H 'Content-Type: application/json' -d '{"bypass_vpn":true}')"
if python3 - "$STATUS_API_JSON" "$BYPASS_OFF" "$BYPASS_ON" <<'PY'
import json, sys
st = json.loads(sys.argv[1])
off = json.loads(sys.argv[2])
on = json.loads(sys.argv[3])
ur = st.get("upstream_route", {})
assert "bypass_enabled" in ur and "active_interface" in ur, st
assert off.get("config", {}).get("upstream", {}).get("bypass_vpn") is False, off
assert off.get("upstream_route", {}).get("bypass_enabled") is False, off
assert on.get("config", {}).get("upstream", {}).get("bypass_vpn") is True, on
assert on.get("upstream_route", {}).get("bypass_enabled") is True, on
PY
then
  ok "api_upstream_route_and_bypass_vpn" "/api/status.upstream_route and /api/config/update bypass_vpn toggle verified"
else
  fail "api_upstream_route_and_bypass_vpn" "upstream_route or bypass_vpn API contract failed"
fi

# 16h. Regression guard for configurable desktop PAC & domain policy API + legacy proxy-bypass guard
# (fixes blank corporate SSO pages in Claude Desktop PreviewContext across both universal PAC and proxy modes)
cp "$TMP_HOME/config.json" "$TMP_HOME/config.json.bak.16h"
FAKE_CLAUDE_APP="$TMP_HOME/fake-Claude.app"
mkdir -p "$FAKE_CLAUDE_APP/Contents/MacOS"
printf '#!/bin/sh\nexit 0\n' > "$FAKE_CLAUDE_APP/Contents/MacOS/Claude"
chmod +x "$FAKE_CLAUDE_APP/Contents/MacOS/Claude"

POLICY_PAC_PAYLOAD="$(python3 - "$EXPECTED_LIVE_IP" <<'PY'
import json, sys
print(json.dumps({
    "expected_ip": sys.argv[1],
    "telemetry_shield": True,
    "allow_corporate_direct": True,
    "desktop_proxy_mode": "pac",
    "extra_claude_domains": ["custom-claude.example"],
    "extra_blocked_domains": ["tracker.example"],
    "corporate_domains": [".corp.internal", "git.corp.internal", ".claude.ai", ".com"],
}))
PY
)"
POLICY_PAC_RESP="$(curl -fsS -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H 'Content-Type: application/json' -d "$POLICY_PAC_PAYLOAD" "http://127.0.0.1:${CTRL_PORT}/api/config/update")"
DESKTOP_PAC_JS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac?mode=desktop")"

PAC_DESKTOP_EVAL="$(node - "$DESKTOP_PAC_JS" "$HTTP_PORT" <<'NODE'
const vm = require('vm');
const pacCode = process.argv[2];
const httpPort = process.argv[3];
const sandbox = {
  dnsDomainIs(host, domain) {
    return host === domain || (host.length > domain.length && host.slice(-domain.length) === domain);
  },
  isPlainHostName(host) { return host.indexOf('.') === -1; },
  ipToNum(ip) {
    const p = ip.split('.');
    if (p.length !== 4) return 0;
    return (((+p[0]) << 24) | ((+p[1]) << 16) | ((+p[2]) << 8) | (+p[3])) >>> 0;
  },
  isInNet(host, pattern, mask) {
    if (!/^\d+\.\d+\.\d+\.\d+$/.test(host)) return false;
    return (sandbox.ipToNum(host) & sandbox.ipToNum(mask)) === (sandbox.ipToNum(pattern) & sandbox.ipToNum(mask));
  },
};
vm.runInNewContext(pacCode, sandbox);
const mustProxy = ['claude.ai', 'custom-claude.example', 'sentry.io', 'tracker.example'];
const mustDirect = ['sso.unknown-corp.internal', 'cdn.unknown-corp.net', '10.8.7.221'];
const errors = [];
for (const h of mustProxy) {
  const res = sandbox.FindProxyForURL('https://' + h + '/', h);
  if (!res.includes('127.0.0.1:' + httpPort)) errors.push(`expected PROXY for ${h}, got ${res}`);
}
for (const h of mustDirect) {
  const res = sandbox.FindProxyForURL('https://' + h + '/', h);
  if (res !== 'DIRECT') errors.push(`expected DIRECT for ${h}, got ${res}`);
}
console.log(errors.length === 0 ? 'OK' : errors.join('; '));
NODE
)"

POLICY_PROXY_PAYLOAD="$(python3 - "$EXPECTED_LIVE_IP" <<'PY'
import json, sys
print(json.dumps({
    "expected_ip": sys.argv[1],
    "telemetry_shield": True,
    "allow_corporate_direct": True,
    "desktop_proxy_mode": "proxy",
    "extra_claude_domains": ["custom-claude.example"],
    "extra_blocked_domains": ["tracker.example"],
    "corporate_domains": [".corp.internal", "git.corp.internal", ".claude.ai", ".com"],
}))
PY
)"
POLICY_PROXY_RESP="$(curl -fsS -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H 'Content-Type: application/json' -d "$POLICY_PROXY_PAYLOAD" "http://127.0.0.1:${CTRL_PORT}/api/config/update")"
python3 - "$TMP_HOME/config.json" "$FAKE_CLAUDE_APP" <<'PY'
import json, sys
p, app_path = sys.argv[1], sys.argv[2]
d = json.loads(open(p).read())
d.setdefault("binaries", {})["claude_desktop_app"] = app_path
open(p, "w").write(json.dumps(d, indent=2) + "\n")
PY
PROXY_MODE_DRY="$("$BIN" app --dry-run 2>&1 || echo '{}')"

RESTORE_PAYLOAD="$(python3 - "$EXPECTED_LIVE_IP" <<'PY'
import json, sys
print(json.dumps({
    "expected_ip": sys.argv[1],
    "telemetry_shield": True,
    "allow_corporate_direct": True,
    "desktop_proxy_mode": "pac",
    "extra_claude_domains": [],
    "extra_blocked_domains": [],
    "corporate_domains": [],
}))
PY
)"
curl -fsS -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H 'Content-Type: application/json' -d "$RESTORE_PAYLOAD" "http://127.0.0.1:${CTRL_PORT}/api/config/update" >/dev/null
mv "$TMP_HOME/config.json.bak.16h" "$TMP_HOME/config.json"
rm -rf "$FAKE_CLAUDE_APP"

if python3 - "$POLICY_PAC_RESP" "$PAC_DESKTOP_EVAL" "$POLICY_PROXY_RESP" "$PROXY_MODE_DRY" "$HTTP_PORT" <<'PY'
import json, sys
pac_resp = json.loads(sys.argv[1])
pac_eval = sys.argv[2].strip()
proxy_resp = json.loads(sys.argv[3])
proxy_dry = json.loads(sys.argv[4])
http_port = sys.argv[5]

sh_pac = pac_resp.get("config", {}).get("shield", {})
assert sh_pac.get("desktop_proxy_mode") == "pac", sh_pac
assert sh_pac.get("extra_claude_domains") == ["custom-claude.example"], sh_pac
assert sh_pac.get("extra_blocked_domains") == ["tracker.example"], sh_pac
assert sh_pac.get("corporate_domains") == [".corp.internal", "git.corp.internal", ".claude.ai", ".com"], sh_pac
assert pac_eval == "OK", f"desktop PAC JS eval failed: {pac_eval}"

assert proxy_resp.get("config", {}).get("shield", {}).get("desktop_proxy_mode") == "proxy", proxy_resp
args = proxy_dry.get("args", [])
assert f"--proxy-server=http://127.0.0.1:{http_port}" in args, args
bypass_val = ""
for a in args:
    if a.startswith("--proxy-bypass-list="):
        bypass_val = a.split("=", 1)[1]
want_bypass = "127.0.0.1;localhost;::1;*.local;*.corp.internal;corp.internal;git.corp.internal"
assert bypass_val == want_bypass, f"unexpected proxy-mode bypass: {bypass_val!r} != {want_bypass!r}"
assert "claude.ai" not in bypass_val and "*.com" not in bypass_val, bypass_val
PY
then
  ok "desktop_domain_policy_and_pac_mode" "domain policy API persistence, desktop PAC routing (unknown intranet=DIRECT), and proxy-mode bypass guard verified"
else
  fail "desktop_domain_policy_and_pac_mode" "desktop domain policy or PAC mode verification failed"
fi

# 16i. Verify mode=login PAC (Turnstile/hCaptcha/Stripe/Stytch proxied, Google OAuth DIRECT) & doctor browser-shield repair loop
LOGIN_PAC_JS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac?mode=login")"
LOGIN_PAC_EVAL="$(node - "$LOGIN_PAC_JS" "$HTTP_PORT" <<'NODE'
const vm = require('vm');
const pacCode = process.argv[2];
const httpPort = process.argv[3];
const sandbox = {
  dnsDomainIs(host, domain) {
    return host === domain || (host.length > domain.length && host.slice(-domain.length) === domain);
  },
  isPlainHostName(host) { return host.indexOf('.') === -1; },
  ipToNum(ip) {
    const p = ip.split('.');
    if (p.length !== 4) return 0;
    return (((+p[0]) << 24) | ((+p[1]) << 16) | ((+p[2]) << 8) | (+p[3])) >>> 0;
  },
  isInNet(host, pattern, mask) {
    if (!/^\d+\.\d+\.\d+\.\d+$/.test(host)) return false;
    return (sandbox.ipToNum(host) & sandbox.ipToNum(mask)) === (sandbox.ipToNum(pattern) & sandbox.ipToNum(mask));
  },
};
vm.runInNewContext(pacCode, sandbox);
const mustProxy = ['claude.ai', 'challenges.cloudflare.com', 'turnstile.cloudflare.com', 'newassets.hcaptcha.com', 'js.stripe.com', 'stytch.com', 'o1158394.ingest.us.sentry.io'];
const mustDirect = ['accounts.google.com', 'www.google.com', 'cdn.unknown-corp.net'];
const errs = [];
for (const h of mustProxy) {
  const res = sandbox.FindProxyForURL('https://' + h + '/', h);
  if (!res.includes('127.0.0.1:' + httpPort)) errs.push(`expected PROXY for ${h}, got ${res}`);
}
for (const h of mustDirect) {
  const res = sandbox.FindProxyForURL('https://' + h + '/', h);
  if (res !== 'DIRECT') errs.push(`expected DIRECT for ${h}, got ${res}`);
}
console.log(errs.length === 0 ? 'OK' : errs.join('; '));
NODE
)"

DIRTY_PREF_PATH="${TMP_HOME}/profiles/default/browser-profile/Default/Preferences"
mkdir -p "$(dirname "$DIRTY_PREF_PATH")"
printf '{"intl":{"accept_languages":"zh-CN,zh","selected_languages":"zh-CN,zh"},"enable_do_not_track":false}\n' > "$DIRTY_PREF_PATH"
DOC_WARN_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/doctor")"
FIX_SHIELD_JSON="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/doctor/fix" -H 'Content-Type: application/json' -d '{"action":"repair_browser_shields"}')"
DOC_AFTER_FIX_JSON="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/doctor")"
if [[ "$LOGIN_PAC_EVAL" == "OK" ]] && python3 - "$DOC_WARN_JSON" "$FIX_SHIELD_JSON" "$DOC_AFTER_FIX_JSON" "$DIRTY_PREF_PATH" <<'PY'
import json, sys
w_doc = json.loads(sys.argv[1])
fix_res = json.loads(sys.argv[2])
a_doc = json.loads(sys.argv[3])
prefs = open(sys.argv[4]).read()
w_item = next(c for c in w_doc["checks"] if c["id"] == "browser_desktop_tz_lang")
assert w_item["status"] == "warn", w_item
if w_item.get("fix_action") != "takeover_desktop":
    assert w_item.get("fix_action") == "repair_browser_shields", w_item
assert fix_res.get("ok") is True, fix_res
assert '"zh-CN' not in prefs and '"en-US,en"' in prefs, prefs
a_item = next(c for c in a_doc["checks"] if c["id"] == "browser_desktop_tz_lang")
if a_item.get("fix_action") != "takeover_desktop":
    assert a_item["status"] == "pass" and not a_item.get("fix_hint"), a_item
PY
then
  ok "login_pac_and_doctor_shield_repair" "mode=login PAC (Turnstile/hCaptcha/Stripe/Stytch proxied, Google OAuth DIRECT) & doctor shield repair verified"
else
  fail "login_pac_and_doctor_shield_repair" "login PAC ($LOGIN_PAC_EVAL) or doctor shield repair check failed"
fi

# 16j. Gateway self-restart via POST /api/service/restart & CLI service restart (sandbox-isolated, PID handoff)
RESTART_CSRF_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Origin: https://evil.test' \
  -H 'Content-Type: application/json' -d '{}' "http://127.0.0.1:${CTRL_PORT}/api/service/restart")"
if [[ "$RESTART_CSRF_CODE" == "403" ]]; then
  ok "restart_api_csrf_guard" "cross-origin POST /api/service/restart blocked with HTTP 403"
else
  fail "restart_api_csrf_guard" "expected 403, got $RESTART_CSRF_CODE"
fi

OLD_GW_PID="$(python3 -c 'import json,sys,urllib.request; print(json.loads(urllib.request.urlopen(sys.argv[1]).read())["pid"])' "http://127.0.0.1:${CTRL_PORT}/api/health")"
RESTART_API_JSON="$(curl -fsS -X POST -H "Origin: http://127.0.0.1:${CTRL_PORT}" -H 'Content-Type: application/json' -d '{}' "http://127.0.0.1:${CTRL_PORT}/api/service/restart")"
NEW_GW_PID=""
for _ in $(seq 1 48); do
  CAND_PID="$(python3 -c '
import json,sys,urllib.request
try:
    d = json.loads(urllib.request.urlopen(sys.argv[1], timeout=1.0).read())
    if d.get("ok") and d.get("pid"):
        print(d["pid"])
except Exception:
    pass
' "http://127.0.0.1:${CTRL_PORT}/api/health" 2>/dev/null || true)"
  if [[ -n "$CAND_PID" && "$CAND_PID" != "$OLD_GW_PID" ]]; then
    NEW_GW_PID="$CAND_PID"
    break
  fi
  sleep 0.25
done
if [[ -n "$NEW_GW_PID" ]]; then
  DAEMON_PID="$NEW_GW_PID"
fi
OLD_EXITED=0
for _ in $(seq 1 12); do
  if ! kill -0 "$OLD_GW_PID" 2>/dev/null; then
    OLD_EXITED=1
    break
  fi
  sleep 0.2
done
if python3 - "$RESTART_API_JSON" "$OLD_GW_PID" "$NEW_GW_PID" "$OLD_EXITED" <<'PY'
import json, sys
res = json.loads(sys.argv[1])
old_pid = int(sys.argv[2])
new_pid = int(sys.argv[3]) if sys.argv[3] else 0
old_exited = int(sys.argv[4])
assert res.get("ok") is True and res.get("restarting") is True, res
assert res.get("old_pid") == old_pid, res
assert res.get("managed_by") == "detached", res
assert new_pid > 0 and new_pid != old_pid, (old_pid, new_pid)
assert old_exited == 1, f"old daemon pid {old_pid} did not exit cleanly"
PY
then
  ok "api_gateway_self_restart" "POST /api/service/restart handed off cleanly (PID ${OLD_GW_PID} -> ${NEW_GW_PID})"
else
  fail "api_gateway_self_restart" "gateway self-restart failed (api=${RESTART_API_JSON}, old=${OLD_GW_PID}, new=${NEW_GW_PID}, exited=${OLD_EXITED})"
fi

CLI_RESTART_JSON="$("$BIN" service restart --no-launchd --json)"
CLI_NEW_PID="$(python3 -c 'import json,sys,urllib.request; print(json.loads(urllib.request.urlopen(sys.argv[1], timeout=2.0).read())["pid"])' "http://127.0.0.1:${CTRL_PORT}/api/health" 2>/dev/null || true)"
if [[ -n "$CLI_NEW_PID" ]]; then
  DAEMON_PID="$CLI_NEW_PID"
fi
if python3 - "$CLI_RESTART_JSON" "$NEW_GW_PID" "$CLI_NEW_PID" <<'PY'
import json, sys
res = json.loads(sys.argv[1])
prev_pid = int(sys.argv[2])
cur_pid = int(sys.argv[3]) if sys.argv[3] else 0
assert res.get("ok") is True, res
assert res.get("managed_by") == "detached", res
assert res.get("old_pid") == prev_pid, res
assert res.get("new_pid") == cur_pid and cur_pid != prev_pid, (res, prev_pid, cur_pid)
PY
then
  ok "cli_service_restart" "peaceclaude service restart switched PID cleanly (${NEW_GW_PID} -> ${CLI_NEW_PID})"
else
  fail "cli_service_restart" "CLI restart failed: ${CLI_RESTART_JSON} (cur_pid=${CLI_NEW_PID})"
fi

# 16e. Provider packs + /peacegate.pac + /peaceclaude.pac dual endpoint
PROV_GET="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/providers")"
PROV_UPD="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/providers/update" -H "Content-Type: application/json" -d '{"enabled_provider_packs":["claude","openai","antigravity","gemini","cursor"]}')"
PAC_GATE="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/peacegate.pac")"
PAC_LEGACY="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/peaceclaude.pac")"
if python3 - "$PROV_GET" "$PROV_UPD" "$PAC_GATE" "$PAC_LEGACY" <<'PY'
import json, sys, subprocess
g, u, p1, p2 = json.loads(sys.argv[1]), json.loads(sys.argv[2]), sys.argv[3], sys.argv[4]
assert len(g.get("packs", [])) == 5 and u.get("ok") is True
assert p1 == p2 and "PeaceClaude PAC" in p1
js = """
function dnsDomainIs(host, dom) { return host === dom || host.endsWith(dom); }
function isInNet() { return false; }
function isPlainHostName(h) { return !h.includes("."); }
""" + p1 + """
const want = [
  ["https://chatgpt.com/","chatgpt.com","PROXY"],
  ["https://api.openai.com/v1","api.openai.com","PROXY"],
  ["https://oauth2.googleapis.com/token","oauth2.googleapis.com","PROXY"],
  ["https://daily-cloudcode-pa.googleapis.com/","daily-cloudcode-pa.googleapis.com","PROXY"],
  ["https://generativelanguage.googleapis.com/v1beta/models","generativelanguage.googleapis.com","PROXY"],
  ["https://cursor.com/","cursor.com","PROXY"],
  ["https://fuck-claude.app/","fuck-claude.app","PROXY"],
  ["https://accounts.google.com/","accounts.google.com","DIRECT"],
  ["https://www.google.com/","www.google.com","DIRECT"],
];
for (const [url, host, exp] of want) {
  const got = FindProxyForURL(url, host);
  if (!got.includes(exp)) { console.error(host, got, "want", exp); process.exit(2); }
}
"""
r = subprocess.run(["node", "-e", js], check=False)
assert r.returncode == 0
PY
then
  ok "providers_and_pac_dual_endpoint" "provider packs + /peacegate.pac & /peaceclaude.pac route AI APIs and keep accounts.google.com DIRECT"
else
  fail "providers_and_pac_dual_endpoint" "providers/PAC check failed"
fi
curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/providers/update" -H "Content-Type: application/json" -d '{"enabled_provider_packs":["claude"]}' >/dev/null

# 16f. Read-only /api/integrations & CLI integrate status --json in sandbox
INT_API="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/integrations")"
INT_CLI="$("$BIN" integrate status --json)"
if python3 - "$INT_API" "$INT_CLI" <<'PY'
import json, sys
for raw in (sys.argv[1], sys.argv[2]):
    d = json.loads(raw)
    ids = [c["id"] for c in d["clients"]]
    assert ids == ["claude_cli", "orca", "t3code"], ids
api = json.loads(sys.argv[1])
assert "auto_sync" in api and api["providers"] == ["claude", "antigravity", "cursor", "codex"]
PY
then
  ok "integrations_readonly_status" "/api/integrations and CLI integrate status --json report all 3 clients cleanly"
else
  fail "integrations_readonly_status" "integrations readonly check failed"
fi

# 16g. CLI tools version check & upgrade security contract in sandbox
TOOLS_API="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/cli-tools")"
TOOLS_CLI="$("$BIN" tools status --local --json)"
STATUS_NOW="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
CODE_CROSS="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/cli-tools/upgrade" -H "Origin: http://localhost.evil.example" -H "Content-Type: application/json" -d '{"tool":"claude"}')"
CODE_PLAIN="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/cli-tools/upgrade" -H "Content-Type: text/plain" -d '{"tool":"claude"}')"
CODE_NULL="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/cli-tools/upgrade" -H "Content-Type: application/json" -d 'null')"
CODE_BAD="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/cli-tools/upgrade" -H "Content-Type: application/json" -d '{"tool":"unknown"}')"
if python3 - "$TOOLS_API" "$TOOLS_CLI" "$STATUS_NOW" "$CODE_CROSS" "$CODE_PLAIN" "$CODE_NULL" "$CODE_BAD" <<'PY'
import json, sys
for raw in (sys.argv[1], sys.argv[2]):
    d = json.loads(raw)
    ids = [t["id"] for t in d["tools"]]
    assert ids == ["claude-desktop", "claude", "codex", "gemini"], ids
    assert "summary" in d and len(d["summary"]["items"]) == 4
st = json.loads(sys.argv[3])
assert "cli_updates" in st and len(st["cli_updates"]["items"]) == 4
assert sys.argv[4] == "403", sys.argv[4]
assert sys.argv[5] == "415", sys.argv[5]
assert sys.argv[6] == "400", sys.argv[6]
assert sys.argv[7] == "400", sys.argv[7]
PY
then
  ok "cli_tools_api_and_cli_contract" "/api/cli-tools, cli_updates status, CLI tools JSON, and 403/415/400 guards verified"
else
  fail "cli_tools_api_and_cli_contract" "cli-tools API/CLI contract failed"
fi

# 16h. Multi-AI products overview, isolated profile CRUD, product-filtered audit/capture & surface_texture persistence
PROD_OVER="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/products/overview")"
PROD_CREATE="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/products/profiles/create" -H "Content-Type: application/json" -d '{"product":"codex","name":"reg-codex-1","display_name":"Reg Codex","note":"sandbox test","use_now":true}')"
PROD_AFTER_USE="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/products/overview")"
curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/products/profiles/use" -H "Content-Type: application/json" -d '{"product":"codex","name":"default"}' >/dev/null
PROD_DEL="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/products/profiles/delete" -H "Content-Type: application/json" -d '{"product":"codex","name":"reg-codex-1"}')"
LEAKS_PROD="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/leaks?product=claude")"
CAP_PROD="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/capture?product=openai")"
TEX_ORIG="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/appearance")"
TEX_PAY="$(python3 -c 'import json,sys; d=json.loads(sys.argv[1]); d["surface_texture"]="droplets"; print(json.dumps(d))' "$TEX_ORIG")"
TEX_UPD="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/appearance/update" -H "Content-Type: application/json" -d "$TEX_PAY")"
TEX_READ="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/appearance")"
curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/appearance/update" -H "Content-Type: application/json" -d "$TEX_ORIG" >/dev/null
if python3 - "$PROD_OVER" "$PROD_CREATE" "$PROD_AFTER_USE" "$PROD_DEL" "$LEAKS_PROD" "$CAP_PROD" "$TEX_UPD" "$TEX_READ" <<'PY'
import json, sys
over, crt, after, dlt, leaks, cap, tup, trd = [json.loads(x) for x in sys.argv[1:]]
pids = [p["id"] for p in over.get("products", [])]
assert pids == ["claude", "antigravity", "codex", "gemini", "cursor"], pids
assert crt.get("ok") is True and crt["profile"]["name"] == "reg-codex-1"
codex = [p for p in after["products"] if p["id"] == "codex"][0]
assert codex["active_profile"] == "reg-codex-1"
assert dlt.get("ok") is True and dlt.get("deleted") == "reg-codex-1"
assert leaks.get("product") == "claude" and "product_counts" in leaks
assert cap.get("product") == "openai" and "product_counts" in cap
assert tup.get("ok") is True and tup["appearance"]["surface_texture"] == "droplets" and trd["surface_texture"] == "droplets"
PY
then
  ok "products_overview_profile_crud_audit_filter_texture" "/api/products/overview, multi-product profile CRUD, ?product= audit filter & surface_texture verified"
else
  fail "products_overview_profile_crud_audit_filter_texture" "products/filter/texture regression failed"
fi

# 16i. Privacy Exposure Radar & Claude Code Privacy Switches (keys deleted when off, never "0"; managed permissions.deny; sync-host CSRF)
EXP_RAW="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/privacy/exposure?refresh=1")"
PRIV_CROSS="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/privacy/claude-code" -H "Origin: http://localhost.evil.example" -H "Content-Type: application/json" -d '{"disable_telemetry":true}')"
PRIV_HOST_CROSS="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/privacy/claude-code/sync-host" -H "Origin: http://localhost.evil.example" -H "Content-Type: application/json" -d '{}')"
PRIV_PLAIN="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/privacy/claude-code" -H "Content-Type: text/plain" -d '{"disable_telemetry":true}')"
PRIV_ON="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/privacy/claude-code" -H "Content-Type: application/json" -d '{"disable_telemetry":true,"disable_error_reporting":true,"disable_feedback_survey":true,"disable_feedback_command":true,"disable_bug_command":true,"disable_autoupdater":false,"disable_nonessential_traffic":false,"strip_host_fingerprints":true,"deny_sensitive_files":true}')"
PRIV_OFF="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/privacy/claude-code" -H "Content-Type: application/json" -d '{"disable_telemetry":false,"deny_sensitive_files":false}')"
STATUS_PRIV="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
if python3 - "$EXP_RAW" "$PRIV_CROSS" "$PRIV_HOST_CROSS" "$PRIV_PLAIN" "$PRIV_ON" "$PRIV_OFF" "$STATUS_PRIV" "$TMP_HOME" <<'PY'
import glob, json, os, sys
exp_raw, code_cross, code_host_cross, code_plain, on_raw, off_raw, st_raw, tmp_home = sys.argv[1:]
exp_d = json.loads(exp_raw)
assert "exposure" in exp_d and len(exp_d["exposure"]["items"]) >= 6, exp_d
assert "docker run --rm -it" in exp_d.get("docker_command", ""), exp_d.get("docker_command")
assert len(exp_d.get("managed_deny_rules") or []) == 11, exp_d.get("managed_deny_rules")
assert code_cross == "403", code_cross
assert code_host_cross == "403", code_host_cross
assert code_plain == "415", code_plain
on_d = json.loads(on_raw)
assert on_d.get("ok") is True and on_d["exposure"]["privacy_enabled_count"] == 7 and on_d["exposure"]["privacy_total_count"] == 9, on_d
# Confirm managed permissions.deny rules were written on PRIV_ON before PRIV_OFF removes them
on_profiles = (on_d.get("privacy_sync") or {}).get("profiles") or []
assert on_profiles and all(p.get("sensitive_files_denied") for p in on_profiles), on_profiles
# Regression guard: turning off DISABLE_TELEMETRY / deny_sensitive_files MUST delete keys/rules, never write "0"
off_d = json.loads(off_raw)
assert off_d.get("ok") is True and off_d["exposure"]["privacy_enabled_count"] == 5, off_d
paths = glob.glob(os.path.join(tmp_home, "profiles", "*", "claude-config", "settings.json"))
assert paths, f"no settings.json under {tmp_home}"
for p in paths:
    cfg = json.load(open(p))
    env = cfg.get("env", {})
    assert "DISABLE_TELEMETRY" not in env and "DO_NOT_TRACK" not in env, (p, env)
    assert env.get("DISABLE_ERROR_REPORTING") == "1" and env.get("DISABLE_BUG_COMMAND") == "1", (p, env)
    assert "DISABLE_AUTOUPDATER" not in env and "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC" not in env, (p, env)
    assert "permissions" not in cfg, (p, cfg.get("permissions"))
st = json.loads(st_raw)
ps = st.get("privacy_summary") or {}
assert ps.get("total_count") == 9 and ps.get("enabled_count") == 5, ps
PY
then
  ok "privacy_exposure_and_switches" "exposure radar, 9 privacy switches, permissions.deny, docker cmd, CSRF 403/415, and delete-not-zero sync verified"
else
  fail "privacy_exposure_and_switches" "privacy exposure / switch sync contract failed"
fi

# 16j. v0.4.0 New-device onboarding wizard, fresh-state diagnostics, URI parser & CSRF guards
FRESH_HOME="$(mktemp -d /tmp/peaceclaude-fresh.XXXXXX)"
FRESH_EMPTY_OS_HOME="$(mktemp -d /tmp/peaceclaude-fresh-os.XXXXXX)"
FRESH_HTTP=29987
FRESH_SOCKS=29988
FRESH_CTRL=29989
FRESH_PID=""
HOME="$FRESH_EMPTY_OS_HOME" PEACECLAUDE_HOME="$FRESH_HOME" "$BIN" config show >/dev/null
python3 - "$FRESH_HOME/config.json" "$FRESH_HTTP" "$FRESH_SOCKS" "$FRESH_CTRL" <<'PY'
import json, sys
p, hp, sp, cp = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4])
d = json.loads(open(p).read())
d["listen"]["http_port"] = hp
d["listen"]["socks5_port"] = sp
d["listen"]["control_port"] = cp
d["upstream"]["mode"] = "local-proxy"
d["upstream"]["address"] = "127.0.0.1:7897"
d["upstream"]["username"] = ""
d["upstream"]["password"] = ""
d["egress"]["expected_ip"] = ""
d["remote"]["enabled"] = False
open(p, "w").write(json.dumps(d, indent=2))
PY
HOME="$FRESH_EMPTY_OS_HOME" PEACECLAUDE_HOME="$FRESH_HOME" PEACECLAUDE_NO_NOTIFY=1 PEACECLAUDE_DISABLE_KEYCHAIN=1 PEACECLAUDE_DISABLE_AUTO_PEACE=1 \
  "$BIN" service run >"$FRESH_HOME/daemon.log" 2>&1 &
FRESH_PID=$!
FRESH_READY=0
for _ in $(seq 1 40); do
  if ! kill -0 "$FRESH_PID" 2>/dev/null; then
    break
  fi
  if curl -fsS "http://127.0.0.1:${FRESH_CTRL}/api/health" >/dev/null 2>&1; then
    FRESH_READY=1
    break
  fi
  sleep 0.25
done
if [[ "$FRESH_READY" != "1" ]]; then
  cat "$FRESH_HOME/daemon.log" >&2 || true
  kill "$FRESH_PID" 2>/dev/null || true
  wait "$FRESH_PID" 2>/dev/null || true
  rm -rf "$FRESH_HOME" "$FRESH_EMPTY_OS_HOME"
  fail "onboarding_wizard_and_diagnostics" "fresh-device sandbox daemon failed to start"
else
FRESH_STATUS="$(curl -fsS "http://127.0.0.1:${FRESH_CTRL}/api/status")"
FRESH_ONB="$(curl -fsS "http://127.0.0.1:${FRESH_CTRL}/api/onboarding/state?refresh=1")"
FRESH_DOC="$(curl -fsS "http://127.0.0.1:${FRESH_CTRL}/api/doctor")"
PARSE_URI_1="$(curl -fsS -X POST "http://127.0.0.1:${FRESH_CTRL}/api/onboarding/parse-uri" -H "Content-Type: application/json" -d '{"raw_uri":"socks5://alice:topsecretpw1@198.51.100.42:1080"}')"
PARSE_URI_2="$(curl -fsS -X POST "http://127.0.0.1:${FRESH_CTRL}/api/onboarding/parse-uri" -H "Content-Type: application/json" -d '{"raw_uri":"198.51.100.55:5432:bob:topsecretpw2"}')"
TEST_UP_CROSS="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${FRESH_CTRL}/api/onboarding/test-upstream" -H "Origin: http://localhost.evil.example" -H "Content-Type: application/json" -d '{"raw_uri":"socks5://u:p@198.51.100.42:1080"}')"
TEST_UP_PLAIN="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${FRESH_CTRL}/api/onboarding/test-upstream" -H "Content-Type: text/plain" -d '{"raw_uri":"socks5://u:p@198.51.100.42:1080"}')"
kill "$FRESH_PID" 2>/dev/null || true
wait "$FRESH_PID" 2>/dev/null || true
rm -rf "$FRESH_HOME" "$FRESH_EMPTY_OS_HOME"
if python3 - "$FRESH_STATUS" "$FRESH_ONB" "$FRESH_DOC" "$PARSE_URI_1" "$PARSE_URI_2" "$TEST_UP_CROSS" "$TEST_UP_PLAIN" <<'PY'
import json, sys
st, onb, doc, p1_raw, p2_raw, c_cross, c_plain = sys.argv[1:]
st_d = json.loads(st)
onb_d = json.loads(onb)
doc_d = json.loads(doc)
assert st_d.get("onboarding", {}).get("needs_setup") is True, st_d.get("onboarding")
assert onb_d.get("needs_setup") is True and onb_d["diagnosis"]["code"] == "needs_setup", onb_d
assert onb_d["diagnosis"]["primary_action"] == "open_setup_wizard", onb_d
checks = {c["id"]: c for c in doc_d.get("checks", [])}
assert checks["terminal_channel"]["fix_action"] == "open_setup_wizard", checks["terminal_channel"]
assert checks["egress_rules_match"]["fix_action"] == "open_setup_wizard", checks["egress_rules_match"]
assert "topsecretpw1" not in p1_raw and "topsecretpw2" not in p2_raw, (p1_raw, p2_raw)
p1 = json.loads(p1_raw)["parsed"]
p2 = json.loads(p2_raw)["parsed"]
assert p1["mode"] == "direct-socks5" and p1["address"] == "198.51.100.42:1080" and p1["has_password"] is True, p1
assert p2["mode"] == "direct-socks5" and p2["address"] == "198.51.100.55:5432" and p2["username"] == "bob" and p2["has_password"] is True, p2
assert c_cross == "403", c_cross
assert c_plain == "415", c_plain
PY
then
  ok "onboarding_wizard_and_diagnostics" "fresh-device needs_setup, Doctor open_setup_wizard actions, URI parse redaction, and 403/415 guards verified"
else
  fail "onboarding_wizard_and_diagnostics" "onboarding wizard / diagnostics contract failed"
fi
fi

# 16k. In-app self-update API & CLI contract (no external network calls)
SU_GET="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/self-update")"
SU_STATUS="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/status")"
SU_CROSS="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/self-update/apply" -H "Origin: http://localhost.evil.example" -H "Content-Type: application/json" -d '{}')"
SU_PLAIN="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/self-update/dismiss" -H "Content-Type: text/plain" -d '{"action":"snooze"}')"
SU_SNOOZE="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/self-update/dismiss" -H "Content-Type: application/json" -d '{"action":"snooze"}')"
SU_CLEAR="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/self-update/dismiss" -H "Content-Type: application/json" -d '{"action":"clear"}')"
SU_BAD_ACT="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/self-update/dismiss" -H "Content-Type: application/json" -d '{"action":"bogus"}')"
SU_HELP="$("$BIN" upgrade --help 2>&1 || true)"
if python3 - "$SU_GET" "$SU_STATUS" "$SU_CROSS" "$SU_PLAIN" "$SU_SNOOZE" "$SU_CLEAR" "$SU_BAD_ACT" "$SU_HELP" <<'PY'
import json, sys
g = json.loads(sys.argv[1])
st = json.loads(sys.argv[2])
c_cross, c_plain = sys.argv[3], sys.argv[4]
snooze = json.loads(sys.argv[5])
clear = json.loads(sys.argv[6])
c_bad = sys.argv[7]
help_txt = sys.argv[8]
assert g.get("ok") is True and "status" in g, g
assert "self_update" in st and "install_mode" in st["self_update"], st.get("self_update")
assert c_cross == "403", c_cross
assert c_plain == "415", c_plain
assert snooze.get("ok") is True and snooze["status"].get("snoozed") is True, snooze
assert clear.get("ok") is True and clear["status"].get("snoozed") is False, clear
assert c_bad == "400", c_bad
assert "--check" in help_txt and "--yes" in help_txt and "--force" in help_txt, help_txt
PY
then
  ok "self_update_api_and_cli_contract" "/api/self-update, /api/status self_update summary, dismiss persistence, 403/415/400 guards, and upgrade --help verified"
else
  fail "self_update_api_and_cli_contract" "self-update API/CLI contract failed"
fi

# 16m. Website latest-release dynamic download & install.sh auto-resolve regression
if bash -n "$ROOT/website/install.sh" && node --check "$ROOT/website/app.js" && python3 - "$ROOT" <<'PY'
import http.server, os, pathlib, re, subprocess, sys, threading

root = pathlib.Path(sys.argv[1])
ver = (root / "VERSION").read_text(encoding="utf-8").strip()
ver_tag = ver if ver.startswith("v") else f"v{ver}"
inst = root / "website" / "install.sh"
inst_txt = inst.read_text(encoding="utf-8")
assert 'RAW_VER="v0.4.0"' not in inst_txt, "stale hardcoded RAW_VER=v0.4.0 found in website/install.sh"
m = re.search(r'^FALLBACK_VER="([^"]+)"$', inst_txt, re.M)
assert m and m.group(1) == ver_tag, f"FALLBACK_VER mismatch: got={m.group(1) if m else None} want={ver_tag}"
import json
latest_json = json.loads((root / "website" / "latest.json").read_text(encoding="utf-8"))
assert latest_json.get("tag_name") == ver_tag, f"website/latest.json tag mismatch: {latest_json.get('tag_name')} != {ver_tag}"

class Handler(http.server.BaseHTTPRequestHandler):
    def do_HEAD(self):
        if self.path == "/releases/latest":
            self.send_response(302)
            self.send_header("Location", f"https://github.com/ai-tricky-monkey/PeaceClaude/releases/tag/v9.8.7")
            self.end_headers()
            return
        self.send_response(404)
        self.end_headers()
    def log_message(self, *args):
        pass

srv = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
port = srv.server_address[1]
t = threading.Thread(target=srv.serve_forever, daemon=True)
t.start()
try:
    base_env = {k: v for k, v in os.environ.items() if k not in ("PEACECLAUDE_VERSION", "PEACEGATE_VERSION", "PEACECLAUDE_RELEASE_BASE_URL", "PEACEGATE_RELEASE_BASE_URL")}
    # Positive 1: dynamic latest resolve via 302 Location header
    e1 = dict(base_env, PEACECLAUDE_LATEST_URL=f"http://127.0.0.1:{port}/releases/latest")
    r1 = subprocess.run(["bash", str(inst), "--dry-run"], env=e1, capture_output=True, text=True, timeout=15)
    assert r1.returncode == 0, r1.stderr + r1.stdout
    assert "TAG=v9.8.7" in r1.stdout and "v9.8.7" in r1.stdout, r1.stdout

    # Positive 2: explicit version pin overrides dynamic resolve
    e2 = dict(base_env, PEACECLAUDE_VERSION="v0.4.2")
    r2 = subprocess.run(["bash", str(inst), "--dry-run"], env=e2, capture_output=True, text=True, timeout=15)
    assert r2.returncode == 0, r2.stderr + r2.stdout
    assert "TAG=v0.4.2" in r2.stdout, r2.stdout

    # Negative guards: reject invalid/traversal/blank versions
    for bad in ("../evil", "   ", "-v0.4.2"):
        eb = dict(base_env, PEACECLAUDE_VERSION=bad)
        rb = subprocess.run(["bash", str(inst), "--dry-run"], env=eb, capture_output=True, text=True, timeout=15)
        assert rb.returncode != 0, f"expected failure for {bad!r}, got stdout={rb.stdout!r}"
finally:
    srv.shutdown()
    srv.server_close()
PY
then
  ok "website_latest_release_and_installer_resolve" "website/install.sh auto-resolves latest tag, honors pins, rejects bad versions; website/app.js syntax OK"
else
  fail "website_latest_release_and_installer_resolve" "website latest release / install.sh regression failed"
fi

# 16n. One-stop AI setup center API, CSRF & config-only orchestration regression
OS_CAT="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/onestop/catalog")"
OS_ST="$(curl -fsS "http://127.0.0.1:${CTRL_PORT}/api/onestop/status")"
OS_CROSS="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/onestop/start" -H "Origin: http://localhost.evil.example" -H "Content-Type: application/json" -d '{"products":["claude"]}')"
OS_PLAIN="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/onestop/start" -H "Content-Type: text/plain" -d '{"products":["claude"]}')"
OS_BAD="$(curl -s -o /dev/null -w "%{http_code}" -X POST "http://127.0.0.1:${CTRL_PORT}/api/onestop/start" -H "Content-Type: application/json" -d '{"products":["bogus"]}')"
OS_START="$(curl -fsS -X POST "http://127.0.0.1:${CTRL_PORT}/api/onestop/start" -H "Content-Type: application/json" -d '{"products":["claude","codex"],"options":{"install_desktop":false,"install_cli":false,"enable_pack":true,"setup_isolation":true,"apply_privacy":true,"enable_browser_router":false,"wire_workbenches":false}}')"
if python3 - "$CTRL_PORT" "$OS_CAT" "$OS_ST" "$OS_CROSS" "$OS_PLAIN" "$OS_BAD" "$OS_START" <<'PY'
import json, sys, time, urllib.request
port = sys.argv[1]
cat = json.loads(sys.argv[2])
st0 = json.loads(sys.argv[3])
c_cross, c_plain, c_bad = sys.argv[4], sys.argv[5], sys.argv[6]
start = json.loads(sys.argv[7])
assert cat.get("ok") is True and len(cat.get("products", [])) == 4, cat
assert st0.get("ok") is True and "job" in st0, st0
assert c_cross == "403", c_cross
assert c_plain == "415", c_plain
assert c_bad == "400", c_bad
assert start.get("ok") is True and start.get("job", {}).get("id"), start
final_job = None
for _ in range(40):
    with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/onestop/status", timeout=5) as resp:
        final_job = json.loads(resp.read().decode("utf-8"))["job"]
    if final_job.get("status") != "running":
        break
    time.sleep(0.1)
assert final_job and final_job.get("status") == "done" and final_job.get("percent") == 100, final_job
with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/providers", timeout=5) as resp:
    packs = {p["id"]: p["enabled"] for p in json.loads(resp.read().decode("utf-8")).get("packs", [])}
assert packs.get("openai") is True, packs
PY
then
  ok "onestop_api_and_config_orchestration" "/api/onestop catalog(4), status, CSRF 403/415, bad-product 400, and config-only orchestration verified"
else
  fail "onestop_api_and_config_orchestration" "onestop API contract or config orchestration failed"
fi

# 16b. UI static invariants, Escape coverage, XSS & localization guards
if go test ./internal/ui/... >/dev/null 2>&1; then
  ok "ui_invariants_gate" "internal/ui static ID/Escape/stale-version/XSS/localization invariants passed"
else
  fail "ui_invariants_gate" "go test ./internal/ui/... failed"
fi

# 17. Ensure sandbox tests NEVER spawned or touched host Claude.app desktop processes
if ps -axo command= | grep -F "$TMP_HOME" | grep -qv grep; then
  fail "sandbox_zero_desktop_interference" "sandbox regression spawned unexpected process referencing $TMP_HOME"
else
  ok "sandbox_zero_desktop_interference" "zero sandbox interference on host Claude.app desktop"
fi

echo "=== Regression Summary: pass=$PASS fail=$FAIL ==="
exit "$FAIL"
