import XCTest
@testable import PeaceSwitch

final class PeaceSwitchTests: XCTestCase {
    func testPairingQRParserSupportsLANURLWithFragment() {
        let raw = "http://192.168.1.42:18900/mobile#pair=PEACE-secretToken_123"
        let parsed = PairingQRParser.parse(raw)
        XCTAssertEqual(parsed?.serverURL, "http://192.168.1.42:18900")
        XCTAssertEqual(parsed?.pairCode, "PEACE-secretToken_123")
    }

    func testPairingQRParserSupportsCustomRelayPEACE1JSON() {
        let raw = #"PEACE1:{"r":"https://relay.example.com/","c":"PEACE-xyz999"}"#
        let parsed = PairingQRParser.parse(raw)
        XCTAssertEqual(parsed?.serverURL, "https://relay.example.com")
        XCTAssertEqual(parsed?.pairCode, "PEACE-xyz999")
    }

    func testPairingQRParserSupportsCustomSchemeAndRejectsInvalidInput() {
        let custom = "peaceclaude://pair?server=http%3A%2F%2F100.64.0.5%3A18900&code=PEACE-abc"
        let parsed = PairingQRParser.parse(custom)
        XCTAssertEqual(parsed?.serverURL, "http://100.64.0.5:18900")
        XCTAssertEqual(parsed?.pairCode, "PEACE-abc")

        XCTAssertNil(PairingQRParser.parse("https://example.com/no-pair-code"))
        XCTAssertNil(PairingQRParser.parse("not-a-valid-payload"))
    }

    func testDecodesRealGoBackendMobileStateJSONWithOmitEmptyFields() throws {
        let goJSON = """
        {
          "version": "0.2.0",
          "platform": "darwin",
          "host_name": "macbook.local",
          "active_profile": "pro-work",
          "ui_locked": false,
          "gate": {
            "open": true,
            "manual_lock": false,
            "active_streams": 2,
            "effective_timezone": "America/Denver",
            "effective_language": "en-US",
            "effective_locale": "en_US",
            "last_probe": {
              "checked_at": "2026-11-23T02:00:00Z",
              "ok": true,
              "egress_ip": "198.51.100.42",
              "country": "United States",
              "city": "Cheyenne",
              "asn": 396982,
              "latency_ms": 84
            },
            "last_good": {
              "checked_at": "2026-11-23T02:00:00Z",
              "ok": true,
              "egress_ip": "198.51.100.42",
              "latency_ms": 84
            }
          },
          "stats": {
            "proxied_requests": 120,
            "blocked_failclosed": 1,
            "blocked_telemetry": 5,
            "leak_count": 0
          },
          "upstream_route": {
            "bypass_enabled": true,
            "configured_interface": "en0",
            "active_interface": "en0",
            "bound_physical": true
          },
          "browser_pac": {
            "pac_url": "http://127.0.0.1:18899/peaceclaude.pac",
            "system_pac_enabled": true,
            "matches_peaceclaude": true,
            "note": "ok"
          },
          "doctor_summary": {
            "score": 100,
            "grade": "safe",
            "critical_passed": 11,
            "critical_total": 11
          },
          "accounts": [
            {
              "name": "pro-work",
              "display_name": "Work Pro",
              "active": true,
              "activated": true,
              "running_desktop_pid": "4100",
              "plan_label": "Pro",
              "email": "pro@example.test",
              "account_age_text": "11m",
              "usage": {
                "profile": "pro-work",
                "status": "ok",
                "source": "oauth_api",
                "five_hour": {
                  "key": "five_hour",
                  "label": "5-Hour",
                  "utilization": 42.5,
                  "reset_in_text": "2h 10m"
                },
                "weekly": {
                  "key": "weekly",
                  "label": "Weekly",
                  "utilization": 65.0
                }
              }
            },
            {
              "name": "free-slot",
              "display_name": "Free Slot",
              "active": false,
              "activated": true,
              "running_desktop_pid": "",
              "plan_label": "Free",
              "email": "free@example.test",
              "account_age_text": "",
              "usage": {
                "profile": "free-slot",
                "status": "history",
                "source": "none"
              }
            }
          ]
        }
        """

        let data = try XCTUnwrap(goJSON.data(using: .utf8))
        let state = try JSONDecoder().decode(PeaceState.self, from: data)

        XCTAssertEqual(state.platform, "darwin")
        XCTAssertEqual(state.doctorSummary.score, 100)
        XCTAssertEqual(state.gate.lastProbe?.egressIP, "198.51.100.42")
        XCTAssertEqual(state.accounts.count, 2)
        XCTAssertTrue(state.accounts[0].usage.hasPaidQuota)
        XCTAssertEqual(state.accounts[0].usage.fiveHour?.utilization, 42.5)
        XCTAssertFalse(state.accounts[1].usage.hasPaidQuota)
    }

    func testDemoStateEngineTransitionsGateAccountUIAndPAC() {
        var state = DemoStateEngine.initialState()
        XCTAssertTrue(state.gate.open)
        XCTAssertFalse(state.gate.manualLock)

        state = DemoStateEngine.apply(action: ActionRequest(action: "lock_gate"), to: state)
        XCTAssertFalse(state.gate.open)
        XCTAssertTrue(state.gate.manualLock)

        state = DemoStateEngine.apply(action: ActionRequest(action: "unlock_gate"), to: state)
        XCTAssertTrue(state.gate.open)
        XCTAssertFalse(state.gate.manualLock)

        state = DemoStateEngine.apply(action: ActionRequest(action: "set_active", profile: "beta-research"), to: state)
        XCTAssertEqual(state.activeProfile, "beta-research")
        XCTAssertEqual(state.accounts.first(where: { $0.active })?.name, "beta-research")

        state = DemoStateEngine.apply(action: ActionRequest(action: "lock_ui", locked: true), to: state)
        XCTAssertTrue(state.uiLocked)

        state = DemoStateEngine.apply(action: ActionRequest(action: "toggle_pac", enabled: false), to: state)
        XCTAssertFalse(state.browserPAC.matchesPeaceclaude)
    }

    func testPairingParserRejectsUserinfoSpoofingAndFlagsPublicHTTP() {
        XCTAssertNil(PairingQRParser.parse("http://trusted.local@evil.example:18900/mobile#pair=PEACE-1"))
        XCTAssertNil(PairingQRParser.normalizeBaseURL("http://user:pass@192.168.1.2:18900"))
        XCTAssertNil(PairingQRParser.normalizeBaseURL("http://192.168.1.2:99999"))

        XCTAssertFalse(PairingQRParser.isInsecurePublicHTTP("http://192.168.1.10:18900"))
        XCTAssertFalse(PairingQRParser.isInsecurePublicHTTP("http://100.64.0.9:18900"))
        XCTAssertFalse(PairingQRParser.isInsecurePublicHTTP("http://localhost:18900"))
        XCTAssertFalse(PairingQRParser.isInsecurePublicHTTP("https://relay.example.com"))
        XCTAssertTrue(PairingQRParser.isInsecurePublicHTTP("http://relay.example.com:18900"))
    }

    func testSocks5WireCodecGreetingAuthAndRemoteDNSConnect() throws {
        XCTAssertEqual(Socks5WireCodec.greeting(supportsUserPass: true), Data([0x05, 0x02, 0x00, 0x02]))
        XCTAssertEqual(Socks5WireCodec.greeting(supportsUserPass: false), Data([0x05, 0x01, 0x00]))
        XCTAssertEqual(Socks5WireCodec.parseGreetingReply(Data([0x05, 0x02])), 0x02)

        let auth = try XCTUnwrap(Socks5WireCodec.usernamePasswordAuth(username: "u1", password: "p2"))
        XCTAssertEqual(auth, Data([0x01, 0x02, 0x75, 0x31, 0x02, 0x70, 0x32]))
        XCTAssertEqual(Socks5WireCodec.parseAuthReply(Data([0x01, 0x00])), true)
        XCTAssertEqual(Socks5WireCodec.parseAuthReply(Data([0x01, 0x01])), false)

        let connect = try XCTUnwrap(Socks5WireCodec.connectDomainRequest(host: "api.anthropic.com", port: 443))
        XCTAssertEqual(connect.prefix(5), Data([0x05, 0x01, 0x00, 0x03, 17]))
        XCTAssertEqual(connect.suffix(2), Data([0x01, 0xBB]))

        let repIPv4 = Socks5WireCodec.parseConnectReply(Data([0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0]))
        XCTAssertTrue(repIPv4.complete)
        XCTAssertTrue(repIPv4.succeeded)
        XCTAssertEqual(repIPv4.headerBytes, 10)

        let repDomain = Socks5WireCodec.parseConnectReply(Data([0x05, 0x00, 0x00, 0x03, 0x03, 0x61, 0x2e, 0x63, 0x01, 0xBB]))
        XCTAssertTrue(repDomain.complete)
        XCTAssertEqual(repDomain.headerBytes, 10)

        let reqBytes = Data("CONNECT api.anthropic.com:443 HTTP/1.1\r\nHost: api.anthropic.com:443\r\n\r\nHELLO".utf8)
        let parsed = try XCTUnwrap(Socks5WireCodec.parseHTTPConnectHeader(reqBytes))
        XCTAssertEqual(parsed.host, "api.anthropic.com")
        XCTAssertEqual(parsed.port, 443)
        XCTAssertEqual(String(data: reqBytes.subdata(in: parsed.remainderOffset..<reqBytes.count), encoding: .utf8), "HELLO")
    }

    func testFleetConflictDetectorDetectsSplitIPAndPlansHandoff() throws {
        var hosts = DemoStateEngine.initialWorkstations()
        let snapshots: [FleetHostSnapshot] = hosts.compactMap { ws in
            guard let st = ws.state else { return nil }
            return FleetHostSnapshot(
                sessionID: ws.id,
                hostID: st.hostID,
                hostName: st.hostName,
                egressIP: st.gate.lastProbe?.egressIP ?? "",
                accounts: st.accounts
            )
        }
        let conflicts = FleetConflictDetector.detectConflicts(in: snapshots)
        XCTAssertEqual(conflicts.count, 1)
        XCTAssertEqual(conflicts[0].hosts.count, 2)

        let steps = FleetConflictDetector.planExclusiveHandoff(
            conflict: conflicts[0],
            targetHostID: "host-demo-mini02",
            targetHostName: "build-macmini.local (Demo)"
        )
        XCTAssertEqual(steps.count, 2)
        for step in steps {
            if let idx = hosts.firstIndex(where: { $0.id == step.sessionID }),
               let st = hosts[idx].state {
                hosts[idx].state = DemoStateEngine.apply(action: step.action, to: st)
            }
        }
        let afterSnapshots: [FleetHostSnapshot] = hosts.compactMap { ws in
            guard let st = ws.state else { return nil }
            return FleetHostSnapshot(
                sessionID: ws.id,
                hostID: st.hostID,
                hostName: st.hostName,
                egressIP: st.gate.lastProbe?.egressIP ?? "",
                accounts: st.accounts
            )
        }
        XCTAssertTrue(FleetConflictDetector.detectConflicts(in: afterSnapshots).isEmpty)
        XCTAssertEqual(hosts[0].state?.accounts.first(where: { $0.name == "alpha-studio" })?.leaseState, "fenced")
    }

    func testDecodesExtendedP0P1PeaceStateAndEgressProfileJSON() throws {
        let stateJSON = """
        {
          "version": "0.3.0",
          "host_id": "host-abc123",
          "host_name": "macbook.local",
          "require_mobile_approval": true,
          "mobile_egress_summary": {
            "allow_sync": true,
            "upstream_mode": "direct-socks5",
            "upstream_host": "203.0.113.88",
            "upstream_port": 1080,
            "direct_reachable": true,
            "expected_egress_ip": "198.51.100.42",
            "enabled_provider_packs": ["claude", "openai"],
            "protected_domain_count": 14
          },
          "accounts": [
            {
              "name": "alpha",
              "active": true,
              "email_hash": "0123456789ab",
              "lease_state": "fenced",
              "fenced_reason": "Split-IP lock"
            }
          ],
          "alerts": [
            {
              "id": "alt-1",
              "severity": "critical",
              "category": "egress_drift",
              "title": "Drift",
              "detail": "Blocked",
              "acknowledged": false
            }
          ],
          "pending_approvals": [
            {
              "id": "apr-1",
              "action": "unlock_gate",
              "summary": "Unlock",
              "status": "pending"
            }
          ]
        }
        """
        let st = try JSONDecoder().decode(PeaceState.self, from: XCTUnwrap(stateJSON.data(using: .utf8)))
        XCTAssertEqual(st.hostID, "host-abc123")
        XCTAssertTrue(st.requireMobileApproval)
        XCTAssertEqual(st.mobileEgressSummary?.upstreamPort, 1080)
        XCTAssertEqual(st.accounts[0].leaseState, "fenced")
        XCTAssertEqual(st.alerts.count, 1)
        XCTAssertEqual(st.pendingApprovals[0].action, "unlock_gate")

        let prof = DemoStateEngine.demoEgressProfile(for: DemoStateEngine.initialState())
        let encoded = try JSONEncoder().encode(prof)
        let decoded = try JSONDecoder().decode(MobileEgressProfile.self, from: encoded)
        XCTAssertEqual(decoded.upstream.host, "203.0.113.88")
        XCTAssertTrue(decoded.protectedDomains.contains("api.anthropic.com"))
    }

    func testMarkdownBlockParserHandlesHeadingsTablesCodeQuotesAndLists() {
        let md = """
        # PeaceClaude Report

        > Isolated tunnel status

        | Check | Result |
        | --- | --- |
        | IP | Safe |

        ```swift
        let ok = true
        ```

        - Item A
        - Item B

        1. First
        2. Second

        ---

        ![demo](https://peaceclaude.dev/shot.png)

        Final paragraph.
        """

        let blocks = MarkdownBlockParser.parse(md)
        XCTAssertTrue(blocks.contains(.heading(level: 1, text: "PeaceClaude Report")))
        XCTAssertTrue(blocks.contains(.blockquote("Isolated tunnel status")))
        XCTAssertTrue(blocks.contains(.table(headers: ["Check", "Result"], rows: [["IP", "Safe"]])))
        XCTAssertTrue(blocks.contains(.codeBlock(language: "swift", code: "let ok = true")))
        XCTAssertTrue(blocks.contains(.bulletList(["Item A", "Item B"])))
        XCTAssertTrue(blocks.contains(.orderedList(["First", "Second"])))
        XCTAssertTrue(blocks.contains(.divider))
        XCTAssertTrue(blocks.contains(.inlineImage(alt: "demo", url: "https://peaceclaude.dev/shot.png")))
        XCTAssertTrue(blocks.contains(.paragraph("Final paragraph.")))
    }

    func testChatModelsDecodeGoBackendPayloadAndPermissions() throws {
        let optsJSON = """
        {
          "ok": true,
          "active_profile": "atlas-studio",
          "claude_cli_ready": true,
          "gate_open": true,
          "default_cwd": "/Users/dev/.peaceclaude/mobile-chat",
          "workspaces": [
            { "path": "/Users/dev/repo", "name": "repo", "session_count": 3, "is_default": false }
          ],
          "models": [
            { "id": "opus", "label": "Claude Opus", "desc": "Max depth" }
          ],
          "efforts": [
            { "id": "xhigh", "label": "xHigh" }
          ],
          "permission_modes": [
            { "id": "bypassPermissions", "label": "Bypass", "desc": "Skip prompts", "dangerous": true }
          ]
        }
        """
        let opts = try JSONDecoder().decode(ChatOptionsResponse.self, from: XCTUnwrap(optsJSON.data(using: .utf8)))
        XCTAssertEqual(opts.activeProfile, "atlas-studio")
        XCTAssertTrue(opts.claudeCLIReady)
        XCTAssertEqual(opts.workspaces.first?.sessionCount, 3)
        XCTAssertTrue(ChatPermissionMode.bypassPermissions.isDangerous)
        XCTAssertFalse(ChatPermissionMode.plan.isDangerous)
        XCTAssertEqual(ChatEffortLevel.allCases.count, 5)

        let detailJSON = """
        {
          "ok": true,
          "profile": "atlas-studio",
          "detail": {
            "summary": {
              "id": "11111111-2222-3333-4444-555555555555",
              "title": "Architecture check",
              "preview": "All clean",
              "cwd": "/Users/dev/repo",
              "project_name": "repo",
              "message_count": 2,
              "updated_at": "2026-11-29T10:00:00Z",
              "created_at": "2026-11-29T09:50:00Z",
              "running": false,
              "profile": "atlas-studio"
            },
            "messages": [
              {
                "id": "m1",
                "role": "assistant",
                "blocks": [
                  { "type": "thinking", "thinking": "Inspecting graph" },
                  { "type": "text", "text": "Looks clean." }
                ],
                "attachments": [
                  { "kind": "image", "title": "shot.png", "local_path": "/Users/dev/repo/shot.png", "mime_type": "image/png" }
                ]
              }
            ]
          }
        }
        """
        let det = try JSONDecoder().decode(ChatSessionDetailResponse.self, from: XCTUnwrap(detailJSON.data(using: .utf8)))
        XCTAssertEqual(det.detail.summary.projectName, "repo")
        XCTAssertEqual(det.detail.messages.first?.blocks.count, 2)
        XCTAssertEqual(det.detail.messages.first?.attachments?.first?.mimeType, "image/png")
    }

    func testDemoStateEngineStreamsMarkdownAndAttachments() async throws {
        var sawTypes: Set<String> = []
        var collectedText = ""
        let stream = DemoStateEngine.demoStreamReply(
            sessionID: nil,
            cwd: "/Users/studio/.peaceclaude/mobile-chat",
            prompt: "Run status audit",
            model: "opus",
            effort: "high",
            permissionMode: "plan"
        )
        for try await ev in stream {
            sawTypes.insert(ev.event)
            if ev.event == "text_delta", let delta = ev.delta {
                collectedText += delta
            }
        }
        XCTAssertTrue(sawTypes.contains("run_started"))
        XCTAssertTrue(sawTypes.contains("thinking_delta"))
        XCTAssertTrue(sawTypes.contains("tool_start"))
        XCTAssertTrue(sawTypes.contains("tool_result"))
        XCTAssertTrue(sawTypes.contains("text_delta"))
        XCTAssertTrue(sawTypes.contains("done"))
        XCTAssertFalse(collectedText.isEmpty)
    }
}
