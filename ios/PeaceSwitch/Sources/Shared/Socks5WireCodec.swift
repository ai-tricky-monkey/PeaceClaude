import Foundation

/// Pure-Swift, zero-dependency RFC 1928 (SOCKS5) + RFC 1929 (Username/Password Auth) +
/// HTTP CONNECT header wire encoder/decoder shared between the Network Extension and tests.
enum Socks5WireCodec {
    static let version5: UInt8 = 0x05
    static let authVersion1: UInt8 = 0x01
    static let methodNoAuth: UInt8 = 0x00
    static let methodUserPass: UInt8 = 0x02
    static let methodNoAcceptable: UInt8 = 0xFF
    static let cmdConnect: UInt8 = 0x01
    static let atypIPv4: UInt8 = 0x01
    static let atypDomain: UInt8 = 0x03
    static let atypIPv6: UInt8 = 0x04

    /// Builds RFC 1928 greeting offering NoAuth (and UserPass when enabled).
    static func greeting(supportsUserPass: Bool) -> Data {
        if supportsUserPass {
            return Data([version5, 0x02, methodNoAuth, methodUserPass])
        }
        return Data([version5, 0x01, methodNoAuth])
    }

    /// Parses the 2-byte server method selection reply. Returns chosen method byte or nil if incomplete/invalid.
    static func parseGreetingReply(_ data: Data) -> UInt8? {
        guard data.count >= 2 else { return nil }
        let b0 = data[data.startIndex]
        let b1 = data[data.startIndex + 1]
        guard b0 == version5 else { return methodNoAcceptable }
        return b1
    }

    /// Builds RFC 1929 username/password sub-negotiation packet.
    static func usernamePasswordAuth(username: String, password: String) -> Data? {
        let uBytes = Array(username.utf8)
        let pBytes = Array(password.utf8)
        guard uBytes.count <= 255, pBytes.count <= 255 else { return nil }
        var out = Data(capacity: 3 + uBytes.count + pBytes.count)
        out.append(authVersion1)
        out.append(UInt8(uBytes.count))
        out.append(contentsOf: uBytes)
        out.append(UInt8(pBytes.count))
        out.append(contentsOf: pBytes)
        return out
    }

    /// Parses RFC 1929 2-byte authentication status reply (version=0x01, status=0x00 => true).
    static func parseAuthReply(_ data: Data) -> Bool? {
        guard data.count >= 2 else { return nil }
        let ver = data[data.startIndex]
        let status = data[data.startIndex + 1]
        return ver == authVersion1 && status == 0x00
    }

    /// Builds RFC 1928 CONNECT request using ATYP=0x03 (domain) so DNS resolves at the remote static IP node.
    static func connectDomainRequest(host: String, port: UInt16) -> Data? {
        let trimmed = host.trimmingCharacters(in: .whitespacesAndNewlines)
        let hostBytes = Array(trimmed.utf8)
        guard !hostBytes.isEmpty, hostBytes.count <= 255 else { return nil }
        var out = Data(capacity: 7 + hostBytes.count)
        out.append(version5)
        out.append(cmdConnect)
        out.append(0x00) // RSV
        out.append(atypDomain)
        out.append(UInt8(hostBytes.count))
        out.append(contentsOf: hostBytes)
        out.append(UInt8((port >> 8) & 0xFF))
        out.append(UInt8(port & 0xFF))
        return out
    }

    struct ConnectReply {
        let complete: Bool
        let succeeded: Bool
        let replyCode: UInt8
        let headerBytes: Int
    }

    /// Inspects SOCKS5 CONNECT reply bytes and computes total header length across ATYP=0x01/0x03/0x04.
    static func parseConnectReply(_ data: Data) -> ConnectReply {
        guard data.count >= 4 else {
            return ConnectReply(complete: false, succeeded: false, replyCode: 0xFF, headerBytes: 0)
        }
        let s = data.startIndex
        let ver = data[s]
        let rep = data[s + 1]
        let atyp = data[s + 3]
        if ver != version5 {
            return ConnectReply(complete: true, succeeded: false, replyCode: 0xFF, headerBytes: 4)
        }
        let totalLen: Int
        switch atyp {
        case atypIPv4:
            totalLen = 10
        case atypIPv6:
            totalLen = 22
        case atypDomain:
            guard data.count >= 5 else {
                return ConnectReply(complete: false, succeeded: false, replyCode: rep, headerBytes: 0)
            }
            let dLen = Int(data[s + 4])
            totalLen = 7 + dLen
        default:
            return ConnectReply(complete: true, succeeded: false, replyCode: 0x08, headerBytes: 4)
        }
        guard data.count >= totalLen else {
            return ConnectReply(complete: false, succeeded: false, replyCode: rep, headerBytes: 0)
        }
        return ConnectReply(complete: true, succeeded: rep == 0x00, replyCode: rep, headerBytes: totalLen)
    }

    struct HTTPConnectHeader: Equatable {
        let host: String
        let port: UInt16
        let remainderOffset: Int
    }

    /// Parses an HTTP/1.x `CONNECT host:port HTTP/1.1` preamble ending with `\r\n\r\n`.
    static func parseHTTPConnectHeader(_ data: Data) -> HTTPConnectHeader? {
        let separator = Data("\r\n\r\n".utf8)
        guard let range = data.range(of: separator) else { return nil }
        guard let headStr = String(data: data.subdata(in: data.startIndex..<range.lowerBound), encoding: .utf8) else {
            return nil
        }
        guard let firstLine = headStr.split(separator: "\r\n", omittingEmptySubsequences: true).first else {
            return nil
        }
        let parts = firstLine.split(separator: " ", omittingEmptySubsequences: true)
        guard parts.count >= 2, parts[0].uppercased() == "CONNECT" else {
            return nil
        }
        let target = String(parts[1]).trimmingCharacters(in: .whitespacesAndNewlines)
        guard let (host, port) = splitHostPort(target, defaultPort: 443), !host.isEmpty else {
            return nil
        }
        let offset = data.distance(from: data.startIndex, to: range.upperBound)
        return HTTPConnectHeader(host: host, port: port, remainderOffset: offset)
    }

    static func splitHostPort(_ target: String, defaultPort: UInt16) -> (String, UInt16)? {
        if target.hasPrefix("["), let closeIdx = target.firstIndex(of: "]") {
            let host = String(target[target.index(after: target.startIndex)..<closeIdx])
            let tail = target[target.index(after: closeIdx)...]
            if tail.hasPrefix(":"), let p = UInt16(tail.dropFirst()), p > 0 {
                return (host, p)
            }
            return (host, defaultPort)
        }
        let colons = target.filter { $0 == ":" }.count
        if colons == 1, let idx = target.lastIndex(of: ":") {
            let host = String(target[..<idx])
            let portStr = String(target[target.index(after: idx)...])
            guard let p = UInt16(portStr), p > 0 else { return nil }
            return (host, p)
        }
        if colons == 0 {
            return (target, defaultPort)
        }
        return nil
    }
}
