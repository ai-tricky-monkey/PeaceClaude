import Foundation
import UserNotifications

/// Delivers high-priority local notifications for critical security alerts (egress drift,
/// direct IP leaks) and out-of-band FaceID approval prompts.
@MainActor
final class AlertNotificationManager {
    private var notifiedAlertIDs: Set<String> = []
    private var notifiedApprovalIDs: Set<String> = []
    private var requestedAuthorization = false

    func requestPermissionIfNeeded() {
        guard !requestedAuthorization else { return }
        requestedAuthorization = true
        UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .sound, .badge]) { _, _ in }
    }

    func process(hostName: String, alerts: [SecurityAlert], pendingApprovals: [ApprovalRequest]) {
        let highAlerts = alerts.filter { !$0.acknowledged && ($0.severity == "critical" || $0.category == "egress_drift" || $0.category == "host_direct_leak") }
        for alert in highAlerts where !notifiedAlertIDs.contains(alert.id) {
            notifiedAlertIDs.insert(alert.id)
            postLocalNotification(
                identifier: "alert-\(alert.id)",
                title: "⚠️ [\(hostName)] \(alert.title)",
                body: alert.detail,
                timeSensitive: true
            )
        }

        for req in pendingApprovals where req.status == "pending" && !notifiedApprovalIDs.contains(req.id) {
            notifiedApprovalIDs.insert(req.id)
            postLocalNotification(
                identifier: "approval-\(req.id)",
                title: "🔐 [\(hostName)] 需要手机 FaceID 审批",
                body: req.summary,
                timeSensitive: true
            )
        }
    }

    private func postLocalNotification(identifier: String, title: String, body: String, timeSensitive: Bool) {
        let content = UNMutableNotificationContent()
        content.title = title
        content.body = body
        content.sound = .default
        if timeSensitive {
            content.interruptionLevel = .timeSensitive
        }
        let trigger = UNTimeIntervalNotificationTrigger(timeInterval: 0.5, repeats: false)
        let req = UNNotificationRequest(identifier: identifier, content: content, trigger: trigger)
        UNUserNotificationCenter.current().add(req, withCompletionHandler: nil)
    }
}
