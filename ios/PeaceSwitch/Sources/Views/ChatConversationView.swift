import SwiftUI

struct ChatConversationView: View {
    @EnvironmentObject private var store: CockpitStore
    @ObservedObject var chatStore: ChatStore
    @State private var draftInput: String = ""

    private var detail: ChatSessionDetail? {
        chatStore.activeDetail
    }

    var body: some View {
        VStack(spacing: 0) {
            sessionHeaderStrip

            if let err = chatStore.errorMessage {
                HStack(spacing: 8) {
                    Image(systemName: "exclamationmark.triangle.fill")
                        .foregroundStyle(PeaceTheme.crimson)
                    Text(err)
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.crimson)
                    Spacer()
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 8)
                .background(PeaceTheme.crimson.opacity(0.1))
            }

            if chatStore.isLoadingDetail && (detail?.messages.isEmpty ?? true) {
                Spacer()
                ProgressView(store.tr("正在读取隔离会话记录…", "Loading conversation…"))
                Spacer()
            } else {
                ScrollViewReader { proxy in
                    ScrollView {
                        LazyVStack(spacing: 12) {
                            if detail?.truncated == true {
                                Text(store.tr("仅加载最近 120 条消息以保证流畅阅读", "Showing most recent 120 messages"))
                                    .font(.caption2)
                                    .foregroundStyle(PeaceTheme.inkMuted)
                                    .padding(.top, 6)
                            }

                            ForEach(detail?.messages ?? []) { msg in
                                messageRow(msg)
                                    .id(msg.id)
                            }
                            Color.clear
                                .frame(height: 8)
                                .id("chat-bottom-anchor")
                        }
                        .padding(.horizontal, 14)
                        .padding(.vertical, 12)
                    }
                    .onAppear {
                        DispatchQueue.main.asyncAfter(deadline: .now() + 0.08) {
                            proxy.scrollTo("chat-bottom-anchor", anchor: .bottom)
                        }
                    }
                    .onChange(of: detail?.messages.last?.blocks.count) { _, _ in
                        withAnimation(.easeOut(duration: 0.16)) {
                            proxy.scrollTo("chat-bottom-anchor", anchor: .bottom)
                        }
                    }
                    .onChange(of: detail?.messages.last?.blocks.last?.text?.count) { _, _ in
                        proxy.scrollTo("chat-bottom-anchor", anchor: .bottom)
                    }
                }
            }

            composerPanel
        }
        .background(PeaceTheme.paper.ignoresSafeArea())
        .navigationTitle(detail?.summary.title ?? store.tr("Claude 对话", "Claude Chat"))
        .navigationBarTitleDisplayMode(.inline)
        .alert(
            store.tr("确认开启 Bypass 全放行权限？", "Enable Bypass Permissions?"),
            isPresented: $chatStore.showBypassWarningAlert
        ) {
            Button(store.tr("确认开启（跳过权限检查）", "Enable Bypass"), role: .destructive) {
                chatStore.confirmBypassPermission()
            }
            Button(store.tr("取消", "Cancel"), role: .cancel) {
                chatStore.cancelBypassPermission()
            }
        } message: {
            Text(store.tr(
                "开启 Bypass 模式后，本机 Claude CLI 将跳过所有文件改写与终端命令确认（--dangerously-skip-permissions）。所有操作仍被隔离在对应工作目录与静态住宅 IP 代理内。",
                "Claude CLI will execute file edits and shell commands without interactive prompts. Static-IP isolation remains enforced."
            ))
        }
    }

    private var sessionHeaderStrip: some View {
        HStack(spacing: 8) {
            if let sum = detail?.summary {
                Label(sum.projectName.isEmpty ? "workspace" : sum.projectName, systemImage: "folder.fill")
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                    .lineLimit(1)
                if let branch = sum.gitBranch, !branch.isEmpty {
                    Text(branch)
                        .font(.caption2.monospaced())
                        .padding(.horizontal, 6)
                        .padding(.vertical, 2)
                        .background(PeaceTheme.surfaceMuted, in: Capsule())
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }
            Spacer()
            if chatStore.isStreaming {
                HStack(spacing: 4) {
                    Circle().fill(PeaceTheme.emerald).frame(width: 6, height: 6)
                    Text(store.tr("实时流式输出中", "Streaming"))
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(PeaceTheme.emerald)
                }
            } else {
                Text(store.state.gate.open
                     ? store.tr("静态 IP 已放行", "Egress Safe")
                     : store.tr("门禁锁止", "Gate Locked"))
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(store.state.gate.open ? PeaceTheme.emerald : PeaceTheme.crimson)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 8)
        .background(PeaceTheme.surface)
        .overlay(Divider(), alignment: .bottom)
    }

    @ViewBuilder
    private func messageRow(_ msg: ChatMessage) -> some View {
        let isUser = (msg.role == "user")
        let isStreamingThis = chatStore.isStreaming && msg.id == detail?.messages.last?.id && !isUser

        if isUser {
            HStack {
                Spacer(minLength: 36)
                RichMessageContentView(
                    message: msg,
                    mode: store.mode,
                    isStreamingThis: false,
                    chatStore: chatStore,
                    lang: store.language
                )
                .padding(12)
                .background(PeaceTheme.navy)
                .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            }
        } else {
            VStack(alignment: .leading, spacing: 6) {
                HStack(spacing: 6) {
                    Image(systemName: "sparkles")
                        .font(.caption2.weight(.bold))
                        .foregroundStyle(PeaceTheme.vermilion)
                    Text("Claude")
                        .font(.caption.weight(.bold))
                        .foregroundStyle(PeaceTheme.ink)
                    if let m = msg.model, !m.isEmpty {
                        Text(m)
                            .font(.caption2.monospaced())
                            .foregroundStyle(PeaceTheme.inkMuted)
                            .lineLimit(1)
                    }
                    if let ef = msg.effort, !ef.isEmpty {
                        Text(ef)
                            .font(.caption2.monospaced())
                            .padding(.horizontal, 6)
                            .padding(.vertical, 1)
                            .background(PeaceTheme.surfaceMuted, in: Capsule())
                            .foregroundStyle(PeaceTheme.inkMuted)
                    }
                    Spacer()
                }
                RichMessageContentView(
                    message: msg,
                    mode: store.mode,
                    isStreamingThis: isStreamingThis,
                    chatStore: chatStore,
                    lang: store.language
                )
            }
            .padding(14)
            .background(PeaceTheme.surface)
            .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: 16, style: .continuous)
                    .stroke(isStreamingThis ? PeaceTheme.vermilion.opacity(0.45) : PeaceTheme.border, lineWidth: 1)
            )
        }
    }

    private var composerPanel: some View {
        VStack(spacing: 8) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    modelMenuPicker
                    effortMenuPicker
                    permissionMenuPicker
                }
                .padding(.horizontal, 14)
            }

            HStack(alignment: .bottom, spacing: 10) {
                TextField(
                    store.tr("输入指令或追问，将通过本机静态 IP 运行…", "Message Claude…"),
                    text: $draftInput,
                    axis: .vertical
                )
                .lineLimit(1...5)
                .font(.subheadline)
                .padding(.horizontal, 12)
                .padding(.vertical, 9)
                .background(PeaceTheme.surfaceMuted)
                .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                .disabled(chatStore.isStreaming)

                if chatStore.isStreaming {
                    Button {
                        Task { await chatStore.cancelStreaming(mode: store.mode) }
                    } label: {
                        Image(systemName: "stop.circle.fill")
                            .font(.system(size: 32))
                            .foregroundStyle(PeaceTheme.crimson)
                    }
                    .accessibilityLabel(store.tr("停止生成", "Stop"))
                } else {
                    Button {
                        let text = draftInput
                        draftInput = ""
                        chatStore.sendPrompt(mode: store.mode, prompt: text)
                    } label: {
                        Image(systemName: "arrow.up.circle.fill")
                            .font(.system(size: 32))
                            .foregroundStyle(
                                draftInput.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
                                ? PeaceTheme.inkMuted.opacity(0.5)
                                : PeaceTheme.vermilion
                            )
                    }
                    .disabled(draftInput.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                    .accessibilityLabel(store.tr("发送指令", "Send"))
                }
            }
            .padding(.horizontal, 14)
        }
        .padding(.top, 8)
        .padding(.bottom, 10)
        .background(PeaceTheme.surface)
        .overlay(Divider(), alignment: .top)
    }

    private var modelMenuPicker: some View {
        let modelOpts = chatStore.options?.models ?? [
            ChatModelOption(id: "default", label: "默认模型", desc: ""),
            ChatModelOption(id: "opus", label: "Opus", desc: ""),
            ChatModelOption(id: "sonnet", label: "Sonnet", desc: ""),
            ChatModelOption(id: "haiku", label: "Haiku", desc: "")
        ]
        let curLabel = modelOpts.first(where: { $0.id == chatStore.selectedModel })?.label ?? chatStore.selectedModel
        return Menu {
            ForEach(modelOpts) { opt in
                Button {
                    chatStore.selectedModel = opt.id
                } label: {
                    HStack {
                        Text(opt.label)
                        if chatStore.selectedModel == opt.id {
                            Image(systemName: "checkmark")
                        }
                    }
                }
            }
        } label: {
            controlChip(icon: "cpu", text: curLabel, danger: false)
        }
        .disabled(chatStore.isStreaming)
    }

    private var effortMenuPicker: some View {
        Menu {
            ForEach(ChatEffortLevel.allCases) { lvl in
                Button {
                    chatStore.selectedEffort = lvl
                } label: {
                    HStack {
                        Text(lvl.title(lang: store.language))
                        if chatStore.selectedEffort == lvl {
                            Image(systemName: "checkmark")
                        }
                    }
                }
            }
        } label: {
            controlChip(icon: "gauge.with.dots.needle.67percent", text: chatStore.selectedEffort.shortLabel, danger: false)
        }
        .disabled(chatStore.isStreaming)
    }

    private var permissionMenuPicker: some View {
        let perm = chatStore.selectedPermissionMode
        return Menu {
            ForEach(ChatPermissionMode.allCases) { p in
                Button {
                    chatStore.requestPermissionModeChange(p)
                } label: {
                    HStack {
                        Label(p.title(lang: store.language), systemImage: p.iconName())
                        if perm == p {
                            Image(systemName: "checkmark")
                        }
                    }
                }
            }
        } label: {
            controlChip(icon: perm.iconName(), text: perm.shortTag(lang: store.language), danger: perm.isDangerous)
        }
        .disabled(chatStore.isStreaming)
    }

    private func controlChip(icon: String, text: String, danger: Bool) -> some View {
        HStack(spacing: 4) {
            Image(systemName: icon)
                .font(.caption2)
            Text(text)
                .font(.caption.weight(.semibold))
            Image(systemName: "chevron.up.chevron.down")
                .font(.system(size: 9))
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 6)
        .background((danger ? PeaceTheme.crimson : PeaceTheme.surfaceMuted).opacity(danger ? 0.14 : 1.0))
        .foregroundStyle(danger ? PeaceTheme.crimson : PeaceTheme.ink)
        .clipShape(Capsule())
        .overlay(
            Capsule().stroke(danger ? PeaceTheme.crimson.opacity(0.45) : PeaceTheme.border, lineWidth: 1)
        )
    }
}
