import XCTest

final class PeaceSwitchUITests: XCTestCase {
    override func setUpWithError() throws {
        continueAfterFailure = false
        addUIInterruptionMonitor(withDescription: "System Notification Permission Alert") { alert in
            for label in ["允许", "Allow", "好", "OK"] {
                let btn = alert.buttons[label]
                if btn.exists {
                    btn.tap()
                    return true
                }
            }
            return false
        }
    }

    private func dismissSpringBoardAlertIfPresent() {
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        for label in ["允许", "Allow", "好", "OK"] {
            let btn = springboard.alerts.buttons[label].firstMatch
            if btn.waitForExistence(timeout: 0.5) {
                btn.tap()
                break
            }
        }
    }

    private func firstExisting(_ candidates: [XCUIElement], timeout: TimeInterval = 5) -> XCUIElement? {
        let deadline = Date().addingTimeInterval(timeout)
        repeat {
            for el in candidates {
                let first = el.firstMatch
                if first.exists {
                    return first
                }
            }
            RunLoop.current.run(until: Date().addingTimeInterval(0.15))
        } while Date() < deadline
        return nil
    }

    private func attachScreenshot(_ app: XCUIApplication, name: String) {
        let shot = app.screenshot()
        let attachment = XCTAttachment(screenshot: shot)
        attachment.name = name
        attachment.lifetime = .keepAlways
        add(attachment)
    }

    private func tapTab(_ app: XCUIApplication, zh: String, en: String) {
        let tabBar = app.tabBars.firstMatch
        let zhBtn = tabBar.buttons[zh]
        let enBtn = tabBar.buttons[en]
        let target = firstExisting([zhBtn, enBtn], timeout: 5)
        XCTAssertNotNil(target, "Missing tab \(zh) / \(en)")
        target?.tap()
    }

    private func guardSettingsButton(_ app: XCUIApplication) -> XCUIElement {
        app.buttons.matching(NSPredicate(
            format: "label CONTAINS '连接详情' OR label CONTAINS 'Connection, Desktop Lock' OR label == '连接与系统设置' OR label == 'Connection & Settings'"
        )).firstMatch
    }

    private func ensureAtOnboarding(_ app: XCUIApplication) {
        let demoBtn = app.buttons["进入互动演示模式"]
        let demoBtnEn = app.buttons["Launch Interactive Demo Mode"]
        if firstExisting([demoBtn, demoBtnEn], timeout: 3) != nil {
            return
        }
        // If lingering paired session exists, navigate to Guard -> Settings -> Unpair.
        let guardTab = firstExisting([app.tabBars.buttons["安全守护"], app.tabBars.buttons["Guard"]], timeout: 3)
        if let guardTab {
            guardTab.tap()
            if let settingsBtn = firstExisting([guardSettingsButton(app)], timeout: 4) {
                settingsBtn.tap()
                if let unpairBtn = firstExisting([
                    app.buttons["解除当前配对并清除本地凭证"],
                    app.buttons["Unpair & Clear Keychain Token"]
                ], timeout: 4) {
                    unpairBtn.tap()
                    if let confirm = firstExisting([
                        app.alerts.buttons["解除配对"],
                        app.alerts.buttons["Unpair"]
                    ], timeout: 4) {
                        confirm.tap()
                    }
                }
            }
        }
    }

    func test01DemoModeFullFourTabTourAndP0P1Flows() throws {
        let app = XCUIApplication()
        app.launch()
        ensureAtOnboarding(app)
        XCTAssertNotNil(firstExisting([app.staticTexts["PeaceClaude"]], timeout: 4), "Onboarding must display unified PeaceClaude brand title")

        attachScreenshot(app, name: "01-onboarding")

        let demoBtn = try XCTUnwrap(firstExisting([
            app.buttons["进入互动演示模式"],
            app.buttons["Launch Interactive Demo Mode"]
        ], timeout: 6))
        demoBtn.tap()

        // 1. Cockpit Tab
        let gateLabel = firstExisting([
            app.staticTexts["静态出口已放行"],
            app.staticTexts["Egress Gate Open"]
        ], timeout: 6)
        XCTAssertNotNil(gateLabel, "Cockpit gate status must be visible in Demo Mode")
        attachScreenshot(app, name: "02-cockpit-demo")

        // 2. P0 Mobile Shield Tab
        tapTab(app, zh: "手机护盾", en: "Shield")
        let enableBtn = try XCTUnwrap(firstExisting([
            app.buttons["开启手机 AI 静态 IP 护盾"],
            app.buttons["Enable Mobile Static Shield"]
        ], timeout: 6))
        enableBtn.tap()
        let activeShield = firstExisting([
            app.staticTexts["手机 AI 静默护航中"],
            app.staticTexts["Static Shield Active"]
        ], timeout: 6)
        XCTAssertNotNil(activeShield, "Simulated P0 Mobile Shield must transition to active state")
        attachScreenshot(app, name: "03-mobile-shield-active")

        // 3. P1-A Fleet Console & Split-IP Conflict Resolution
        tapTab(app, zh: "多机中控", en: "Fleet")
        let conflictBanner = firstExisting([
            app.staticTexts["检测到 Split-IP 跨机双活风险"],
            app.staticTexts["Cross-Host Split-IP Conflict"]
        ], timeout: 6)
        XCTAssertNotNil(conflictBanner, "Dual-workstation demo must detect Split-IP conflict")
        attachScreenshot(app, name: "04-fleet-conflict")

        let keepHere = try XCTUnwrap(firstExisting([
            app.buttons["仅保留此机"],
            app.buttons["Keep Here"]
        ], timeout: 5))
        keepHere.tap()

        // Wait for conflict resolution and FENCED badge appearance
        let fencedBadge = firstExisting([app.staticTexts["FENCED"]], timeout: 6)
        XCTAssertNotNil(fencedBadge, "Resolving conflict must fence conflicting host profile")
        RunLoop.current.run(until: Date().addingTimeInterval(0.45))
        attachScreenshot(app, name: "05-fleet-resolved")

        // 4. P1-B OOB Security Guard Tab
        tapTab(app, zh: "安全守护", en: "Guard")
        let approveBtn = try XCTUnwrap(firstExisting([
            app.buttons["FaceID 批准放行"],
            app.buttons["Approve with Face ID"]
        ], timeout: 6))
        attachScreenshot(app, name: "06-guard-pending")
        approveBtn.tap()

        let emptyQueueHint = firstExisting([
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS '当前无待审批请求' OR label CONTAINS 'No pending approvals'")).firstMatch
        ], timeout: 6)
        XCTAssertNotNil(emptyQueueHint, "Approving pending item in Demo Mode should clear queue")
        RunLoop.current.run(until: Date().addingTimeInterval(0.35))
        attachScreenshot(app, name: "07-guard-approved")

        // 5. Remote Claude Chat Tab (Demo Mode)
        tapTab(app, zh: "对话", en: "Chat")
        let demoSessionCard = firstExisting([
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS '静态出口' OR label CONTAINS 'Markdown'")).firstMatch
        ], timeout: 8)
        XCTAssertNotNil(demoSessionCard, "Demo mode must show sample Claude sessions")
        RunLoop.current.run(until: Date().addingTimeInterval(0.4))
        attachScreenshot(app, name: "12-chat-sessions-demo")

        demoSessionCard?.tap()
        let composerExists = firstExisting([
            app.textFields.firstMatch,
            app.textViews.firstMatch,
            app.buttons["发送指令"],
            app.buttons["Send"]
        ], timeout: 8)
        XCTAssertNotNil(composerExists, "Conversation view must render composer controls")
        RunLoop.current.run(until: Date().addingTimeInterval(0.7))
        attachScreenshot(app, name: "13-chat-conversation-rich")

        let backBtn = app.navigationBars.buttons.element(boundBy: 0)
        if backBtn.exists {
            backBtn.tap()
        }
        let newChatBtn = try XCTUnwrap(firstExisting([
            app.buttons["新建会话"],
            app.buttons["New Chat"]
        ], timeout: 8))
        newChatBtn.tap()

        let sheetTitle = firstExisting([
            app.staticTexts["发起新 Claude 会话"],
            app.staticTexts["New Claude Session"],
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS '工作目录' OR label CONTAINS 'Permissions' OR label CONTAINS '执行权限'")).firstMatch
        ], timeout: 6)
        XCTAssertNotNil(sheetTitle, "NewChatSheet must present workspace directory and permissions options")
        RunLoop.current.run(until: Date().addingTimeInterval(0.4))
        attachScreenshot(app, name: "14-chat-new-sheet")

        if let cancelBtn = firstExisting([app.buttons["取消"], app.buttons["Cancel"]], timeout: 4) {
            cancelBtn.tap()
        }
        tapTab(app, zh: "总览", en: "Cockpit")

        // Exit demo back to clean onboarding state
        if let pairBack = firstExisting([
            app.buttons["去配对"],
            app.buttons["Pair PC"]
        ], timeout: 4) {
            pairBack.tap()
        }
    }

    func test02LiveDaemonEndToEndPairingAndRemoteSync() throws {
        guard let pairURL = ProcessInfo.processInfo.environment["PEACE_TEST_PAIR_URL"], !pairURL.isEmpty else {
            throw XCTSkip("PEACE_TEST_PAIR_URL not provided; skipping live daemon E2E UI test")
        }

        let app = XCUIApplication()
        app.launch()
        ensureAtOnboarding(app)

        let manualToggle = try XCTUnwrap(firstExisting([
            app.buttons["2. 手动粘贴链接或局域网地址"],
            app.buttons["2. Manual URL & Pair Code"]
        ], timeout: 6))
        manualToggle.tap()

        let payloadField = firstExisting([
            app.textFields["pair-payload-field"],
            app.textFields.element(boundBy: 0)
        ], timeout: 5)
        let resolvedField = try XCTUnwrap(payloadField)
        resolvedField.tap()
        resolvedField.typeText(pairURL)
        if let doneKey = firstExisting([app.keyboards.buttons["Done"], app.keyboards.buttons["完成"], app.keyboards.buttons["Return"]], timeout: 1.5), doneKey.exists {
            doneKey.tap()
        } else {
            resolvedField.typeText("\n")
        }
        RunLoop.current.run(until: Date().addingTimeInterval(0.4))

        let pairBtn = try XCTUnwrap(firstExisting([
            app.buttons["verify-pair-btn"],
            app.buttons["验证并配对设备"],
            app.buttons["Verify & Pair Device"]
        ], timeout: 5))
        pairBtn.tap()

        // Confirm live daemon state rendered in Cockpit
        let gateVisible = firstExisting([
            app.staticTexts["静态出口已放行"],
            app.staticTexts["Fail-Closed 熔断锁止"],
            app.staticTexts["Egress Gate Open"],
            app.staticTexts["Fail-Closed Locked"]
        ], timeout: 15)
        XCTAssertNotNil(gateVisible, "Simulator PeaceClaude must connect and render live daemon gate state")
        dismissSpringBoardAlertIfPresent()
        XCTAssertNotNil(firstExisting([
            app.navigationBars["PeaceClaude 工作台"],
            app.navigationBars["PeaceClaude Cockpit"],
            app.staticTexts["PeaceClaude 工作台"],
            app.staticTexts["PeaceClaude Cockpit"]
        ], timeout: 4), "Cockpit must show PeaceClaude brand title")
        attachScreenshot(app, name: "08-live-daemon-cockpit")

        // Navigate to Mobile Shield and inspect live daemon egress summary (expected IP + direct-socks5)
        tapTab(app, zh: "手机护盾", en: "Shield")
        let socksLabel = firstExisting([app.staticTexts["direct-socks5"]], timeout: 6)
        XCTAssertNotNil(socksLabel, "Mobile Shield must show live daemon upstream mode direct-socks5")
        let expectedHostIP = ProcessInfo.processInfo.environment["PEACE_TEST_EXPECTED_IP"] ?? "198.51.100.77"
        XCTAssertNotNil(firstExisting([app.staticTexts[expectedHostIP]], timeout: 6), "Mobile Shield must show expected static IP \(expectedHostIP)")
        attachScreenshot(app, name: "09-live-daemon-shield")

        tapTab(app, zh: "多机中控", en: "Fleet")
        let lockButtons = app.buttons.matching(NSPredicate(format: "label == '远程隔离账号' OR label == 'Fence Profile'"))
        if lockButtons.firstMatch.waitForExistence(timeout: 6) {
            lockButtons.firstMatch.tap()
            let fenced = firstExisting([app.staticTexts["FENCED"]], timeout: 6)
            XCTAssertNotNil(fenced, "Tapping remote fence in live simulator must mark live profile FENCED")
            RunLoop.current.run(until: Date().addingTimeInterval(0.45))
            attachScreenshot(app, name: "10-live-daemon-fenced")
        }

        // Verify Guard tab receives out-of-band approval & deny action executes against live daemon
        tapTab(app, zh: "安全守护", en: "Guard")
        let denyBtn = try XCTUnwrap(firstExisting([app.buttons["拒绝拦截"], app.buttons["Deny"]], timeout: 10), "Expected live out-of-band approval prompt on Guard tab")
        attachScreenshot(app, name: "11-live-daemon-guard-pending")
        denyBtn.tap()
        _ = firstExisting([
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS '当前无待审批请求' OR label CONTAINS 'No pending approvals'")).firstMatch
        ], timeout: 6)

        // Verify live daemon Chat Tab lists isolated session & loads authenticated media PNG
        tapTab(app, zh: "对话", en: "Chat")
        let liveSessionCard = try XCTUnwrap(firstExisting([
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'E2E Live Claude Session'")).firstMatch
        ], timeout: 12), "Live daemon session list must show E2E Live Claude Session")
        liveSessionCard.tap()

        let liveMsgText = firstExisting([
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'E2E Live Verification'")).firstMatch
        ], timeout: 10)
        XCTAssertNotNil(liveMsgText, "Live daemon session detail must render rich markdown response")
        let mediaCaption = firstExisting([
            app.staticTexts.matching(NSPredicate(format: "label CONTAINS 'e2e-shot.png'")).firstMatch
        ], timeout: 8)
        XCTAssertNotNil(mediaCaption, "Authenticated local media preview must render caption after image load")
        XCTAssertFalse(app.staticTexts["图片加载失败"].exists, "Authenticated PNG attachment must not fail")
        RunLoop.current.run(until: Date().addingTimeInterval(0.8))
        attachScreenshot(app, name: "15-live-daemon-chat")

        tapTab(app, zh: "安全守护", en: "Guard")
        if let settingsBtn = firstExisting([guardSettingsButton(app)], timeout: 4) {
            settingsBtn.tap()
            if let unpairBtn = firstExisting([app.buttons["解除当前配对并清除本地凭证"], app.buttons["Unpair & Clear Keychain Token"]], timeout: 4) {
                unpairBtn.tap()
                if let confirm = firstExisting([app.alerts.buttons["解除配对"], app.alerts.buttons["Unpair"]], timeout: 4) {
                    confirm.tap()
                }
            }
        }
    }
}
