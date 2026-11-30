package chat

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/launcher"
	"peaceclaude/internal/profile"
)

var modelNameRe = regexp.MustCompile(`^[A-Za-z0-9._:/-]{1,80}$`)

var AllowedEfforts = map[string]bool{
	"":       true,
	"low":    true,
	"medium": true,
	"high":   true,
	"xhigh":  true,
	"max":    true,
}

var AllowedPermissionModes = map[string]bool{
	"":                  true,
	"default":           true,
	"plan":              true,
	"acceptEdits":       true,
	"dontAsk":           true,
	"auto":              true,
	"bypassPermissions": true,
}

func ValidateModel(model string) bool {
	m := strings.TrimSpace(model)
	if m == "" || m == "default" {
		return true
	}
	return modelNameRe.MatchString(m)
}

type SendRequest struct {
	SessionID      string `json:"session_id,omitempty"`
	CWD            string `json:"cwd,omitempty"`
	Prompt         string `json:"prompt"`
	Model          string `json:"model,omitempty"`
	Effort         string `json:"effort,omitempty"`
	PermissionMode string `json:"permission_mode,omitempty"`
	Profile        string `json:"profile,omitempty"`
}

type StreamEvent struct {
	Event          string           `json:"event"` // run_started | init | thinking_delta | text_delta | tool_start | tool_delta | tool_result | attachments | result | error | done
	RunID          string           `json:"run_id"`
	SessionID      string           `json:"session_id,omitempty"`
	Model          string           `json:"model,omitempty"`
	CWD            string           `json:"cwd,omitempty"`
	Effort         string           `json:"effort,omitempty"`
	PermissionMode string           `json:"permission_mode,omitempty"`
	Delta          string           `json:"delta,omitempty"`
	ToolID         string           `json:"tool_id,omitempty"`
	ToolName       string           `json:"tool_name,omitempty"`
	ToolInput      string           `json:"tool_input,omitempty"`
	Content        string           `json:"content,omitempty"`
	IsError        bool             `json:"is_error,omitempty"`
	CostUSD        float64          `json:"cost_usd,omitempty"`
	DurationMS     int64            `json:"duration_ms,omitempty"`
	Status         string           `json:"status,omitempty"` // completed | cancelled | error
	Error          string           `json:"error,omitempty"`
	Attachments    []ChatAttachment `json:"attachments,omitempty"`
}

type ActiveRunInfo struct {
	RunID          string    `json:"run_id"`
	SessionID      string    `json:"session_id,omitempty"`
	CWD            string    `json:"cwd"`
	Model          string    `json:"model,omitempty"`
	Effort         string    `json:"effort,omitempty"`
	PermissionMode string    `json:"permission_mode,omitempty"`
	StartedAt      time.Time `json:"started_at"`
}

type activeRun struct {
	info   ActiveRunInfo
	cancel context.CancelFunc
	cmd    *exec.Cmd
}

type Runner struct {
	FindBinary func(cfg *config.Config) (string, string)
	BuildEnv   func(cfg *config.Config, prof *profile.Profile, gate egress.GateSnapshot, baseEnv []string) []string

	mu          sync.Mutex
	runs        map[string]*activeRun
	sessionLock map[string]string // sessionID -> runID
}

func NewRunner() *Runner {
	return &Runner{
		FindBinary:  host.FindRealClaudeCLI,
		BuildEnv:    launcher.BuildIsolatedEnv,
		runs:        map[string]*activeRun{},
		sessionLock: map[string]string{},
	}
}

func newRunID() string {
	var buf [6]byte
	_, _ = rand.Read(buf[:])
	return "run-" + hex.EncodeToString(buf[:])
}

func BuildArgs(req SendRequest) ([]string, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, errors.New("prompt 不能为空")
	}
	if req.SessionID != "" && !ValidateSessionID(req.SessionID) {
		return nil, errors.New("非法的 session_id 格式")
	}
	if !ValidateModel(req.Model) {
		return nil, errors.New("非法的 model 名称")
	}
	if !AllowedEfforts[strings.TrimSpace(req.Effort)] {
		return nil, fmt.Errorf("不支持的推理深度 effort: %s", req.Effort)
	}
	if !AllowedPermissionModes[strings.TrimSpace(req.PermissionMode)] {
		return nil, fmt.Errorf("不支持的权限模式 permission_mode: %s", req.PermissionMode)
	}

	args := []string{
		"-p",
		"--output-format", "stream-json",
		"--verbose",
		"--include-partial-messages",
	}
	if strings.TrimSpace(req.SessionID) != "" {
		args = append(args, "--resume", strings.TrimSpace(req.SessionID))
	}
	if m := strings.TrimSpace(req.Model); m != "" && m != "default" {
		args = append(args, "--model", m)
	}
	if ef := strings.TrimSpace(req.Effort); ef != "" {
		args = append(args, "--effort", ef)
	}
	switch pm := strings.TrimSpace(req.PermissionMode); pm {
	case "", "default":
	case "bypassPermissions":
		args = append(args, "--permission-mode", "bypassPermissions", "--dangerously-skip-permissions")
	default:
		args = append(args, "--permission-mode", pm)
	}

	args = append(args, "--", prompt)
	return args, nil
}

func (r *Runner) ActiveRuns() []ActiveRunInfo {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]ActiveRunInfo, 0, len(r.runs))
	for _, run := range r.runs {
		out = append(out, run.info)
	}
	return out
}

func (r *Runner) Cancel(runID string) bool {
	r.mu.Lock()
	run, ok := r.runs[strings.TrimSpace(runID)]
	if !ok {
		r.mu.Unlock()
		return false
	}
	cancel := run.cancel
	cmd := run.cmd
	r.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if cmd != nil {
		signalProcessTree(cmd, false)
		go func(c *exec.Cmd) {
			time.Sleep(1500 * time.Millisecond)
			signalProcessTree(c, true)
		}(cmd)
	}
	return true
}

// RunStream executes the official claude CLI inside the isolated static-IP profile environment and emits SSE events.
func (r *Runner) RunStream(ctx context.Context, cfg *config.Config, prof *profile.Profile, gate egress.GateSnapshot, req SendRequest, emit func(StreamEvent)) error {
	if cfg == nil || prof == nil {
		return errors.New("缺少配置或隔离档案上下文")
	}
	args, err := BuildArgs(req)
	if err != nil {
		return err
	}

	cwd := strings.TrimSpace(req.CWD)
	if cwd == "" && req.SessionID != "" {
		if path, info, serr := findSessionJSONLPath(prof.CLIConfigDir, req.SessionID); serr == nil {
			if sum, perr := parseSummaryFromFile(path, prof.Name, info); perr == nil && sum.CWD != "" {
				cwd = sum.CWD
			}
		}
	}
	if cwd == "" {
		cwd = DefaultMobileWorkspace()
	}
	cwd = filepath.Clean(cwd)
	if st, serr := os.Stat(cwd); serr != nil || !st.IsDir() {
		return fmt.Errorf("工作目录不存在或不可访问: %s", cwd)
	}

	findBin := r.FindBinary
	if findBin == nil {
		findBin = host.FindRealClaudeCLI
	}
	cliBin, _ := findBin(cfg)
	if strings.TrimSpace(cliBin) == "" {
		return errors.New("未找到原生 Claude Code CLI，请在桌面端确认安装路径")
	}

	buildEnv := r.BuildEnv
	if buildEnv == nil {
		buildEnv = launcher.BuildIsolatedEnv
	}

	runID := newRunID()
	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()

	sessID := strings.TrimSpace(req.SessionID)
	r.mu.Lock()
	if sessID != "" {
		if existing, busy := r.sessionLock[sessID]; busy {
			r.mu.Unlock()
			return fmt.Errorf("会话 %s 当前正在执行中 (%s)，请先等待完成或点击停止", sessID, existing)
		}
		r.sessionLock[sessID] = runID
	}
	cmd := exec.CommandContext(runCtx, cliBin, args...)
	cmd.Dir = cwd
	cmd.Env = buildEnv(cfg, prof, gate, os.Environ())
	setProcessGroup(cmd)

	runObj := &activeRun{
		info: ActiveRunInfo{
			RunID:          runID,
			SessionID:      sessID,
			CWD:            cwd,
			Model:          strings.TrimSpace(req.Model),
			Effort:         strings.TrimSpace(req.Effort),
			PermissionMode: strings.TrimSpace(req.PermissionMode),
			StartedAt:      time.Now().UTC(),
		},
		cancel: runCancel,
		cmd:    cmd,
	}
	r.runs[runID] = runObj
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.runs, runID)
		if sessID != "" && r.sessionLock[sessID] == runID {
			delete(r.sessionLock, sessID)
		}
		if runObj.info.SessionID != "" && r.sessionLock[runObj.info.SessionID] == runID {
			delete(r.sessionLock, runObj.info.SessionID)
		}
		r.mu.Unlock()
	}()

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动 Claude CLI 失败: %w", err)
	}

	var stderrBuf bytes.Buffer
	var stderrWG sync.WaitGroup
	stderrWG.Add(1)
	go func() {
		defer stderrWG.Done()
		_, _ = io.Copy(&limitedBuffer{buf: &stderrBuf, max: 16 * 1024}, stderr)
	}()

	emit(StreamEvent{
		Event:          "run_started",
		RunID:          runID,
		SessionID:      sessID,
		Model:          runObj.info.Model,
		CWD:            cwd,
		Effort:         runObj.info.Effort,
		PermissionMode: runObj.info.PermissionMode,
	})

	extraRoots := []string{cwd, DefaultMobileWorkspace()}
	parser := &streamParseState{
		runID:          runID,
		sessionID:      sessID,
		extraRoots:     extraRoots,
		emittedToolIDs: map[string]bool{},
		textCollect:    []string{},
	}

	reader := bufio.NewReaderSize(stdout, 64*1024)
	for {
		line, rerr := reader.ReadBytes('\n')
		if len(line) > 0 {
			parser.handleLine(bytes.TrimSpace(line), emit, func(newSID string) {
				if newSID != "" && newSID != sessID {
					r.mu.Lock()
					runObj.info.SessionID = newSID
					r.sessionLock[newSID] = runID
					r.mu.Unlock()
				}
			})
		}
		if rerr != nil {
			break
		}
	}

	waitErr := cmd.Wait()
	stderrWG.Wait()

	finalStatus := "completed"
	var errMsg string
	if errors.Is(runCtx.Err(), context.Canceled) {
		finalStatus = "cancelled"
	} else if waitErr != nil {
		finalStatus = "error"
		errTxt := strings.TrimSpace(stderrBuf.String())
		if errTxt != "" {
			errMsg = fmt.Sprintf("Claude 执行异常: %s", truncateText(errTxt, 500))
		} else {
			errMsg = fmt.Sprintf("Claude 执行退出: %v", waitErr)
		}
		emit(StreamEvent{
			Event:     "error",
			RunID:     runID,
			SessionID: parser.sessionID,
			Error:     errMsg,
		})
	}

	if atts := ExtractAttachments(parser.textCollect, extraRoots); len(atts) > 0 {
		emit(StreamEvent{
			Event:       "attachments",
			RunID:       runID,
			SessionID:   parser.sessionID,
			Attachments: atts,
		})
	}

	emit(StreamEvent{
		Event:     "done",
		RunID:     runID,
		SessionID: parser.sessionID,
		Status:    finalStatus,
		Error:     errMsg,
	})
	return waitErr
}

type limitedBuffer struct {
	buf *bytes.Buffer
	max int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	rem := l.max - l.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			l.buf.Write(p[:rem])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}

type streamParseState struct {
	runID              string
	sessionID          string
	extraRoots         []string
	sawPartialText     bool
	sawPartialThinking bool
	emittedToolIDs     map[string]bool
	textCollect        []string
}

func (s *streamParseState) handleLine(line []byte, emit func(StreamEvent), onSessionID func(string)) {
	if len(line) == 0 || line[0] != '{' {
		return
	}
	var head struct {
		Type       string  `json:"type"`
		Subtype    string  `json:"subtype"`
		SessionID  string  `json:"session_id"`
		Model      string  `json:"model"`
		CWD        string  `json:"cwd"`
		IsError    bool    `json:"is_error"`
		CostUSD    float64 `json:"total_cost_usd"`
		DurationMS int64   `json:"duration_ms"`
		Result     string  `json:"result"`
		Event      *struct {
			Type         string `json:"type"`
			ContentBlock *struct {
				Type string `json:"type"`
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"content_block"`
			Delta *struct {
				Type        string `json:"type"`
				Text        string `json:"text"`
				Thinking    string `json:"thinking"`
				PartialJSON string `json:"partial_json"`
			} `json:"delta"`
		} `json:"event"`
		Message *struct {
			Model   string          `json:"model"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &head) != nil {
		return
	}
	if head.SessionID != "" {
		s.sessionID = head.SessionID
		if onSessionID != nil {
			onSessionID(head.SessionID)
		}
	}

	switch head.Type {
	case "system":
		if head.Subtype == "init" {
			emit(StreamEvent{
				Event:     "init",
				RunID:     s.runID,
				SessionID: s.sessionID,
				Model:     head.Model,
				CWD:       head.CWD,
			})
		}

	case "stream_event":
		if head.Event == nil {
			return
		}
		ev := head.Event
		switch ev.Type {
		case "message_start":
			s.sawPartialText = false
			s.sawPartialThinking = false
		case "content_block_start":
			if ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
				if ev.ContentBlock.ID != "" {
					s.emittedToolIDs[ev.ContentBlock.ID] = true
				}
				emit(StreamEvent{
					Event:     "tool_start",
					RunID:     s.runID,
					SessionID: s.sessionID,
					ToolID:    ev.ContentBlock.ID,
					ToolName:  ev.ContentBlock.Name,
				})
			}
		case "content_block_delta":
			if ev.Delta == nil {
				return
			}
			switch ev.Delta.Type {
			case "thinking_delta":
				if ev.Delta.Thinking != "" {
					s.sawPartialThinking = true
					emit(StreamEvent{
						Event:     "thinking_delta",
						RunID:     s.runID,
						SessionID: s.sessionID,
						Delta:     ev.Delta.Thinking,
					})
				}
			case "text_delta":
				if ev.Delta.Text != "" {
					s.sawPartialText = true
					s.textCollect = append(s.textCollect, ev.Delta.Text)
					emit(StreamEvent{
						Event:     "text_delta",
						RunID:     s.runID,
						SessionID: s.sessionID,
						Delta:     ev.Delta.Text,
					})
				}
			case "input_json_delta":
				if ev.Delta.PartialJSON != "" {
					emit(StreamEvent{
						Event:     "tool_delta",
						RunID:     s.runID,
						SessionID: s.sessionID,
						Delta:     ev.Delta.PartialJSON,
					})
				}
			}
		}

	case "assistant":
		if head.Message == nil {
			return
		}
		blocks, texts := parseContentBlocks(head.Message.Content)
		s.textCollect = append(s.textCollect, texts...)
		for _, b := range blocks {
			switch b.Type {
			case "thinking":
				if !s.sawPartialThinking && b.Thinking != "" {
					emit(StreamEvent{
						Event:     "thinking_delta",
						RunID:     s.runID,
						SessionID: s.sessionID,
						Delta:     b.Thinking,
					})
				}
			case "text":
				if !s.sawPartialText && b.Text != "" {
					emit(StreamEvent{
						Event:     "text_delta",
						RunID:     s.runID,
						SessionID: s.sessionID,
						Delta:     b.Text,
					})
				}
			case "tool_use":
				s.emittedToolIDs[b.ToolID] = true
				emit(StreamEvent{
					Event:     "tool_start",
					RunID:     s.runID,
					SessionID: s.sessionID,
					ToolID:    b.ToolID,
					ToolName:  b.ToolName,
					ToolInput: b.ToolInput,
				})
			}
		}
		// Reset per-message partial flags for subsequent assistant turns within multi-step tool loop.
		s.sawPartialText = false
		s.sawPartialThinking = false

	case "user":
		if head.Message == nil {
			return
		}
		blocks, texts := parseContentBlocks(head.Message.Content)
		s.textCollect = append(s.textCollect, texts...)
		for _, b := range blocks {
			if b.Type == "tool_result" {
				emit(StreamEvent{
					Event:     "tool_result",
					RunID:     s.runID,
					SessionID: s.sessionID,
					ToolID:    b.ToolUseID,
					Content:   b.Content,
					IsError:   b.IsError,
				})
			}
		}

	case "result":
		if head.Result != "" {
			s.textCollect = append(s.textCollect, head.Result)
		}
		emit(StreamEvent{
			Event:      "result",
			RunID:      s.runID,
			SessionID:  s.sessionID,
			Content:    head.Result,
			IsError:    head.IsError,
			CostUSD:    head.CostUSD,
			DurationMS: head.DurationMS,
		})
	}
}
