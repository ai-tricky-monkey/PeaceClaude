import Foundation

enum ChatPermissionMode: String, CaseIterable, Codable, Identifiable, Sendable {
    case plan
    case `default`
    case acceptEdits
    case auto
    case bypassPermissions

    var id: String { rawValue }

    var isDangerous: Bool {
        self == .bypassPermissions
    }

    func title(lang: AppLanguage) -> String {
        switch self {
        case .plan: return lang == .zh ? "Plan · 只读规划" : "Plan (Read-Only)"
        case .default: return lang == .zh ? "Default · 问答受控" : "Default"
        case .acceptEdits: return lang == .zh ? "Accept Edits · 自动编辑" : "Accept Edits"
        case .auto: return lang == .zh ? "Auto · 智能审批" : "Auto Approval"
        case .bypassPermissions: return lang == .zh ? "Bypass · 全放行模式" : "Bypass Permissions"
        }
    }

    func shortTag(lang: AppLanguage) -> String {
        switch self {
        case .plan: return lang == .zh ? "只读规划" : "Plan"
        case .default: return lang == .zh ? "受控问答" : "Default"
        case .acceptEdits: return lang == .zh ? "允许编辑" : "Edits"
        case .auto: return lang == .zh ? "智能放行" : "Auto"
        case .bypassPermissions: return lang == .zh ? "全放行 Bypass" : "Bypass"
        }
    }

    func iconName() -> String {
        switch self {
        case .plan: return "doc.text.magnifyingglass"
        case .default: return "hand.raised"
        case .acceptEdits: return "pencil.and.outline"
        case .auto: return "wand.and.stars"
        case .bypassPermissions: return "bolt.shield.fill"
        }
    }
}

enum ChatEffortLevel: String, CaseIterable, Codable, Identifiable, Sendable {
    case low
    case medium
    case high
    case xhigh
    case max

    var id: String { rawValue }

    func title(lang: AppLanguage) -> String {
        switch self {
        case .low: return lang == .zh ? "Low · 快速" : "Low"
        case .medium: return lang == .zh ? "Medium · 均衡" : "Medium"
        case .high: return lang == .zh ? "High · 深度" : "High"
        case .xhigh: return lang == .zh ? "xHigh · 极深" : "xHigh"
        case .max: return lang == .zh ? "Max · 极限" : "Max"
        }
    }

    var shortLabel: String {
        switch self {
        case .low: return "Low"
        case .medium: return "Med"
        case .high: return "High"
        case .xhigh: return "xHigh"
        case .max: return "Max"
        }
    }
}

struct ChatModelOption: Codable, Identifiable, Equatable, Sendable {
    let id: String
    let label: String
    let desc: String
}

struct ChatEffortOption: Codable, Identifiable, Equatable, Sendable {
    let id: String
    let label: String
}

struct ChatPermissionOption: Codable, Identifiable, Equatable, Sendable {
    let id: String
    let label: String
    let desc: String
    let dangerous: Bool
}

struct ChatWorkspaceOption: Codable, Identifiable, Equatable, Sendable {
    var id: String { path }
    let path: String
    let name: String
    let sessionCount: Int
    let lastUsedAt: String?
    let isDefault: Bool?

    enum CodingKeys: String, CodingKey {
        case path
        case name
        case sessionCount = "session_count"
        case lastUsedAt = "last_used_at"
        case isDefault = "is_default"
    }
}

struct ChatSessionSummary: Codable, Identifiable, Equatable, Sendable {
    let id: String
    var title: String
    var preview: String
    var cwd: String
    var projectName: String
    var gitBranch: String?
    var model: String?
    var effort: String?
    var messageCount: Int
    var updatedAt: String
    var createdAt: String
    var running: Bool
    var profile: String

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case preview
        case cwd
        case projectName = "project_name"
        case gitBranch = "git_branch"
        case model
        case effort
        case messageCount = "message_count"
        case updatedAt = "updated_at"
        case createdAt = "created_at"
        case running
        case profile
    }
}

struct ChatContentBlock: Codable, Identifiable, Equatable, Sendable {
    var localID: String
    let type: String // text | thinking | tool_use | tool_result | image
    var text: String?
    var thinking: String?
    var toolID: String?
    var toolName: String?
    var toolInput: String?
    var toolUseID: String?
    var content: String?
    var isError: Bool?
    var mediaType: String?
    var imageURL: String?
    var localPath: String?

    var id: String { localID }

    enum CodingKeys: String, CodingKey {
        case type
        case text
        case thinking
        case toolID = "tool_id"
        case toolName = "tool_name"
        case toolInput = "tool_input"
        case toolUseID = "tool_use_id"
        case content
        case isError = "is_error"
        case mediaType = "media_type"
        case imageURL = "image_url"
        case localPath = "local_path"
    }

    init(
        localID: String = UUID().uuidString,
        type: String,
        text: String? = nil,
        thinking: String? = nil,
        toolID: String? = nil,
        toolName: String? = nil,
        toolInput: String? = nil,
        toolUseID: String? = nil,
        content: String? = nil,
        isError: Bool? = nil,
        mediaType: String? = nil,
        imageURL: String? = nil,
        localPath: String? = nil
    ) {
        self.localID = localID
        self.type = type
        self.text = text
        self.thinking = thinking
        self.toolID = toolID
        self.toolName = toolName
        self.toolInput = toolInput
        self.toolUseID = toolUseID
        self.content = content
        self.isError = isError
        self.mediaType = mediaType
        self.imageURL = imageURL
        self.localPath = localPath
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.localID = UUID().uuidString
        self.type = try c.decode(String.self, forKey: .type)
        self.text = try c.decodeIfPresent(String.self, forKey: .text)
        self.thinking = try c.decodeIfPresent(String.self, forKey: .thinking)
        self.toolID = try c.decodeIfPresent(String.self, forKey: .toolID)
        self.toolName = try c.decodeIfPresent(String.self, forKey: .toolName)
        self.toolInput = try c.decodeIfPresent(String.self, forKey: .toolInput)
        self.toolUseID = try c.decodeIfPresent(String.self, forKey: .toolUseID)
        self.content = try c.decodeIfPresent(String.self, forKey: .content)
        self.isError = try c.decodeIfPresent(Bool.self, forKey: .isError)
        self.mediaType = try c.decodeIfPresent(String.self, forKey: .mediaType)
        self.imageURL = try c.decodeIfPresent(String.self, forKey: .imageURL)
        self.localPath = try c.decodeIfPresent(String.self, forKey: .localPath)
    }
}

struct ChatAttachment: Codable, Identifiable, Equatable, Sendable {
    var id: String {
        [kind, url ?? "", localPath ?? "", title ?? ""].joined(separator: "|")
    }
    let kind: String // web | image | video
    let title: String?
    let url: String?
    let localPath: String?
    let mimeType: String?

    enum CodingKeys: String, CodingKey {
        case kind
        case title
        case url
        case localPath = "local_path"
        case mimeType = "mime_type"
    }
}

struct ChatMessage: Codable, Identifiable, Equatable, Sendable {
    let id: String
    let role: String // user | assistant
    var timestamp: String?
    var model: String?
    var effort: String?
    var blocks: [ChatContentBlock]
    var attachments: [ChatAttachment]?
}

struct ChatSessionDetail: Codable, Equatable, Sendable {
    var summary: ChatSessionSummary
    var messages: [ChatMessage]
    var truncated: Bool?
}

struct ChatActiveRun: Codable, Identifiable, Equatable, Sendable {
    var id: String { runID }
    let runID: String
    let sessionID: String?
    let cwd: String
    let model: String?
    let effort: String?
    let permissionMode: String?
    let startedAt: String

    enum CodingKeys: String, CodingKey {
        case runID = "run_id"
        case sessionID = "session_id"
        case cwd
        case model
        case effort
        case permissionMode = "permission_mode"
        case startedAt = "started_at"
    }
}

struct ChatOptionsResponse: Codable, Equatable, Sendable {
    let ok: Bool
    let activeProfile: String
    let claudeCLIReady: Bool
    let gateOpen: Bool
    let defaultCWD: String
    let workspaces: [ChatWorkspaceOption]
    let activeRuns: [ChatActiveRun]?
    let models: [ChatModelOption]
    let efforts: [ChatEffortOption]
    let permissionModes: [ChatPermissionOption]

    enum CodingKeys: String, CodingKey {
        case ok
        case activeProfile = "active_profile"
        case claudeCLIReady = "claude_cli_ready"
        case gateOpen = "gate_open"
        case defaultCWD = "default_cwd"
        case workspaces
        case activeRuns = "active_runs"
        case models
        case efforts
        case permissionModes = "permission_modes"
    }
}

struct ChatSessionsResponse: Codable, Equatable, Sendable {
    let ok: Bool
    let profile: String
    let sessions: [ChatSessionSummary]
    let workspaces: [ChatWorkspaceOption]
    let activeRuns: [ChatActiveRun]?

    enum CodingKeys: String, CodingKey {
        case ok
        case profile
        case sessions
        case workspaces
        case activeRuns = "active_runs"
    }
}

struct ChatSessionDetailResponse: Codable, Equatable, Sendable {
    let ok: Bool
    let profile: String
    let detail: ChatSessionDetail
}

struct ChatSendRequest: Codable, Sendable {
    let sessionID: String?
    let cwd: String?
    let prompt: String
    let model: String?
    let effort: String?
    let permissionMode: String?
    let profile: String?

    enum CodingKeys: String, CodingKey {
        case sessionID = "session_id"
        case cwd
        case prompt
        case model
        case effort
        case permissionMode = "permission_mode"
        case profile
    }
}

struct ChatStreamEvent: Codable, Sendable {
    let event: String
    let runID: String
    let sessionID: String?
    let model: String?
    let cwd: String?
    let effort: String?
    let permissionMode: String?
    let delta: String?
    let toolID: String?
    let toolName: String?
    let toolInput: String?
    let content: String?
    let isError: Bool?
    let costUSD: Double?
    let durationMS: Int64?
    let status: String?
    let error: String?
    let attachments: [ChatAttachment]?

    enum CodingKeys: String, CodingKey {
        case event
        case runID = "run_id"
        case sessionID = "session_id"
        case model
        case cwd
        case effort
        case permissionMode = "permission_mode"
        case delta
        case toolID = "tool_id"
        case toolName = "tool_name"
        case toolInput = "tool_input"
        case content
        case isError = "is_error"
        case costUSD = "cost_usd"
        case durationMS = "duration_ms"
        case status
        case error
        case attachments
    }
}
