import Foundation
import Security

enum KeychainStore {
    private static let service = "com.peaceclaude.switch.pairing"
    private static let legacyAccount = "default_pairing_record"
    private static let multiAccount = "workstation_pairing_records_v2"
    private static let activeDefaultsKey = "com.peaceclaude.switch.activeWorkstationID"

    // MARK: - Backward-Compatible Single Record Helpers

    static func load() -> PairingRecord? {
        let all = loadWorkstations()
        if let activeID = activeWorkstationID(),
           let matched = all.first(where: { $0.id == activeID }) {
            return matched
        }
        return all.first ?? readSingleLegacy()
    }

    @discardableResult
    static func save(_ record: PairingRecord) -> Bool {
        var all = loadWorkstations()
        if let idx = all.firstIndex(where: { $0.id == record.id || $0.baseURL == record.baseURL }) {
            all[idx] = record
        } else {
            all.append(record)
        }
        setActiveWorkstationID(record.id)
        let legacyOK = writeSecret(account: legacyAccount, encodable: record)
        let listOK = saveWorkstations(all)
        return legacyOK && listOK
    }

    @discardableResult
    static func clear() -> Bool {
        UserDefaults.standard.removeObject(forKey: activeDefaultsKey)
        let a = deleteSecret(account: legacyAccount)
        let b = deleteSecret(account: multiAccount)
        return a && b
    }

    // MARK: - Multi-Workstation Vault (P1-A)

    static func loadWorkstations() -> [PairingRecord] {
        if let records: [PairingRecord] = readSecret(account: multiAccount), !records.isEmpty {
            return records
        }
        if let legacy = readSingleLegacy() {
            _ = saveWorkstations([legacy])
            return [legacy]
        }
        return []
    }

    @discardableResult
    static func saveWorkstations(_ records: [PairingRecord]) -> Bool {
        if records.isEmpty {
            return clear()
        }
        if let first = records.first {
            _ = writeSecret(account: legacyAccount, encodable: first)
        }
        return writeSecret(account: multiAccount, encodable: records)
    }

    @discardableResult
    static func upsertWorkstation(_ record: PairingRecord) -> [PairingRecord] {
        var all = loadWorkstations()
        if let idx = all.firstIndex(where: { $0.id == record.id || $0.baseURL == record.baseURL }) {
            all[idx] = record
        } else {
            all.append(record)
        }
        _ = saveWorkstations(all)
        setActiveWorkstationID(record.id)
        return all
    }

    @discardableResult
    static func removeWorkstation(id: String) -> [PairingRecord] {
        var all = loadWorkstations()
        all.removeAll { $0.id == id }
        if all.isEmpty {
            _ = clear()
            return []
        }
        if activeWorkstationID() == id {
            setActiveWorkstationID(all.first?.id)
        }
        _ = saveWorkstations(all)
        return all
    }

    static func activeWorkstationID() -> String? {
        UserDefaults.standard.string(forKey: activeDefaultsKey)
    }

    static func setActiveWorkstationID(_ id: String?) {
        if let id, !id.isEmpty {
            UserDefaults.standard.set(id, forKey: activeDefaultsKey)
        } else {
            UserDefaults.standard.removeObject(forKey: activeDefaultsKey)
        }
    }

    // MARK: - Low-Level SecItem Helpers

    private static func readSingleLegacy() -> PairingRecord? {
        readSecret(account: legacyAccount)
    }

    private static func readSecret<T: Decodable>(account: String) -> T? {
        let query: [CFString: Any] = [
            kSecClass: kSecClassGenericPassword,
            kSecAttrService: service,
            kSecAttrAccount: account,
            kSecReturnData: true,
            kSecMatchLimit: kSecMatchLimitOne
        ]
        var result: AnyObject?
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        guard status == errSecSuccess, let data = result as? Data else {
            return nil
        }
        return try? JSONDecoder().decode(T.self, from: data)
    }

    private static func writeSecret<T: Encodable>(account: String, encodable: T) -> Bool {
        guard let data = try? JSONEncoder().encode(encodable) else {
            return false
        }
        let query: [CFString: Any] = [
            kSecClass: kSecClassGenericPassword,
            kSecAttrService: service,
            kSecAttrAccount: account
        ]
        let attributes: [CFString: Any] = [
            kSecValueData: data,
            kSecAttrAccessible: kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        ]
        let updateStatus = SecItemUpdate(query as CFDictionary, attributes as CFDictionary)
        if updateStatus == errSecSuccess {
            return true
        }
        if updateStatus == errSecItemNotFound {
            var addItem = query
            addItem[kSecValueData] = data
            addItem[kSecAttrAccessible] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
            return SecItemAdd(addItem as CFDictionary, nil) == errSecSuccess
        }
        return false
    }

    private static func deleteSecret(account: String) -> Bool {
        let query: [CFString: Any] = [
            kSecClass: kSecClassGenericPassword,
            kSecAttrService: service,
            kSecAttrAccount: account
        ]
        let status = SecItemDelete(query as CFDictionary)
        return status == errSecSuccess || status == errSecItemNotFound
    }
}
