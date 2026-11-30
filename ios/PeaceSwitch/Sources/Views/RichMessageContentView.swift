import AVKit
import Foundation
import SafariServices
import SwiftUI
import UIKit

// MARK: - Native Markdown Block Parser

enum MarkdownBlock: Equatable {
    case heading(level: Int, text: String)
    case codeBlock(language: String, code: String)
    case table(headers: [String], rows: [[String]])
    case blockquote(String)
    case bulletList([String])
    case orderedList([String])
    case divider
    case inlineImage(alt: String, url: String)
    case paragraph(String)
}

enum MarkdownBlockParser {
    static func parse(_ raw: String) -> [MarkdownBlock] {
        let normalized = raw.replacingOccurrences(of: "\r\n", with: "\n")
        let lines = normalized.components(separatedBy: "\n")
        var blocks: [MarkdownBlock] = []
        var i = 0

        func flushParagraph(_ buf: inout [String]) {
            let joined = buf.joined(separator: "\n").trimmingCharacters(in: .whitespacesAndNewlines)
            if !joined.isEmpty {
                blocks.append(.paragraph(joined))
            }
            buf.removeAll(keepingCapacity: true)
        }

        var paraBuf: [String] = []
        while i < lines.count {
            let line = lines[i]
            let trimmed = line.trimmingCharacters(in: .whitespaces)

            // 1. Fenced code block
            if trimmed.hasPrefix("```") {
                flushParagraph(&paraBuf)
                let lang = String(trimmed.dropFirst(3)).trimmingCharacters(in: .whitespaces)
                var codeLines: [String] = []
                i += 1
                while i < lines.count {
                    if lines[i].trimmingCharacters(in: .whitespaces).hasPrefix("```") {
                        i += 1
                        break
                    }
                    codeLines.append(lines[i])
                    i += 1
                }
                blocks.append(.codeBlock(language: lang, code: codeLines.joined(separator: "\n")))
                continue
            }

            // 2. Markdown table (header + separator |---|---|)
            if isTableRow(trimmed), i + 1 < lines.count, isTableSeparator(lines[i + 1]) {
                flushParagraph(&paraBuf)
                let headers = splitTableCells(trimmed)
                i += 2
                var rows: [[String]] = []
                while i < lines.count {
                    let rowTrim = lines[i].trimmingCharacters(in: .whitespaces)
                    if !isTableRow(rowTrim) { break }
                    var cells = splitTableCells(rowTrim)
                    if cells.count < headers.count {
                        cells.append(contentsOf: Array(repeating: "", count: headers.count - cells.count))
                    } else if cells.count > headers.count && !headers.isEmpty {
                        cells = Array(cells.prefix(headers.count))
                    }
                    rows.append(cells)
                    i += 1
                }
                blocks.append(.table(headers: headers, rows: rows))
                continue
            }

            // 3. Heading
            if let (lvl, text) = parseHeading(trimmed) {
                flushParagraph(&paraBuf)
                blocks.append(.heading(level: lvl, text: text))
                i += 1
                continue
            }

            // 4. Divider
            if trimmed == "---" || trimmed == "***" || trimmed == "___" {
                flushParagraph(&paraBuf)
                blocks.append(.divider)
                i += 1
                continue
            }

            // 5. Inline image ![alt](url)
            if let (alt, imgURL) = parseInlineImage(trimmed) {
                flushParagraph(&paraBuf)
                blocks.append(.inlineImage(alt: alt, url: imgURL))
                i += 1
                continue
            }

            // 6. Blockquote
            if trimmed.hasPrefix(">") {
                flushParagraph(&paraBuf)
                var qLines: [String] = []
                while i < lines.count {
                    let qt = lines[i].trimmingCharacters(in: .whitespaces)
                    if !qt.hasPrefix(">") { break }
                    var body = String(qt.dropFirst(1))
                    if body.hasPrefix(" ") { body = String(body.dropFirst(1)) }
                    qLines.append(body)
                    i += 1
                }
                blocks.append(.blockquote(qLines.joined(separator: "\n")))
                continue
            }

            // 7. Bullet list
            if isBulletLine(trimmed) {
                flushParagraph(&paraBuf)
                var items: [String] = []
                while i < lines.count {
                    let lt = lines[i].trimmingCharacters(in: .whitespaces)
                    guard isBulletLine(lt) else { break }
                    items.append(String(lt.dropFirst(2)).trimmingCharacters(in: .whitespaces))
                    i += 1
                }
                blocks.append(.bulletList(items))
                continue
            }

            // 8. Ordered list
            if let firstText = parseOrderedListItem(trimmed) {
                flushParagraph(&paraBuf)
                var items: [String] = [firstText]
                i += 1
                while i < lines.count {
                    let lt = lines[i].trimmingCharacters(in: .whitespaces)
                    guard let nextText = parseOrderedListItem(lt) else { break }
                    items.append(nextText)
                    i += 1
                }
                blocks.append(.orderedList(items))
                continue
            }

            // 9. Blank line / regular paragraph
            if trimmed.isEmpty {
                flushParagraph(&paraBuf)
            } else {
                paraBuf.append(line)
            }
            i += 1
        }
        flushParagraph(&paraBuf)
        return blocks
    }

    private static func parseHeading(_ line: String) -> (Int, String)? {
        for level in (1...4).reversed() {
            let prefix = String(repeating: "#", count: level) + " "
            if line.hasPrefix(prefix) {
                return (level, String(line.dropFirst(prefix.count)).trimmingCharacters(in: .whitespaces))
            }
        }
        return nil
    }

    private static func isBulletLine(_ line: String) -> Bool {
        line.hasPrefix("- ") || line.hasPrefix("* ") || line.hasPrefix("• ")
    }

    private static func parseOrderedListItem(_ line: String) -> String? {
        guard let dotRange = line.range(of: ". ") else { return nil }
        let prefix = line[..<dotRange.lowerBound]
        guard !prefix.isEmpty, prefix.allSatisfy(\.isNumber) else { return nil }
        return String(line[dotRange.upperBound...]).trimmingCharacters(in: .whitespaces)
    }

    private static func isTableRow(_ line: String) -> Bool {
        line.contains("|") && line.filter { $0 == "|" }.count >= 2
    }

    private static func isTableSeparator(_ rawLine: String) -> Bool {
        let t = rawLine.trimmingCharacters(in: .whitespaces)
        guard t.contains("|"), t.contains("-") else { return false }
        let cells = splitTableCells(t)
        guard !cells.isEmpty else { return false }
        return cells.allSatisfy { cell in
            let c = cell.trimmingCharacters(in: .whitespaces)
            return !c.isEmpty && c.allSatisfy { $0 == "-" || $0 == ":" }
        }
    }

    private static func splitTableCells(_ line: String) -> [String] {
        var s = line.trimmingCharacters(in: .whitespaces)
        if s.hasPrefix("|") { s.removeFirst() }
        if s.hasSuffix("|") { s.removeLast() }
        return s.components(separatedBy: "|").map { $0.trimmingCharacters(in: .whitespaces) }
    }

    private static func parseInlineImage(_ line: String) -> (String, String)? {
        guard line.hasPrefix("!["), line.hasSuffix(")"),
              let mid = line.range(of: "](") else { return nil }
        let alt = String(line[line.index(line.startIndex, offsetBy: 2)..<mid.lowerBound])
        let url = String(line[mid.upperBound..<line.index(before: line.endIndex)]).trimmingCharacters(in: .whitespaces)
        guard !url.isEmpty else { return nil }
        return (alt, url)
    }
}

// MARK: - Rich Message Renderer

struct RichMessageContentView: View {
    let message: ChatMessage
    let mode: ConnectionMode
    let isStreamingThis: Bool
    @ObservedObject var chatStore: ChatStore
    let lang: AppLanguage

    @State private var safariURL: URL?
    @State private var previewImage: UIImage?

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            ForEach(message.blocks) { block in
                blockView(block)
            }

            if let atts = message.attachments, !atts.isEmpty {
                VStack(alignment: .leading, spacing: 8) {
                    ForEach(atts) { att in
                        attachmentView(att)
                    }
                }
            }

            if isStreamingThis && message.blocks.isEmpty {
                HStack(spacing: 8) {
                    ProgressView().controlSize(.small)
                    Text(lang == .zh ? "Claude 正在思考与组织回复…" : "Claude is thinking…")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
                .padding(.vertical, 4)
            }
        }
        .sheet(item: Binding(
            get: { safariURL.map { IdentifiableURL(url: $0) } },
            set: { safariURL = $0?.url }
        )) { item in
            SafariSheetView(url: item.url)
                .ignoresSafeArea()
        }
        .sheet(item: Binding(
            get: { previewImage.map { IdentifiableImage(image: $0) } },
            set: { previewImage = $0?.image }
        )) { item in
            ZoomableImagePreviewSheet(image: item.image)
        }
    }

    @ViewBuilder
    private func blockView(_ block: ChatContentBlock) -> some View {
        switch block.type {
        case "thinking":
            if let thinking = block.thinking, !thinking.isEmpty {
                ThinkingBlockView(text: thinking, isActive: isStreamingThis, lang: lang)
            }
        case "tool_use":
            ToolUseBlockView(
                toolName: block.toolName ?? "Tool",
                toolInput: block.toolInput ?? "",
                isActive: isStreamingThis,
                lang: lang
            )
        case "tool_result":
            ToolResultBlockView(
                content: block.content ?? "",
                isError: block.isError ?? false,
                lang: lang
            )
        case "image":
            AuthenticatedMediaImageView(
                imageURL: block.imageURL,
                localPath: block.localPath,
                caption: nil,
                mode: mode,
                chatStore: chatStore,
                onTapImage: { img in previewImage = img }
            )
        case "text":
            if let text = block.text, !text.isEmpty {
                MarkdownRenderedView(
                    markdown: text,
                    textColor: message.role == "user" ? .white : PeaceTheme.ink,
                    isUserBubble: message.role == "user",
                    mode: mode,
                    chatStore: chatStore,
                    lang: lang,
                    onOpenURL: { url in safariURL = url },
                    onTapImage: { img in previewImage = img }
                )
            }
        default:
            if let text = block.text ?? block.content, !text.isEmpty {
                Text(text)
                    .font(.subheadline)
                    .foregroundStyle(message.role == "user" ? .white : PeaceTheme.ink)
            }
        }
    }

    @ViewBuilder
    private func attachmentView(_ att: ChatAttachment) -> some View {
        switch att.kind {
        case "image":
            AuthenticatedMediaImageView(
                imageURL: att.url,
                localPath: att.localPath,
                caption: att.title,
                mode: mode,
                chatStore: chatStore,
                onTapImage: { img in previewImage = img }
            )
        case "video":
            InlineVideoPlayerCard(
                title: att.title ?? (lang == .zh ? "视频预览" : "Video"),
                remoteURL: att.url,
                localPath: att.localPath,
                mode: mode,
                chatStore: chatStore
            )
        default:
            if let raw = att.url, let url = URL(string: raw) {
                WebLinkCardView(title: att.title ?? raw, url: url) {
                    safariURL = url
                }
            }
        }
    }
}

// MARK: - Markdown Block View

struct MarkdownRenderedView: View {
    let markdown: String
    let textColor: Color
    let isUserBubble: Bool
    let mode: ConnectionMode
    @ObservedObject var chatStore: ChatStore
    let lang: AppLanguage
    let onOpenURL: (URL) -> Void
    let onTapImage: (UIImage) -> Void

    private var blocks: [MarkdownBlock] {
        MarkdownBlockParser.parse(markdown)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { _, block in
                renderBlock(block)
            }
        }
        .environment(\.openURL, OpenURLAction { url in
            if url.scheme == "http" || url.scheme == "https" {
                onOpenURL(url)
                return .handled
            }
            return .systemAction
        })
    }

    @ViewBuilder
    private func renderBlock(_ block: MarkdownBlock) -> some View {
        switch block {
        case .heading(let level, let text):
            inlineMarkdownText(text)
                .font(headingFont(level))
                .foregroundStyle(textColor)
                .padding(.top, level == 1 ? 4 : 2)

        case .codeBlock(let language, let code):
            CodeBlockCardView(language: language, code: code, lang: lang)

        case .table(let headers, let rows):
            MarkdownTableCardView(headers: headers, rows: rows)

        case .blockquote(let text):
            HStack(alignment: .top, spacing: 8) {
                RoundedRectangle(cornerRadius: 2)
                    .fill(isUserBubble ? .white.opacity(0.6) : PeaceTheme.vermilion)
                    .frame(width: 3)
                inlineMarkdownText(text)
                    .font(.subheadline)
                    .foregroundStyle(isUserBubble ? .white.opacity(0.92) : PeaceTheme.inkMuted)
            }
            .padding(.vertical, 2)

        case .bulletList(let items):
            VStack(alignment: .leading, spacing: 4) {
                ForEach(Array(items.enumerated()), id: \.offset) { _, item in
                    HStack(alignment: .top, spacing: 6) {
                        Text("•")
                            .font(.subheadline.weight(.bold))
                            .foregroundStyle(isUserBubble ? .white.opacity(0.85) : PeaceTheme.vermilion)
                        inlineMarkdownText(item)
                            .font(.subheadline)
                            .foregroundStyle(textColor)
                    }
                }
            }

        case .orderedList(let items):
            VStack(alignment: .leading, spacing: 4) {
                ForEach(Array(items.enumerated()), id: \.offset) { idx, item in
                    HStack(alignment: .top, spacing: 6) {
                        Text("\(idx + 1).")
                            .font(.caption.monospacedDigit().weight(.semibold))
                            .foregroundStyle(isUserBubble ? .white.opacity(0.85) : PeaceTheme.vermilion)
                            .padding(.top, 2)
                        inlineMarkdownText(item)
                            .font(.subheadline)
                            .foregroundStyle(textColor)
                    }
                }
            }

        case .divider:
            Divider().padding(.vertical, 2)

        case .inlineImage(let alt, let url):
            let isLocal = url.hasPrefix("/") || url.hasPrefix("file://")
            AuthenticatedMediaImageView(
                imageURL: isLocal ? nil : url,
                localPath: isLocal ? url.replacingOccurrences(of: "file://", with: "") : nil,
                caption: alt.isEmpty ? nil : alt,
                mode: mode,
                chatStore: chatStore,
                onTapImage: onTapImage
            )

        case .paragraph(let text):
            inlineMarkdownText(text)
                .font(.subheadline)
                .foregroundStyle(textColor)
                .textSelection(.enabled)
        }
    }

    private func headingFont(_ level: Int) -> Font {
        switch level {
        case 1: return .headline.weight(.bold)
        case 2: return .subheadline.weight(.bold)
        default: return .subheadline.weight(.semibold)
        }
    }

    private func inlineMarkdownText(_ source: String) -> Text {
        if let attr = try? AttributedString(
            markdown: source,
            options: AttributedString.MarkdownParsingOptions(
                interpretedSyntax: .inlineOnlyPreservingWhitespace,
                failurePolicy: .returnPartiallyParsedIfPossible
            )
        ) {
            return Text(attr)
        }
        return Text(source)
    }
}

// MARK: - Sub-Components (Code, Table, Thinking, Tools, Media, Web)

private struct CodeBlockCardView: View {
    let language: String
    let code: String
    let lang: AppLanguage
    @State private var copied = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text(language.isEmpty ? "code" : language)
                    .font(.caption2.monospaced().weight(.semibold))
                    .foregroundStyle(PeaceTheme.inkMuted)
                Spacer()
                Button {
                    UIPasteboard.general.string = code
                    copied = true
                    Task {
                        try? await Task.sleep(nanoseconds: 1_500_000_000)
                        copied = false
                    }
                } label: {
                    HStack(spacing: 4) {
                        Image(systemName: copied ? "checkmark" : "doc.on.doc")
                        Text(copied ? (lang == .zh ? "已复制" : "Copied") : (lang == .zh ? "复制" : "Copy"))
                    }
                    .font(.caption2.weight(.medium))
                    .foregroundStyle(copied ? PeaceTheme.emerald : PeaceTheme.inkMuted)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 6)
            .background(PeaceTheme.surfaceMuted)

            ScrollView(.horizontal, showsIndicators: true) {
                Text(code)
                    .font(.system(.caption, design: .monospaced))
                    .foregroundStyle(PeaceTheme.ink)
                    .textSelection(.enabled)
                    .padding(10)
            }
        }
        .background(PeaceTheme.paper)
        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 10, style: .continuous)
                .stroke(PeaceTheme.border, lineWidth: 1)
        )
    }
}

private struct MarkdownTableCardView: View {
    let headers: [String]
    let rows: [[String]]

    var body: some View {
        ScrollView(.horizontal, showsIndicators: true) {
            VStack(alignment: .leading, spacing: 0) {
                HStack(spacing: 0) {
                    ForEach(Array(headers.enumerated()), id: \.offset) { idx, h in
                        Text(h)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(PeaceTheme.ink)
                            .frame(minWidth: 96, alignment: .leading)
                            .padding(.horizontal, 10)
                            .padding(.vertical, 7)
                        if idx < headers.count - 1 {
                            Divider()
                        }
                    }
                }
                .background(PeaceTheme.surfaceMuted)

                ForEach(Array(rows.enumerated()), id: \.offset) { rIdx, row in
                    Divider()
                    HStack(spacing: 0) {
                        ForEach(Array(row.enumerated()), id: \.offset) { cIdx, cell in
                            Text(cell)
                                .font(.caption)
                                .foregroundStyle(PeaceTheme.ink)
                                .frame(minWidth: 96, alignment: .leading)
                                .padding(.horizontal, 10)
                                .padding(.vertical, 6)
                            if cIdx < row.count - 1 {
                                Divider()
                            }
                        }
                    }
                    .background(rIdx % 2 == 0 ? PeaceTheme.surface : PeaceTheme.paper)
                }
            }
        }
        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 10, style: .continuous)
                .stroke(PeaceTheme.border, lineWidth: 1)
        )
    }
}

private struct ThinkingBlockView: View {
    let text: String
    let isActive: Bool
    let lang: AppLanguage
    @State private var expanded = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Button {
                withAnimation(.easeInOut(duration: 0.18)) {
                    expanded.toggle()
                }
            } label: {
                HStack(spacing: 6) {
                    Image(systemName: "brain.head.profile")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.vermilion)
                    Text(lang == .zh ? "思考过程（\(text.count) 字）" : "Thinking (\(text.count) chars)")
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(PeaceTheme.inkMuted)
                    if isActive {
                        ProgressView().controlSize(.mini)
                    }
                    Spacer()
                    Image(systemName: expanded ? "chevron.up" : "chevron.down")
                        .font(.caption2)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }
            .buttonStyle(.plain)

            if expanded {
                Text(text)
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.inkMuted)
                    .textSelection(.enabled)
            }
        }
        .padding(10)
        .background(PeaceTheme.surfaceMuted.opacity(0.75))
        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
    }
}

private struct ToolUseBlockView: View {
    let toolName: String
    let toolInput: String
    let isActive: Bool
    let lang: AppLanguage
    @State private var expanded = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Button {
                withAnimation(.easeInOut(duration: 0.18)) {
                    expanded.toggle()
                }
            } label: {
                HStack(spacing: 6) {
                    Image(systemName: "wrench.and.screwdriver.fill")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.navy)
                    Text(lang == .zh ? "调用工具：\(toolName)" : "Tool: \(toolName)")
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(PeaceTheme.ink)
                    if isActive && toolInput.isEmpty {
                        ProgressView().controlSize(.mini)
                    }
                    Spacer()
                    if !toolInput.isEmpty {
                        Image(systemName: expanded ? "chevron.up" : "chevron.down")
                            .font(.caption2)
                            .foregroundStyle(PeaceTheme.inkMuted)
                    }
                }
            }
            .buttonStyle(.plain)

            if expanded && !toolInput.isEmpty {
                ScrollView(.horizontal, showsIndicators: true) {
                    Text(toolInput)
                        .font(.system(.caption2, design: .monospaced))
                        .foregroundStyle(PeaceTheme.inkMuted)
                        .textSelection(.enabled)
                }
            }
        }
        .padding(10)
        .background(PeaceTheme.navy.opacity(0.08))
        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
    }
}

private struct ToolResultBlockView: View {
    let content: String
    let isError: Bool
    let lang: AppLanguage
    @State private var expanded = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Button {
                withAnimation(.easeInOut(duration: 0.18)) {
                    expanded.toggle()
                }
            } label: {
                HStack(spacing: 6) {
                    Image(systemName: isError ? "xmark.octagon.fill" : "checkmark.circle.fill")
                        .font(.caption)
                        .foregroundStyle(isError ? PeaceTheme.crimson : PeaceTheme.emerald)
                    Text(isError
                         ? (lang == .zh ? "工具返回错误" : "Tool Error")
                         : (lang == .zh ? "工具执行输出" : "Tool Output"))
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(isError ? PeaceTheme.crimson : PeaceTheme.inkMuted)
                    Spacer()
                    Image(systemName: expanded ? "chevron.up" : "chevron.down")
                        .font(.caption2)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
            }
            .buttonStyle(.plain)

            if expanded {
                ScrollView(.horizontal, showsIndicators: true) {
                    Text(content)
                        .font(.system(.caption2, design: .monospaced))
                        .foregroundStyle(isError ? PeaceTheme.crimson : PeaceTheme.inkMuted)
                        .textSelection(.enabled)
                }
            }
        }
        .padding(10)
        .background((isError ? PeaceTheme.crimson : PeaceTheme.emerald).opacity(0.08))
        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
    }
}

private struct WebLinkCardView: View {
    let title: String
    let url: URL
    let onTap: () -> Void

    var body: some View {
        Button(action: onTap) {
            HStack(spacing: 10) {
                ZStack {
                    RoundedRectangle(cornerRadius: 8, style: .continuous)
                        .fill(PeaceTheme.navy.opacity(0.12))
                        .frame(width: 34, height: 34)
                    Image(systemName: "safari.fill")
                        .font(.subheadline)
                        .foregroundStyle(PeaceTheme.navy)
                }
                VStack(alignment: .leading, spacing: 2) {
                    Text(title)
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(PeaceTheme.ink)
                        .lineLimit(1)
                    Text(url.absoluteString)
                        .font(.caption2)
                        .foregroundStyle(PeaceTheme.inkMuted)
                        .lineLimit(1)
                }
                Spacer()
                Image(systemName: "arrow.up.right.square")
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.vermilion)
            }
            .padding(10)
            .background(PeaceTheme.paper)
            .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: 12, style: .continuous)
                    .stroke(PeaceTheme.border, lineWidth: 1)
            )
        }
        .buttonStyle(.plain)
    }
}

struct AuthenticatedMediaImageView: View {
    let imageURL: String?
    let localPath: String?
    let caption: String?
    let mode: ConnectionMode
    @ObservedObject var chatStore: ChatStore
    let onTapImage: (UIImage) -> Void

    @State private var loadedImage: UIImage?
    @State private var failed = false

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let img = loadedImage {
                Button {
                    onTapImage(img)
                } label: {
                    Image(uiImage: img)
                        .resizable()
                        .scaledToFit()
                        .frame(maxWidth: .infinity, maxHeight: 240)
                        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                        .overlay(
                            RoundedRectangle(cornerRadius: 12, style: .continuous)
                                .stroke(PeaceTheme.border, lineWidth: 1)
                        )
                }
                .buttonStyle(.plain)
            } else if failed {
                HStack(spacing: 6) {
                    Image(systemName: "photo.badge.exclamationmark")
                    Text(caption ?? localPath ?? imageURL ?? "图片加载失败")
                        .font(.caption)
                        .lineLimit(1)
                }
                .foregroundStyle(PeaceTheme.inkMuted)
                .padding(10)
                .background(PeaceTheme.paper)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
            } else {
                HStack(spacing: 8) {
                    ProgressView().controlSize(.small)
                    Text(caption ?? "正在加载图片…")
                        .font(.caption)
                        .foregroundStyle(PeaceTheme.inkMuted)
                }
                .padding(12)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(PeaceTheme.paper)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
            }

            if let cap = caption, !cap.isEmpty, loadedImage != nil {
                Text(cap)
                    .font(.caption2)
                    .foregroundStyle(PeaceTheme.inkMuted)
            }
        }
        .task(id: (imageURL ?? "") + "|" + (localPath ?? "")) {
            await loadImage()
        }
    }

    private func loadImage() async {
        if let rawURL = imageURL, !rawURL.isEmpty {
            if rawURL.hasPrefix("data:image/"),
               let comma = rawURL.firstIndex(of: ",") {
                let b64 = String(rawURL[rawURL.index(after: comma)...])
                if let data = Data(base64Encoded: b64, options: .ignoreUnknownCharacters),
                   let img = UIImage(data: data) {
                    loadedImage = img
                    return
                }
            }
            if let url = URL(string: rawURL),
               (url.scheme == "http" || url.scheme == "https"),
               let (data, _) = try? await URLSession.shared.data(from: url),
               let img = UIImage(data: data) {
                loadedImage = img
                return
            }
            failed = true
            return
        }

        if let lp = localPath, !lp.isEmpty {
            if let data = try? await chatStore.fetchAuthenticatedMediaData(mode: mode, localPath: lp),
               let img = UIImage(data: data) {
                loadedImage = img
                return
            }
            failed = true
            return
        }
        failed = true
    }
}

private struct InlineVideoPlayerCard: View {
    let title: String
    let remoteURL: String?
    let localPath: String?
    let mode: ConnectionMode
    @ObservedObject var chatStore: ChatStore

    @State private var player: AVPlayer?

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 6) {
                Image(systemName: "film")
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.vermilion)
                Text(title)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(PeaceTheme.ink)
                    .lineLimit(1)
            }
            if let p = player {
                VideoPlayer(player: p)
                    .frame(height: 190)
                    .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            } else {
                Text("无法构造视频播放地址")
                    .font(.caption)
                    .foregroundStyle(PeaceTheme.inkMuted)
                    .padding(10)
            }
        }
        .padding(10)
        .background(PeaceTheme.paper)
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .stroke(PeaceTheme.border, lineWidth: 1)
        )
        .onAppear {
            guard player == nil else { return }
            if let r = remoteURL, let url = URL(string: r) {
                player = AVPlayer(url: url)
            } else if let lp = localPath,
                      let asset = chatStore.makeAuthenticatedVideoAsset(mode: mode, localPath: lp) {
                player = AVPlayer(playerItem: AVPlayerItem(asset: asset))
            }
        }
        .onDisappear {
            player?.pause()
        }
    }
}

private struct SafariSheetView: UIViewControllerRepresentable {
    let url: URL
    func makeUIViewController(context: Context) -> SFSafariViewController {
        SFSafariViewController(url: url)
    }
    func updateUIViewController(_ uiViewController: SFSafariViewController, context: Context) {}
}

private struct ZoomableImagePreviewSheet: View {
    let image: UIImage
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            ZStack {
                Color.black.ignoresSafeArea()
                Image(uiImage: image)
                    .resizable()
                    .scaledToFit()
                    .padding()
            }
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("关闭") { dismiss() }
                        .foregroundStyle(.white)
                }
            }
        }
    }
}

private struct IdentifiableURL: Identifiable {
    let id = UUID()
    let url: URL
}

private struct IdentifiableImage: Identifiable {
    let id = UUID()
    let image: UIImage
}
