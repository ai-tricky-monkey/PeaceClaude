import Foundation
import LocalAuthentication

protocol BiometricAuthenticating: Sendable {
    func verify(reason: String) async throws
}

enum BiometricError: LocalizedError {
    case cancelled
    case unavailable(String)
    case failed(String)

    var errorDescription: String? {
        switch self {
        case .cancelled:
            return "已取消生物识别验证"
        case .unavailable(let msg), .failed(let msg):
            return msg
        }
    }
}

struct BiometricGuard: BiometricAuthenticating {
    func verify(reason: String) async throws {
        let context = LAContext()
        context.localizedCancelTitle = "取消"
        var authError: NSError?
        guard context.canEvaluatePolicy(.deviceOwnerAuthentication, error: &authError) else {
            throw BiometricError.unavailable(authError?.localizedDescription ?? "设备未启用 FaceID / 锁屏密码验证")
        }
        do {
            let ok = try await context.evaluatePolicy(.deviceOwnerAuthentication, localizedReason: reason)
            if !ok {
                throw BiometricError.failed("身份验证未通过")
            }
        } catch let laErr as LAError {
            switch laErr.code {
            case .userCancel, .systemCancel, .appCancel:
                throw BiometricError.cancelled
            default:
                throw BiometricError.failed(laErr.localizedDescription)
            }
        }
    }
}
