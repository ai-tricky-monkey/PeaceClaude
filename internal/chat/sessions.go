package chat

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
)

var (
	sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)
	xmlTagRe    = regexp.MustCompile(`<[^>]+>`)
)

type SessionSummary struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Preview      string    `json:"preview"`
	CWD          string    `json:"cwd"`
	ProjectName  string    `json:"project_name"`
	GitBranch    string    `json:"git_branch,omitempty"`
	Model        string    `json:"model,omitempty"`
	Effort       string    `json:"effort,omitempty"`
	MessageCount int       `json:"message_count"`
	UpdatedAt    time.Time `json:"updated_at"`
	CreatedAt    time.Time `json:"created_at"`
	Running      bool      `json:"running"`
	Profile      string    `json:"profile"`
}

type WorkspaceOption struct {
	Path         string    `json:"path"`
	Name         string    `json:"name"`
	SessionCount int       `json:"session_count"`
	LastUsedAt   time.Time `json:"last_used_at,omitempty"`
	IsDefault    bool      `json:"is_default,omitempty"`
}

type ChatContentBlock struct {
	Type      string `json:"type"` // text | thinking | tool_use | tool_result | image
	Text      string `json:"text,omitempty"`
	Thinking  string `json:"thinking,omitempty"`
	ToolID    string `json:"tool_id,omitempty"`
	ToolName  string `json:"tool_name,omitempty"`
	ToolInput string `json:"tool_input,omitempty"`
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	ImageURL  string `json:"image_url,omitempty"`
	LocalPath string `json:"local_path,omitempty"`
}

type ChatAttachment struct {
	Kind      string `json:"kind"` // web | image | video
	Title     string `json:"title,omitempty"`
	URL       string `json:"url,omitempty"`
	LocalPath string `json:"local_path,omitempty"`
	MimeType  string `json:"mime_type,omitempty"`
}

type ChatMessage struct {
	ID          string             `json:"id"`
	Role        string             `json:"role"` // user | assistant
	Timestamp   string             `json:"timestamp,omitempty"`
	Model       string             `json:"model,omitempty"`
	Effort      string             `json:"effort,omitempty"`
	Blocks      []ChatContentBlock `json:"blocks"`
	Attachments []ChatAttachment   `json:"attachments,omitempty"`
}

type SessionDetail struct {
	Summary   SessionSummary `json:"summary"`
	Messages  []ChatMessage  `json:"messages"`
	Truncated bool           `json:"truncated,omitempty"`
}

type cachedSummary struct {
	modUnixNano int64
	size        int64
	summary     SessionSummary
}

var (
	summaryCacheMu sync.RWMutex
	summaryCache   = map[string]cachedSummary{}
)

func ValidateSessionID(id string) bool {
	return sessionIDRe.MatchString(strings.TrimSpace(id))
}

func DefaultMobileWorkspace() string {
	dir := filepath.Join(config.BaseDir(), "mobile-chat")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func cleanDisplaySnippet(raw string, maxRunes int) string {
	s := xmlTagRe.ReplaceAllString(raw, " ")
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	if s == "" {
		return ""
	}
	runes := []rune(s)
	if maxRunes > 0 && len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "…"
	}
	return s
}

func truncateText(s string, maxRunes int) string {
	runes := []rune(s)
	if maxRunes > 0 && len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "\n…（内容过长已截断）"
	}
	return s
}

func loadActiveSessionIDs(configDir string) map[string]bool {
	out := map[string]bool{}
	files, err := filepath.Glob(filepath.Join(configDir, "sessions", "*.json"))
	if err != nil {
		return out
	}
	for _, f := range files {
		raw, rerr := os.ReadFile(f)
		if rerr != nil {
			continue
		}
		var meta struct {
			SessionID string `json:"sessionId"`
			Status    string `json:"status"`
		}
		if json.Unmarshal(raw, &meta) == nil && meta.SessionID != "" {
			st := strings.ToLower(strings.TrimSpace(meta.Status))
			if st == "" || st == "active" || st == "running" || st == "busy" {
				out[meta.SessionID] = true
			}
		}
	}
	return out
}

func readJSONLLines(path string, maxBytes int64, handle func(line []byte)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	reader := bufio.NewReaderSize(f, 64*1024)
	var readTotal int64
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			readTotal += int64(len(line))
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 && len(trimmed) <= 8*1024*1024 {
				handle(trimmed)
			}
		}
		if maxBytes > 0 && readTotal >= maxBytes {
			break
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
	}
	return nil
}

func parseSummaryFromFile(path, profileName string, info os.FileInfo) (SessionSummary, error) {
	absPath, _ := filepath.Abs(path)
	if absPath == "" {
		absPath = path
	}
	modNano := info.ModTime().UnixNano()
	size := info.Size()

	summaryCacheMu.RLock()
	if cached, ok := summaryCache[absPath]; ok && cached.modUnixNano == modNano && cached.size == size {
		summaryCacheMu.RUnlock()
		cp := cached.summary
		cp.Profile = profileName
		return cp, nil
	}
	summaryCacheMu.RUnlock()

	sessionID := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	sum := SessionSummary{
		ID:        sessionID,
		UpdatedAt: info.ModTime().UTC(),
		CreatedAt: info.ModTime().UTC(),
		Profile:   profileName,
	}

	var customTitle, firstUserText, lastPromptText, lastVisibleText string
	var createdSet bool

	err := readJSONLLines(path, 0, func(line []byte) {
		var rec rawJSONLRecord
		if json.Unmarshal(line, &rec) != nil {
			return
		}
		if rec.SessionID != "" && ValidateSessionID(rec.SessionID) {
			sum.ID = rec.SessionID
		}
		if rec.CWD != "" {
			sum.CWD = rec.CWD
		}
		if rec.GitBranch != "" {
			sum.GitBranch = rec.GitBranch
		}
		if rec.RequestedModel != "" {
			sum.Model = rec.RequestedModel
		}
		if rec.Effort != "" {
			sum.Effort = rec.Effort
		}
		if ts, ok := parseTimestamp(rec.Timestamp); ok {
			if !createdSet || ts.Before(sum.CreatedAt) {
				sum.CreatedAt = ts
				createdSet = true
			}
			if ts.After(sum.UpdatedAt) {
				sum.UpdatedAt = ts
			}
		}

		switch rec.Type {
		case "custom-title":
			if strings.TrimSpace(rec.CustomTitle) != "" {
				customTitle = strings.TrimSpace(rec.CustomTitle)
			}
		case "last-prompt":
			if strings.TrimSpace(rec.LastPrompt) != "" {
				lastPromptText = strings.TrimSpace(rec.LastPrompt)
			}
		case "user", "assistant":
			if rec.IsSidechain || rec.IsMeta {
				return
			}
			sum.MessageCount++
			if rec.Type == "assistant" && rec.Message.Model != "" {
				sum.Model = rec.Message.Model
			}
			txt := extractPlainTextFromRawMessage(rec.Type, rec.Message.Content)
			clean := cleanDisplaySnippet(txt, 140)
			if clean != "" {
				if rec.Type == "user" && firstUserText == "" {
					firstUserText = cleanDisplaySnippet(txt, 56)
				}
				lastVisibleText = clean
			}
		}
	})
	if err != nil {
		return SessionSummary{}, err
	}

	if sum.CWD != "" {
		sum.ProjectName = filepath.Base(filepath.Clean(sum.CWD))
	} else {
		sum.ProjectName = filepath.Base(filepath.Dir(path))
	}

	switch {
	case customTitle != "":
		sum.Title = customTitle
	case firstUserText != "":
		sum.Title = firstUserText
	case lastPromptText != "":
		sum.Title = cleanDisplaySnippet(lastPromptText, 56)
	default:
		sum.Title = "Claude 会话 " + shortPrefix(sum.ID, 8)
	}

	switch {
	case lastVisibleText != "":
		sum.Preview = lastVisibleText
	case lastPromptText != "":
		sum.Preview = cleanDisplaySnippet(lastPromptText, 120)
	default:
		sum.Preview = sum.ProjectName
	}

	summaryCacheMu.Lock()
	summaryCache[absPath] = cachedSummary{modUnixNano: modNano, size: size, summary: sum}
	summaryCacheMu.Unlock()
	return sum, nil
}

func shortPrefix(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

type rawJSONLRecord struct {
	Type           string `json:"type"`
	SessionID      string `json:"sessionId"`
	UUID           string `json:"uuid"`
	CWD            string `json:"cwd"`
	GitBranch      string `json:"gitBranch"`
	Timestamp      string `json:"timestamp"`
	IsSidechain    bool   `json:"isSidechain"`
	IsMeta         bool   `json:"isMeta"`
	CustomTitle    string `json:"customTitle"`
	LastPrompt     string `json:"lastPrompt"`
	RequestedModel string `json:"requestedModel"`
	Effort         string `json:"effort"`
	PerTurnEffort  string `json:"perTurnEffort"`
	Message        struct {
		ID      string          `json:"id"`
		Role    string          `json:"role"`
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

func parseTimestamp(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	if ts, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return ts.UTC(), true
	}
	if ts, err := time.Parse(time.RFC3339, s); err == nil {
		return ts.UTC(), true
	}
	return time.Time{}, false
}

func extractPlainTextFromRawMessage(_ string, rawContent json.RawMessage) string {
	trimmed := bytes.TrimSpace(rawContent)
	if len(trimmed) == 0 {
		return ""
	}
	if trimmed[0] == '"' {
		var s string
		if json.Unmarshal(trimmed, &s) == nil {
			return s
		}
		return ""
	}
	if trimmed[0] == '[' {
		var blocks []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(trimmed, &blocks) == nil {
			var parts []string
			for _, b := range blocks {
				if b.Type == "text" && strings.TrimSpace(b.Text) != "" {
					parts = append(parts, strings.TrimSpace(b.Text))
				}
			}
			return strings.Join(parts, "\n")
		}
	}
	return ""
}

// ListSessions scans <configDir>/projects/*/*.jsonl and returns filtered session summaries plus workspace choices.
func ListSessions(configDir, profileName, query, cwdFilter string, limit int) ([]SessionSummary, []WorkspaceOption, error) {
	if limit <= 0 {
		limit = 40
	}
	if limit > 120 {
		limit = 120
	}
	if strings.TrimSpace(configDir) == "" {
		return nil, nil, errors.New("CLAUDE_CONFIG_DIR 为空")
	}

	activeIDs := loadActiveSessionIDs(configDir)
	pattern := filepath.Join(configDir, "projects", "*", "*.jsonl")
	files, _ := filepath.Glob(pattern)

	type fileEntry struct {
		path string
		info os.FileInfo
	}
	var entries []fileEntry
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil || info.IsDir() || info.Size() == 0 {
			continue
		}
		entries = append(entries, fileEntry{path: f, info: info})
	}
	// Newest modified first.
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].info.ModTime().After(entries[j].info.ModTime())
	})

	var allSummaries []SessionSummary
	wsMap := map[string]*WorkspaceOption{}

	for _, e := range entries {
		sum, err := parseSummaryFromFile(e.path, profileName, e.info)
		if err != nil || sum.MessageCount == 0 {
			continue
		}
		sum.Running = activeIDs[sum.ID]
		allSummaries = append(allSummaries, sum)

		if sum.CWD != "" {
			cleanCWD := filepath.Clean(sum.CWD)
			ws, exists := wsMap[cleanCWD]
			if !exists {
				ws = &WorkspaceOption{
					Path: cleanCWD,
					Name: filepath.Base(cleanCWD),
				}
				wsMap[cleanCWD] = ws
			}
			ws.SessionCount++
			if sum.UpdatedAt.After(ws.LastUsedAt) {
				ws.LastUsedAt = sum.UpdatedAt
			}
		}
	}

	sort.Slice(allSummaries, func(i, j int) bool {
		if allSummaries[i].Running != allSummaries[j].Running {
			return allSummaries[i].Running
		}
		return allSummaries[i].UpdatedAt.After(allSummaries[j].UpdatedAt)
	})

	defaultWS := filepath.Clean(DefaultMobileWorkspace())
	if ws, ok := wsMap[defaultWS]; ok {
		ws.IsDefault = true
	} else {
		wsMap[defaultWS] = &WorkspaceOption{
			Path:      defaultWS,
			Name:      "随手对话沙盒 (mobile-chat)",
			IsDefault: true,
		}
	}

	var workspaces []WorkspaceOption
	for _, ws := range wsMap {
		workspaces = append(workspaces, *ws)
	}
	sort.Slice(workspaces, func(i, j int) bool {
		if workspaces[i].LastUsedAt.IsZero() != workspaces[j].LastUsedAt.IsZero() {
			return !workspaces[i].LastUsedAt.IsZero()
		}
		if !workspaces[i].LastUsedAt.Equal(workspaces[j].LastUsedAt) {
			return workspaces[i].LastUsedAt.After(workspaces[j].LastUsedAt)
		}
		return workspaces[i].Name < workspaces[j].Name
	})
	if len(workspaces) > 30 {
		workspaces = workspaces[:30]
	}

	q := strings.ToLower(strings.TrimSpace(query))
	cFilter := ""
	if strings.TrimSpace(cwdFilter) != "" {
		cFilter = filepath.Clean(cwdFilter)
	}

	var filtered []SessionSummary
	for _, s := range allSummaries {
		if cFilter != "" && filepath.Clean(s.CWD) != cFilter {
			continue
		}
		if q != "" {
			hay := strings.ToLower(s.Title + "\n" + s.Preview + "\n" + s.ProjectName + "\n" + s.CWD + "\n" + s.GitBranch)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, s)
		if len(filtered) >= limit {
			break
		}
	}
	if filtered == nil {
		filtered = []SessionSummary{}
	}
	return filtered, workspaces, nil
}

func findSessionJSONLPath(configDir, sessionID string) (string, os.FileInfo, error) {
	if !ValidateSessionID(sessionID) {
		return "", nil, errors.New("非法的 session_id 格式")
	}
	pattern := filepath.Join(configDir, "projects", "*", sessionID+".jsonl")
	matches, _ := filepath.Glob(pattern)
	for _, m := range matches {
		if info, err := os.Stat(m); err == nil && !info.IsDir() {
			return m, info, nil
		}
	}
	return "", nil, fmt.Errorf("未找到会话 %s", sessionID)
}

// GetSessionDetail parses full structured turns, thinking blocks, tool calls, and media attachments for a session.
func GetSessionDetail(configDir, profileName, sessionID string, maxMessages int) (*SessionDetail, error) {
	if maxMessages <= 0 {
		maxMessages = 120
	}
	path, info, err := findSessionJSONLPath(configDir, sessionID)
	if err != nil {
		return nil, err
	}
	summary, err := parseSummaryFromFile(path, profileName, info)
	if err != nil {
		return nil, err
	}
	activeIDs := loadActiveSessionIDs(configDir)
	summary.Running = activeIDs[summary.ID]

	var extraRoots []string
	if summary.CWD != "" {
		extraRoots = append(extraRoots, summary.CWD)
	}
	extraRoots = append(extraRoots, DefaultMobileWorkspace())

	var messages []ChatMessage
	err = readJSONLLines(path, 0, func(line []byte) {
		var rec rawJSONLRecord
		if json.Unmarshal(line, &rec) != nil {
			return
		}
		if (rec.Type != "user" && rec.Type != "assistant") || rec.IsSidechain || rec.IsMeta {
			return
		}
		blocks, textFragments := parseContentBlocks(rec.Message.Content)
		if len(blocks) == 0 {
			return
		}
		msgID := rec.UUID
		if msgID == "" {
			msgID = rec.Message.ID
		}
		if msgID == "" {
			msgID = fmt.Sprintf("msg-%d", len(messages)+1)
		}
		effort := rec.Effort
		if effort == "" {
			effort = rec.PerTurnEffort
		}
		atts := ExtractAttachments(textFragments, extraRoots)
		messages = append(messages, ChatMessage{
			ID:          msgID,
			Role:        rec.Type,
			Timestamp:   rec.Timestamp,
			Model:       rec.Message.Model,
			Effort:      effort,
			Blocks:      blocks,
			Attachments: atts,
		})
	})
	if err != nil {
		return nil, err
	}

	truncated := false
	if len(messages) > maxMessages {
		messages = messages[len(messages)-maxMessages:]
		truncated = true
	}
	if messages == nil {
		messages = []ChatMessage{}
	}
	return &SessionDetail{
		Summary:   summary,
		Messages:  messages,
		Truncated: truncated,
	}, nil
}

func parseContentBlocks(raw json.RawMessage) ([]ChatContentBlock, []string) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if trimmed[0] == '"' {
		var s string
		if json.Unmarshal(trimmed, &s) == nil && strings.TrimSpace(s) != "" {
			return []ChatContentBlock{{Type: "text", Text: s}}, []string{s}
		}
		return nil, nil
	}
	if trimmed[0] != '[' {
		return nil, nil
	}

	var arr []json.RawMessage
	if json.Unmarshal(trimmed, &arr) != nil {
		return nil, nil
	}
	var blocks []ChatContentBlock
	var texts []string

	for _, item := range arr {
		var head struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(item, &head) != nil {
			continue
		}
		switch head.Type {
		case "text":
			var b struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(item, &b) == nil && strings.TrimSpace(b.Text) != "" {
				blocks = append(blocks, ChatContentBlock{Type: "text", Text: b.Text})
				texts = append(texts, b.Text)
			}
		case "thinking":
			var b struct {
				Thinking string `json:"thinking"`
			}
			if json.Unmarshal(item, &b) == nil && strings.TrimSpace(b.Thinking) != "" {
				blocks = append(blocks, ChatContentBlock{Type: "thinking", Thinking: truncateText(b.Thinking, 6000)})
			}
		case "tool_use":
			var b struct {
				ID    string          `json:"id"`
				Name  string          `json:"name"`
				Input json.RawMessage `json:"input"`
			}
			if json.Unmarshal(item, &b) == nil {
				inputStr := formatPrettyJSON(b.Input, 3000)
				blocks = append(blocks, ChatContentBlock{
					Type:      "tool_use",
					ToolID:    b.ID,
					ToolName:  b.Name,
					ToolInput: inputStr,
				})
				if inputStr != "" {
					texts = append(texts, inputStr)
				}
			}
		case "tool_result":
			var b struct {
				ToolUseID string          `json:"tool_use_id"`
				Content   json.RawMessage `json:"content"`
				IsError   bool            `json:"is_error"`
			}
			if json.Unmarshal(item, &b) == nil {
				txt := flattenToolResultContent(b.Content)
				if txt == "" && !b.IsError {
					txt = "（空输出）"
				}
				blocks = append(blocks, ChatContentBlock{
					Type:      "tool_result",
					ToolUseID: b.ToolUseID,
					Content:   truncateText(txt, 4000),
					IsError:   b.IsError,
				})
				if txt != "" {
					texts = append(texts, txt)
				}
			}
		case "image":
			var b struct {
				Source struct {
					Type      string `json:"type"`
					MediaType string `json:"media_type"`
					Data      string `json:"data"`
					URL       string `json:"url"`
				} `json:"source"`
			}
			if json.Unmarshal(item, &b) == nil {
				if b.Source.Type == "url" && b.Source.URL != "" {
					blocks = append(blocks, ChatContentBlock{
						Type:      "image",
						MediaType: b.Source.MediaType,
						ImageURL:  b.Source.URL,
					})
				} else if b.Source.Type == "base64" && b.Source.Data != "" {
					mt := b.Source.MediaType
					if mt == "" {
						mt = "image/png"
					}
					if len(b.Source.Data) <= 512*1024 {
						blocks = append(blocks, ChatContentBlock{
							Type:      "image",
							MediaType: mt,
							ImageURL:  "data:" + mt + ";base64," + b.Source.Data,
						})
					} else {
						blocks = append(blocks, ChatContentBlock{
							Type: "text",
							Text: "（图片大小超过 512KB，历史记录已省略）",
						})
					}
				}
			}
		}
	}
	return blocks, texts
}

func formatPrettyJSON(raw json.RawMessage, maxRunes int) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("{}")) {
		return ""
	}
	var buf bytes.Buffer
	if json.Indent(&buf, trimmed, "", "  ") == nil {
		return truncateText(buf.String(), maxRunes)
	}
	return truncateText(string(trimmed), maxRunes)
}

func flattenToolResultContent(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return ""
	}
	if trimmed[0] == '"' {
		var s string
		if json.Unmarshal(trimmed, &s) == nil {
			return s
		}
	}
	if trimmed[0] == '[' {
		var arr []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(trimmed, &arr) == nil {
			var parts []string
			for _, it := range arr {
				if it.Text != "" {
					parts = append(parts, it.Text)
				}
			}
			return strings.Join(parts, "\n")
		}
	}
	return string(trimmed)
}
