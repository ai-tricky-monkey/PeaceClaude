import Foundation
import Security

struct MobileUpstreamPayload: Codable, Equatable, Sendable {
    var mode: String
    var host: String
    var port: Int
    var username: String
    var password: String
    var directReachable: Bool
    var note: String

    enum CodingKeys: String, CodingKey {
        case mode
        case host
        case port
        case username
        case password
        case directReachable = "direct_reachable"
        case note
    }

    init(
        mode: String = "local-proxy",
        host: String = "",
        port: Int = 0,
        username: String = "",
        password: String = "",
        directReachable: Bool = false,
        note: String = ""
    ) {
        self.mode = mode
        self.host = host
        self.port = port
        self.username = username
        self.password = password
        self.directReachable = directReachable
        self.note = note
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        mode = try c.decodeIfPresent(String.self, forKey: .mode) ?? "local-proxy"
        host = try c.decodeIfPresent(String.self, forKey: .host) ?? ""
        port = try c.decodeIfPresent(Int.self, forKey: .port) ?? 0
        username = try c.decodeIfPresent(String.self, forKey: .username) ?? ""
        password = try c.decodeIfPresent(String.self, forKey: .password) ?? ""
        directReachable = try c.decodeIfPresent(Bool.self, forKey: .directReachable) ?? false
        note = try c.decodeIfPresent(String.self, forKey: .note) ?? ""
    }
}

struct MobileEgressProfile: Codable, Equatable, Sendable {
    var ok: Bool
    var hostID: String
    var hostName: String
    var version: Int
    var syncedAt: String
    var upstream: MobileUpstreamPayload
    var expectedIP: String
    var country: String
    var city: String
    var timezone: String
    var language: String
    var locale: String
    var enabledProviderPacks: [String]
    var protectedDomains: [String]
    var directDomains: [String]
    var failClosed: Bool
    var pacScript: String

    enum CodingKeys: String, CodingKey {
        case ok
        case hostID = "host_id"
        case hostName = "host_name"
        case version
        case syncedAt = "synced_at"
        case upstream
        case expectedIP = "expected_ip"
        case country
        case city
        case timezone
        case language
        case locale
        case enabledProviderPacks = "enabled_provider_packs"
        case protectedDomains = "protected_domains"
        case directDomains = "direct_domains"
        case failClosed = "fail_closed"
        case pacScript = "pac_script"
    }

    init(
        ok: Bool = false,
        hostID: String = "",
        hostName: String = "",
        version: Int = 1,
        syncedAt: String = "",
        upstream: MobileUpstreamPayload = MobileUpstreamPayload(),
        expectedIP: String = "",
        country: String = "",
        city: String = "",
        timezone: String = "",
        language: String = "",
        locale: String = "",
        enabledProviderPacks: [String] = ["claude"],
        protectedDomains: [String] = [],
        directDomains: [String] = [],
        failClosed: Bool = true,
        pacScript: String = ""
    ) {
        self.ok = ok
        self.hostID = hostID
        self.hostName = hostName
        self.version = version
        self.syncedAt = syncedAt
        self.upstream = upstream
        self.expectedIP = expectedIP
        self.country = country
        self.city = city
        self.timezone = timezone
        self.language = language
        self.locale = locale
        self.enabledProviderPacks = enabledProviderPacks
        self.protectedDomains = protectedDomains
        self.directDomains = directDomains
        self.failClosed = failClosed
        self.pacScript = pacScript
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        ok = try c.decodeIfPresent(Bool.self, forKey: .ok) ?? false
        hostID = try c.decodeIfPresent(String.self, forKey: .hostID) ?? ""
        hostName = try c.decodeIfPresent(String.self, forKey: .hostName) ?? ""
        version = try c.decodeIfPresent(Int.self, forKey: .version) ?? 1
        syncedAt = try c.decodeIfPresent(String.self, forKey: .syncedAt) ?? ""
        upstream = try c.decodeIfPresent(MobileUpstreamPayload.self, forKey: .upstream) ?? MobileUpstreamPayload()
        expectedIP = try c.decodeIfPresent(String.self, forKey: .expectedIP) ?? ""
        country = try c.decodeIfPresent(String.self, forKey: .country) ?? ""
        city = try c.decodeIfPresent(String.self, forKey: .city) ?? ""
        timezone = try c.decodeIfPresent(String.self, forKey: .timezone) ?? ""
        language = try c.decodeIfPresent(String.self, forKey: .language) ?? ""
        locale = try c.decodeIfPresent(String.self, forKey: .locale) ?? ""
        enabledProviderPacks = try c.decodeIfPresent([String].self, forKey: .enabledProviderPacks) ?? ["claude"]
        protectedDomains = try c.decodeIfPresent([String].self, forKey: .protectedDomains) ?? []
        directDomains = try c.decodeIfPresent([String].self, forKey: .directDomains) ?? []
        failClosed = try c.decodeIfPresent(Bool.self, forKey: .failClosed) ?? true
        pacScript = try c.decodeIfPresent(String.self, forKey: .pacScript) ?? ""
    }
}

/// Keychain store shared by both PeaceSwitch main app and PeaceTunnelExtension via
/// the common `keychain-access-groups` entitlement (`$(AppIdentifierPrefix)com.peaceclaude.switch.shared`).
/// Upstream proxy credentials NEVER enter UserDefaults or plain-text files.
enum SharedEgressKeychain {
    private static let service = "com.peaceclaude.switch.egress"
    private static let account = "synced_mobile_egress_profile"

    @discardableResult
    static func save(_ profile: MobileEgressProfile) -> Bool {
        guard let data = try? JSONEncoder().encode(profile) else { return false }
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        SecItemDelete(query as CFDictionary)
        var attrs = query
        attrs[kSecValueData as String] = data
        attrs[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        return SecItemAdd(attrs as CFDictionary, nil) == errSecSuccess
    }

    static func load() -> MobileEgressProfile? {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne,
        ]
        var ref: AnyObject?
        guard SecItemCopyMatching(query as CFDictionary, &ref) == errSecSuccess,
              let data = ref as? Data else {
            return nil
        }
        return try? JSONDecoder().decode(MobileEgressProfile.self, from: data)
    }

    static func clear() {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        SecItemDelete(query as CFDictionary)
    }
}
