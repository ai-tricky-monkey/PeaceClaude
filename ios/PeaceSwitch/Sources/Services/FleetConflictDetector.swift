import Foundation

struct FleetHostSnapshot: Equatable, Sendable {
    let sessionID: String
    let hostID: String
    let hostName: String
    let egressIP: String
    let accounts: [AccountProfile]
}

struct FleetHandoffStep: Equatable, Sendable {
    let sessionID: String
    let action: ActionRequest
}

/// Pure, deterministic Split-IP conflict detector across paired workstations.
/// Uses anonymized `email_hash` (falling back to normalized email only if legacy daemon omits `email_hash`).
enum FleetConflictDetector {
    static func detectConflicts(in hosts: [FleetHostSnapshot]) -> [FleetConflict] {
        struct BucketEntry {
            let host: FleetHostSnapshot
            let account: AccountProfile
        }
        var grouped: [String: [BucketEntry]] = [:]

        for host in hosts where !host.hostID.isEmpty {
            for acc in host.accounts {
                let isBusy = acc.leaseState == "active" ||
                    (acc.leaseState != "fenced" && (acc.active || !acc.runningDesktopPID.isEmpty))
                guard isBusy else { continue }
                let key = effectiveIdentityKey(for: acc)
                guard !key.isEmpty else { continue }
                grouped[key, default: []].append(BucketEntry(host: host, account: acc))
            }
        }

        var conflicts: [FleetConflict] = []
        for (key, entries) in grouped {
            var uniqueByHost: [String: FleetConflictHost] = [:]
            var label = ""
            for e in entries {
                if label.isEmpty {
                    label = e.account.displayName.isEmpty ? e.account.name : e.account.displayName
                }
                if uniqueByHost[e.host.hostID] == nil {
                    uniqueByHost[e.host.hostID] = FleetConflictHost(
                        sessionID: e.host.sessionID,
                        hostID: e.host.hostID,
                        hostName: e.host.hostName,
                        egressIP: e.host.egressIP,
                        profileName: e.account.name,
                        runningDesktopPID: e.account.runningDesktopPID
                    )
                }
            }
            if uniqueByHost.count >= 2 {
                let sortedHosts = uniqueByHost.values.sorted { $0.hostName < $1.hostName }
                conflicts.append(FleetConflict(
                    emailHash: key,
                    accountLabel: label.isEmpty ? key : label,
                    hosts: sortedHosts
                ))
            }
        }
        return conflicts.sorted { $0.accountLabel < $1.accountLabel }
    }

    /// Produces an exclusive handoff sequence: first fence all conflicting hosts so they stop
    /// Desktop processes and reject switches, then un-fence & activate on the target workstation.
    static func planExclusiveHandoff(
        conflict: FleetConflict,
        targetHostID: String,
        targetHostName: String
    ) -> [FleetHandoffStep] {
        guard let target = conflict.hosts.first(where: { $0.hostID == targetHostID }) else {
            return []
        }
        var steps: [FleetHandoffStep] = []
        for h in conflict.hosts where h.hostID != targetHostID {
            steps.append(FleetHandoffStep(
                sessionID: h.sessionID,
                action: ActionRequest(
                    action: "fence_profile",
                    profile: h.profileName,
                    reason: "Exclusive handoff to \(targetHostName) (anti-Split-IP)"
                )
            ))
        }
        steps.append(FleetHandoffStep(
            sessionID: target.sessionID,
            action: ActionRequest(
                action: "set_active",
                profile: target.profileName,
                releaseFence: true
            )
        ))
        return steps
    }

    private static func effectiveIdentityKey(for acc: AccountProfile) -> String {
        let hash = acc.emailHash.trimmingCharacters(in: .whitespacesAndNewlines)
        if !hash.isEmpty { return hash }
        let raw = acc.email.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        if !raw.isEmpty { return "email:\(raw)" }
        return ""
    }
}
