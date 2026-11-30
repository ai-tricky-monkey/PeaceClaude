# PeaceClaude × PeaceSwitch iOS P0 + P1 Architecture Plan

## Goal
Upgrade PeaceSwitch from a LAN-only remote control into an irreplaceable mobile static-IP endpoint and out-of-band security hardware key for PeaceClaude:

- **P0 — Mobile Same-Static-IP On-Demand Shield (`PeaceTunnelExtension`)**: Sync the active static IP upstream (`direct-socks5` / `direct-http`) and enabled AI Provider Packs from desktop via FaceID into iOS Keychain, running domain-scoped `NEPacketTunnelProvider` + `NEProxySettings` (`matchDomains` + Fail-Closed PAC / in-extension RFC 1928+1929 CONNECT-to-SOCKS5 bridge) so iPhone Claude/Safari/ChatGPT traffic shares the exact workstation static IP while WeChat/Feishu/Google Sign-In stay `DIRECT`.
- **P1-A — Multi-Machine Account Lease & Anti-Split-IP Fleet Console**: Assign each PeaceClaude host a persistent `host_id`; track normalized `email_hash` and `lease_state` (`active|standby|fenced`); let PeaceSwitch pair multiple workstations, detect cross-host same-account Split-IP conflicts (`FleetConflictDetector`), and run one-tap exclusive handoff (`fence_profile` on conflicting hosts + `set_active` on target).
- **P1-B — Out-of-Band Security Alerts & FaceID Approval Queue**: Emit SSE-pushed `SecurityAlert` events (`egress_drift`, `host_direct_leak`, `quota_high`, `split_ip_fence`, `approval_pending`) and enforce `RequireMobileApproval` gating on sensitive local actions (`unlock_gate`, `disable_pac`) returning HTTP `202 Accepted` until PeaceSwitch approves atomically via `LocalAuthentication` FaceID.

## Hard Security Constraints
1. Upstream credentials live strictly in iOS Keychain (`kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly` + passed to `NEPacketTunnelProvider`), never in `UserDefaults`, logs, or `/api/status` UI summaries.
2. Unpaired daemons never lock out local control (`RequireMobileApproval` enforces only when `HasPairedDevices()` is true).
3. Fail-Closed only: mobile AI domains never include `; DIRECT` fallback.
4. Compatibility: All existing `/mobile/api/state` and `/mobile/api/action` contracts stay additive and backward-compatible.

## Verification Checklist
- [ ] `go test -race ./...` passes across all Go packages (including `internal/remote/guard_test.go` and `internal/daemon/remote_handlers_test.go`).
- [ ] `node --check internal/ui/assets/app.js` passes cleanly.
- [ ] `xcodegen generate` + `xcodebuild -project PeaceSwitch.xcodeproj -scheme PeaceSwitch -sdk iphonesimulator -configuration Debug CODE_SIGNING_ALLOWED=NO build build-for-testing` compiles Main App + `PeaceTunnelExtension` + `PeaceSwitchTests` with 0 errors.
- [ ] Standalone Swift runtime suite validates `PairingQRParser`, `PeaceModels`, `FleetConflictDetector`, `Socks5WireCodec`, and `DemoStateEngine`.
- [ ] `make install` + `peaceclaude service restart` live check + `ego-browser` screenshot inspection on `#remote`.
