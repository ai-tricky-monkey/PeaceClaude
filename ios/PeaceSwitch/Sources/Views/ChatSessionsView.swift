import SwiftUI

struct ChatSessionsView: View {
    @EnvironmentObject private var store: CockpitStore
    @ObservedObject var chatStore: ChatStore

    @State private var showConversation = false
    @State private var showNewChatSheet = false

    var body: some View {
        NavigationStack {
            VStack(spacing: 0) {
                if !store.state.gate.open || store.state.gate.manualLock {
                    HStack(spacing: 8) {
                        Image(systemName: "lock.fill")
                            .foregroundStyle(.white)
                        Text(store.tr("静态出口 Fail-Closed 已锁止：只读浏览历史记录，放行后可发起续聊",
                                      "Gate Locked (Fail-Closed): History read-only until unlocked"))
                            .font(.caption.weight(.medium))
                            .foregroundStyle(.white)
                        Spacer()
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 8)
                    .background(PeaceTheme.crimson)
                }

                workspaceFilterStrip

                if let err = chatStore.errorMessage {
                    HStack(spacing: 8) {
                        Image(systemName: "exclamationmark.triangle.fill")
                            .foregroundStyle(PeaceTheme.crimson)
                        Text(err)
                            .font(.caption)
                            .foregroundStyle(PeaceTheme.crimson)
                        Spacer()
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 6)
                }

                if chatStore.isLoadingList && chatStore.sessions.isEmpty {
                    Spacer()
                    ProgressView(store.tr("正在读取隔离档案中的 Claude 会话…", "Loading Claude sessions…"))
                    Spacer()
                } else if chatStore.sessions.isEmpty {
                    emptyStateView
                } else {
                    ScrollView {
                        LazyVStack(spacing: 10) {
                            ForEach(chatStore.sessions) { sess in
                                sessionCard(sess)
                            }
                        }
                        .padding(.horizontal, 16)
                        .padding(.vertical, 12)
                    }
                    .refreshable {
                        await chatStore.refreshSessions(mode: store.mode)
                    }
                }
            }
            .background(PeaceTheme.paper.ignoresSafeArea())
            .navigationTitle(store.tr("Claude 对话", "Claude Chat"))
            .navigationBarTitleDisplayMode(.inline)
            .searchable(
                text: $chatStore.searchQuery,
                prompt: store.tr("搜索会话标题、项目路径或分支", "Search sessions, cwd, branch")
            )
            .onChange(of: chatStore.searchQuery) { _, _ in
                Task { await chatStore.refreshSessions(mode: store.mode) }
            }
            .toolbar {
                ToolbarItem(placement: .topBarLeading) {
                    Button {
                        Task { await chatStore.loadAll(mode: store.mode, force: true) }
                    } label: {
                        Image(systemName: "arrow.clockwise")
                    }
                    .accessibilityLabel(store.tr("刷新对话列表", "Refresh Sessions"))
                }
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        showNewChatSheet = true
                    } label: {
                        Label(store.tr("新建会话", "New Chat"), systemImage: "square.and.pencil")
                            .labelStyle(.titleAndIcon)
                            .font(.subheadline.weight(.semibold))
                    }
                }
            }
            .navigationDestination(isPresented: $showConversation) {
                ChatConversationView(chatStore: chatStore)
            }
            .sheet(isPresented: $showNewChatSheet) {
                NewChatSheet(chatStore: chatStore) { launched in
                    showNewChatSheet = false
                    if launched {
                        showConversation = true
                    }
                }
            }
            .task(id: store.activeSessionID + "|" + (store.mode.isDemo ? "demo" : "live")) {
                await chatStore.loadAll(mode: store.mode)
            }
        }
    }

    private var workspaceFilterStrip: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) {
                filterChip(title: store.tr("全部项目", "All Projects"), path: "")
                ForEach(chatStore.workspaces) { ws in
                    filterChip(title: ws.name, path: ws.path)
                }
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 8)
        }
        .background(PeaceTheme.surface)
        .overlay(Divider(), alignment: .bottom)
    }

    private func filterChip(title: String, path: String) -> some View {
        let active = (chatStore.selectedWorkspaceFilter == path)
        return Button {
            chatStore.selectedWorkspaceFilter = path
            Task { await chatStore.refreshSessions(mode: store.mode) }
        } label: {
            Text(title)
                .font(.caption.weight(.semibold))
                .padding(.horizontal, 12)
                .padding(.vertical, 6)
                .background(active ? PeaceTheme.navy : PeaceTheme.surfaceMuted)
                .foregroundStyle(active ? .white : PeaceTheme.ink)
                .clipShape(Capsule())
        }
        .buttonStyle(.plain)
    }

    private func sessionCard(_ sess: ChatSessionSummary) -> some View {
        Button {
            Task {
                await chatStore.openSession(mode: store.mode, summary: sess)
                showConversation = true
            }
        } label: {
            VStack(alignment: .leading, spacing: 8) {
                HStack(alignment: .top, spacing: 8) {
                    VStack(alignment: .leading, spacing: 3) {
                        HStack(spacing: 6) {
                            if sess.running {
                                Circle().fill(PeaceTheme.emerald).frame(width: 7, height: 7)
                            }
                            Text(sess.title)
                                .font(.subheadline.weight(.semibold))
                                .foregroundStyle(PeaceTheme.ink)
                                .lineLimit(2)
                                .multilineTextAlignment(.leading)
                        }
                        if !sess.preview.isEmpty {
                            Text(sess.preview)
                                .font(.caption)
                                .foregroundStyle(PeaceTheme.inkMuted)
                                .lineLimit(2)
                                .multilineTextAlignment(.leading)
                        }
                    }
                    Spacer(minLength: 6)
                    Image(systemName: "chevron.right")
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(PeaceTheme.inkMuted)
                        .padding(.top, 4)
                }

                HStack(spacing: 6) {
                    Label(sess.projectName, systemImage: "folder")
                        .font(.caption2.weight(.medium))
                        .foregroundStyle(PeaceTheme.inkMuted)
                        .lineLimit(1)

                    if let branch = sess.gitBranch, !branch.isEmpty {
                        Text(branch)
                            .font(.caption2.monospaced())
                            .padding(.horizontal, 6)
                            .padding(.vertical, 2)
                            .background(PeaceTheme.surfaceMuted, in: Capsule())
                            .foregroundStyle(PeaceTheme.inkMuted)
                    }

                    if let m = sess.model, !m.isEmpty {
                        Text(shortModelName(m))
                            .font(.caption2.monospaced())
                            .padding(.horizontal, 6)
                            .padding(.vertical, 2)
                            .background(PeaceTheme.vermilion.opacity(0.12), in: Capsule())
                            .foregroundStyle(PeaceTheme.vermilion)
                    }

                    Spacer()

                    Text("\(sess.messageCount) 条")
                        .font(.caption2.monospacedDigit())
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }
            .atelierCard(borderColor: sess.running ? PeaceTheme.emerald.opacity(0.6) : PeaceTheme.border)
        }
        .buttonStyle(.plain)
    }

    private var emptyStateView: some View {
        VStack(spacing: 12) {
            Spacer()
            Image(systemName: "bubble.left.and.bubble.right")
                .font(.system(size: 38))
                .foregroundStyle(PeaceTheme.inkMuted)
            Text(store.tr("当前隔离档案暂无匹配的 Claude 会话", "No matching Claude sessions"))
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(PeaceTheme.ink)
            Text(store.tr("你可以直接点右上角「新建会话」，选择 Mac 仓库或随手对话沙盒发起新任务。",
                          "Tap New Chat above to start a session in any workspace on your Mac."))
                .font(.caption)
                .foregroundStyle(PeaceTheme.inkMuted)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 28)
            Button {
                showNewChatSheet = true
            } label: {
                Label(store.tr("立即发起 Claude 会话", "Start New Chat"), systemImage: "plus")
                    .font(.subheadline.weight(.semibold))
                    .padding(.horizontal, 18)
                    .padding(.vertical, 10)
                    .background(PeaceTheme.vermilion)
                    .foregroundStyle(.white)
                    .clipShape(Capsule())
            }
            .padding(.top, 4)
            Spacer()
        }
    }

    private func shortModelName(_ raw: String) -> String {
        let lower = raw.lowercased()
        if lower.contains("opus") { return "Opus" }
        if lower.contains("sonnet") { return "Sonnet" }
        if lower.contains("haiku") { return "Haiku" }
        return raw
    }
}

struct NewChatSheet: View {
    @EnvironmentObject private var store: CockpitStore
    @ObservedObject var chatStore: ChatStore
    let onDone: (Bool) -> Void

    @State private var selectedCWD: String = ""
    @State private var customCWD: String = ""
    @State private var useCustomCWD: Bool = false
    @State private var model: String = "default"
    @State private var effort: ChatEffortLevel = .high
    @State private var permMode: ChatPermissionMode = .plan
    @State private var taskPrompt: String = ""
    @State private var showBypassConfirm: Bool = false

    private var effectiveCWD: String {
        if useCustomCWD {
            return customCWD.trimmingCharacters(in: .whitespacesAndNewlines)
        }
        return selectedCWD
    }

    var body: some View {
        NavigationStack {
            Form {
                Section(store.tr("1. 选择工作目录（Mac 端执行路径）", "1. Workstation Directory (CWD)")) {
                    Toggle(store.tr("手动输入自定义目录", "Custom Directory Path"), isOn: $useCustomCWD)

                    if useCustomCWD {
                        TextField("/Users/you/workspace/project", text: $customCWD)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                            .font(.footnote.monospaced())
                    } else {
                        Picker(store.tr("工作区目录", "Workspace"), selection: $selectedCWD) {
                            ForEach(chatStore.workspaces) { ws in
                                Text("\(ws.name) (\(ws.sessionCount))")
                                    .tag(ws.path)
                            }
                        }
                        if !selectedCWD.isEmpty {
                            Text(selectedCWD)
                                .font(.caption2.monospaced())
                                .foregroundStyle(PeaceTheme.inkMuted)
                        }
                    }
                }

                Section(store.tr("2. 模型、推理深度与权限边界", "2. Model, Effort & Permissions")) {
                    Picker(store.tr("模型", "Model"), selection: $model) {
                        ForEach(chatStore.options?.models ?? [
                            ChatModelOption(id: "default", label: "默认配置", desc: ""),
                            ChatModelOption(id: "opus", label: "Claude Opus", desc: ""),
                            ChatModelOption(id: "sonnet", label: "Claude Sonnet", desc: ""),
                            ChatModelOption(id: "haiku", label: "Claude Haiku", desc: "")
                        ]) { opt in
                            Text(opt.label).tag(opt.id)
                        }
                    }

                    Picker(store.tr("推理深度 (Effort)", "Effort Level"), selection: $effort) {
                        ForEach(ChatEffortLevel.allCases) { lvl in
                            Text(lvl.title(lang: store.language)).tag(lvl)
                        }
                    }

                    Picker(store.tr("执行权限", "Permissions"), selection: $permMode) {
                        ForEach(ChatPermissionMode.allCases) { pm in
                            Text(pm.title(lang: store.language)).tag(pm)
                        }
                    }
                    .onChange(of: permMode) { oldVal, newVal in
                        if newVal.isDangerous && !oldVal.isDangerous {
                            permMode = oldVal
                            showBypassConfirm = true
                        }
                    }

                    if permMode.isDangerous {
                        Text(store.tr(
                            "⚠️ 当前已启用 Bypass 全放行模式：Claude 将直接修改文件或执行 shell 命令且不再询问确认。",
                            "⚠️ Bypass Permissions enabled: all file edits and shell commands run without confirmation."
                        ))
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.crimson)
                    }
                }

                Section(store.tr("3. 首条任务指令", "3. Initial Task / Prompt")) {
                    TextField(
                        store.tr("描述你希望 Claude 分析、排查或实现的内容…", "Describe your task for Claude…"),
                        text: $taskPrompt,
                        axis: .vertical
                    )
                    .lineLimit(3...8)
                }
            }
            .navigationTitle(store.tr("发起新 Claude 会话", "New Claude Session"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(store.tr("取消", "Cancel")) {
                        onDone(false)
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(store.tr("发起执行", "Start")) {
                        let cwd = effectiveCWD
                        let prompt = taskPrompt.trimmingCharacters(in: .whitespacesAndNewlines)
                        chatStore.prepareDraftNewSession(cwd: cwd, model: model, effort: effort, permission: permMode)
                        chatStore.sendPrompt(mode: store.mode, prompt: prompt, explicitCWD: cwd)
                        onDone(true)
                    }
                    .disabled(taskPrompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || effectiveCWD.isEmpty)
                }
            }
            .alert(
                store.tr("确认开启 Bypass 全放行权限？", "Enable Bypass Permissions?"),
                isPresented: $showBypassConfirm
            ) {
                Button(store.tr("确认开启", "Enable Bypass"), role: .destructive) {
                    permMode = .bypassPermissions
                }
                Button(store.tr("取消", "Cancel"), role: .cancel) {}
            } message: {
                Text(store.tr(
                    "Bypass 模式等效于 --dangerously-skip-permissions。仍强制处于 Mac 静态 IP 代理与目录隔离下。",
                    "Bypass mode skips all permission prompts while keeping static-IP isolation active."
                ))
            }
            .onAppear {
                if selectedCWD.isEmpty {
                    selectedCWD = chatStore.workspaces.first?.path ?? chatStore.options?.defaultCWD ?? ""
                }
                model = chatStore.selectedModel
                effort = chatStore.selectedEffort
                permMode = chatStore.selectedPermissionMode
            }
        }
    }
}
