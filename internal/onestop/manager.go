package onestop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"peaceclaude/internal/clitools"
)

// ConfigCallbacks connects the onestop orchestrator back to daemon subsystems without import cycles.
type ConfigCallbacks struct {
	EnablePack                func(packID string) error
	EnsureIsolation           func(productID string) (string, error)
	ApplyClaudePrivacy        func() (string, error)
	EnsureClaudeCLIWrapper    func() (string, error)
	EnsureBrowserRouter       func() (ready bool, needsAction bool, msg string, err error)
	WireInstalledWorkbenches  func(products []string) (string, error)
	InspectProductConfigState func(productID string) ProductConfigState
}

const maxLogEntries = 120

// Manager coordinates serialized asynchronous one-stop setup jobs and live progress snapshots.
type Manager struct {
	mu     sync.RWMutex
	job    JobSnapshot
	cancel context.CancelFunc
	seq    int
	cbRun  func(step SetupStep, env InstallerEnv, cb ConfigCallbacks, emit func(int, string)) (StepStatus, string, string, string, error)
}

func NewManager() *Manager {
	return &Manager{
		job: JobSnapshot{
			Status:   "idle",
			Products: []string{},
			Options:  DefaultOptions(),
			Steps:    []SetupStep{},
			Logs:     []LogEntry{},
		},
	}
}

// Catalog returns real-time installation and configuration status for all 4 supported AI products.
func (m *Manager) Catalog(env InstallerEnv, cb ConfigCallbacks) []CatalogItem {
	e := env.resolved()
	toolEnv := clitools.EnvOptions{
		HomeDir: e.HomeDir,
		PathEnv: e.PathEnv,
	}
	items := make([]CatalogItem, 0, len(AllProducts))
	for _, id := range AllProducts {
		spec := productSpecs[id]
		desk := InspectDesktop(e, id)
		var cfgState ProductConfigState
		if cb.InspectProductConfigState != nil {
			cfgState = cb.InspectProductConfigState(id)
		} else {
			cfgState = ProductConfigState{PackID: spec.PackID, PackEnabled: spec.PackRequired}
		}
		item := CatalogItem{
			ID:                       spec.ID,
			Name:                     spec.Name,
			Subtitle:                 spec.Subtitle,
			PackID:                   spec.PackID,
			PackEnabled:              cfgState.PackEnabled,
			PackRequired:             spec.PackRequired,
			DesktopAppName:           desk.AppName,
			DesktopInstalled:         desk.Installed,
			DesktopVersion:           desk.Version,
			DesktopPath:              desk.Path,
			DesktopSupported:         desk.Supported,
			DesktopUnsupportedReason: desk.UnsupportedReason,
			HasCLI:                   spec.CLIToolID != "",
			CLICommand:               spec.CLICommand,
			CLIPackage:               spec.CLIPackage,
			IsolationReady:           cfgState.IsolationReady,
			PrivacyReady:             cfgState.PrivacyReady,
			RouterReady:              cfgState.RouterReady,
			OfficialDownloadURL:      spec.OfficialURL,
		}
		if spec.CLIToolID != "" {
			ct := clitools.InspectTool(toolEnv, spec.CLIToolID)
			item.CLIInstalled = ct.Installed
			item.CLIVersion = ct.CurrentVersion
		}
		deskOK := desk.Installed || !desk.Supported
		cliOK := !item.HasCLI || item.CLIInstalled
		extraOK := true
		if id == ProductClaude {
			extraOK = cfgState.PrivacyReady
		}
		item.Ready = cfgState.PackEnabled && cfgState.IsolationReady && deskOK && cliOK && extraOK
		items = append(items, item)
	}
	return items
}

// Status returns a deep copy of the current or most recent job snapshot.
func (m *Manager) Status() JobSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneSnapshot(m.job)
}

func cloneSnapshot(src JobSnapshot) JobSnapshot {
	out := src
	out.Products = append([]string(nil), src.Products...)
	out.Steps = make([]SetupStep, len(src.Steps))
	copy(out.Steps, src.Steps)
	out.Logs = make([]LogEntry, len(src.Logs))
	copy(out.Logs, src.Logs)
	return out
}

func normalizeProducts(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, errors.New("请至少选择一个 AI 产品")
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		id, ok := ParseProduct(r)
		if !ok {
			return nil, fmt.Errorf("不支持的 AI 产品: %s（支持 claude / codex / antigravity / cursor）", r)
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

func buildSteps(products []string, opts Options) []SetupStep {
	steps := make([]SetupStep, 0, len(products)*4+3)
	hasClaude := false
	for _, id := range products {
		if id == ProductClaude {
			hasClaude = true
		}
		spec := productSpecs[id]
		if opts.EnablePack {
			steps = append(steps, SetupStep{
				ID:          id + ":pack",
				Product:     id,
				ProductName: spec.Name,
				Kind:        "enable_pack",
				Title:       fmt.Sprintf("开启 %s 安全域包（%s）", spec.Name, spec.PackID),
				Status:      StepPending,
			})
		}
		if opts.InstallDesktop {
			steps = append(steps, SetupStep{
				ID:          id + ":desktop",
				Product:     id,
				ProductName: spec.Name,
				Kind:        "desktop",
				Title:       fmt.Sprintf("下载并安装 %s 官方桌面端", spec.Name),
				Status:      StepPending,
			})
		}
		if opts.InstallCLI && spec.CLIToolID != "" {
			steps = append(steps, SetupStep{
				ID:          id + ":cli",
				Product:     id,
				ProductName: spec.Name,
				Kind:        "cli",
				Title:       fmt.Sprintf("安装配套 CLI（%s）", spec.CLICommand),
				Status:      StepPending,
			})
		}
		if opts.SetupIsolation {
			steps = append(steps, SetupStep{
				ID:          id + ":isolation",
				Product:     id,
				ProductName: spec.Name,
				Kind:        "isolation",
				Title:       fmt.Sprintf("初始化 %s 隔离配置目录", spec.Name),
				Status:      StepPending,
			})
		}
	}
	if hasClaude && opts.ApplyPrivacy {
		steps = append(steps, SetupStep{
			ID:          "global:privacy",
			Product:     ProductClaude,
			ProductName: "Claude",
			Kind:        "privacy",
			Title:       "应用 Claude Code 隐私防采集开关与敏感文件黑名单",
			Status:      StepPending,
		})
	}
	if hasClaude && opts.InstallCLI {
		steps = append(steps, SetupStep{
			ID:          "global:claude-wrapper",
			Product:     ProductClaude,
			ProductName: "Claude",
			Kind:        "cli_wrapper",
			Title:       "挂载 Claude Code CLI 静态出口包装器",
			Status:      StepPending,
		})
	}
	if opts.EnableBrowserRouter {
		steps = append(steps, SetupStep{
			ID:          "global:browser-router",
			ProductName: "系统护航",
			Kind:        "browser_router",
			Title:       "配置智能浏览器路由（Desktop 登录自动进隔离 Chrome）",
			Status:      StepPending,
		})
	}
	if opts.WireWorkbenches {
		steps = append(steps, SetupStep{
			ID:          "global:workbenches",
			ProductName: "工作台",
			Kind:        "workbenches",
			Title:       "自动联动已安装的 Orca / T3 Code 工作台",
			Status:      StepPending,
		})
	}
	return steps
}

// Start begins a new asynchronous one-stop setup job.
func (m *Manager) Start(parentCtx context.Context, req StartRequest, env InstallerEnv, cb ConfigCallbacks) (JobSnapshot, error) {
	products, err := normalizeProducts(req.Products)
	if err != nil {
		return JobSnapshot{}, err
	}
	opts := DefaultOptions()
	if req.Options != nil {
		opts = *req.Options
	}
	steps := buildSteps(products, opts)
	if len(steps) == 0 {
		return JobSnapshot{}, errors.New("请至少勾选一项要执行的安装或配置环节")
	}

	m.mu.Lock()
	if m.job.Status == "running" {
		snap := cloneSnapshot(m.job)
		m.mu.Unlock()
		return snap, errors.New("当前已有正在执行的一站式安装配置任务，请稍候或先取消")
	}
	m.seq++
	jobID := fmt.Sprintf("onestop-%d-%d", time.Now().Unix(), m.seq)
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(parentCtx)
	m.cancel = cancel
	m.job = JobSnapshot{
		ID:          jobID,
		Status:      "running",
		Products:    products,
		Options:     opts,
		StartedAt:   time.Now().UTC().Format(time.RFC3339),
		Percent:     0,
		CurrentStep: steps[0].Title,
		Steps:       steps,
		Logs: []LogEntry{{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Level:     "info",
			Message:   fmt.Sprintf("已启动一站式部署任务（产品: %s，共 %d 步）", strings.Join(products, ", "), len(steps)),
		}},
	}
	snap := cloneSnapshot(m.job)
	m.mu.Unlock()

	go m.runSteps(ctx, jobID, nil, env, cb)
	return snap, nil
}

// RetryFailed re-runs only steps whose status is failed or needs_action from the previous job.
func (m *Manager) RetryFailed(parentCtx context.Context, env InstallerEnv, cb ConfigCallbacks) (JobSnapshot, error) {
	m.mu.Lock()
	if m.job.Status == "running" {
		snap := cloneSnapshot(m.job)
		m.mu.Unlock()
		return snap, errors.New("当前任务仍在运行中，请先等待完成或取消")
	}
	if len(m.job.Steps) == 0 {
		m.mu.Unlock()
		return JobSnapshot{}, errors.New("暂无可重试的任务记录")
	}
	retrySet := map[string]bool{}
	for i := range m.job.Steps {
		if m.job.Steps[i].Status == StepFailed || m.job.Steps[i].Status == StepNeedsAction {
			retrySet[m.job.Steps[i].ID] = true
			m.job.Steps[i].Status = StepPending
			m.job.Steps[i].Error = ""
			m.job.Steps[i].Percent = 0
		}
	}
	if len(retrySet) == 0 {
		snap := cloneSnapshot(m.job)
		m.mu.Unlock()
		return snap, errors.New("没有需要重试的失败或待确认步骤")
	}
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithCancel(parentCtx)
	m.cancel = cancel
	jobID := m.job.ID
	m.job.Status = "running"
	m.job.FinishedAt = ""
	m.appendLogLocked("info", fmt.Sprintf("开始重试 %d 个待处理步骤", len(retrySet)))
	snap := cloneSnapshot(m.job)
	m.mu.Unlock()

	go m.runSteps(ctx, jobID, retrySet, env, cb)
	return snap, nil
}

// Cancel signals the currently running job to stop cleanly.
func (m *Manager) Cancel() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job.Status != "running" || m.cancel == nil {
		return false
	}
	m.cancel()
	m.appendLogLocked("warn", "已收到取消请求，正在安全停止当前步骤…")
	return true
}

func (m *Manager) appendLogLocked(level, msg string) {
	msg = clitools.SanitizeOutput(msg, 400)
	m.job.Logs = append(m.job.Logs, LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level,
		Message:   msg,
	})
	if len(m.job.Logs) > maxLogEntries {
		m.job.Logs = m.job.Logs[len(m.job.Logs)-maxLogEntries:]
	}
}

func (m *Manager) recomputeProgressLocked() {
	total := len(m.job.Steps)
	if total == 0 {
		m.job.Percent = 0
		return
	}
	sum := 0
	for _, st := range m.job.Steps {
		switch st.Status {
		case StepDone, StepSkipped, StepNeedsAction, StepFailed:
			sum += 100
		case StepRunning:
			p := st.Percent
			if p < 5 {
				p = 5
			}
			if p > 99 {
				p = 99
			}
			sum += p
		}
	}
	m.job.Percent = sum / total
}

func (m *Manager) runSteps(ctx context.Context, jobID string, onlySet map[string]bool, env InstallerEnv, cb ConfigCallbacks) {
	defer func() {
		m.mu.Lock()
		if m.job.ID == jobID {
			m.cancel = nil
		}
		m.mu.Unlock()
	}()

	m.mu.RLock()
	stepsCopy := append([]SetupStep(nil), m.job.Steps...)
	productsCopy := append([]string(nil), m.job.Products...)
	m.mu.RUnlock()

	for i, step := range stepsCopy {
		if onlySet != nil && !onlySet[step.ID] {
			continue
		}
		if ctx.Err() != nil {
			m.finishJob(jobID, "canceled", "任务已取消，已完成的步骤已保留")
			return
		}

		start := time.Now()
		m.mu.Lock()
		if m.job.ID != jobID {
			m.mu.Unlock()
			return
		}
		m.job.Steps[i].Status = StepRunning
		m.job.Steps[i].Percent = 5
		m.job.Steps[i].Detail = "正在执行…"
		m.job.Steps[i].Error = ""
		m.job.CurrentStep = step.Title
		m.recomputeProgressLocked()
		m.appendLogLocked("info", "开始: "+step.Title)
		m.mu.Unlock()

		emit := func(pct int, msg string) {
			if pct < 0 {
				pct = 0
			}
			if pct > 99 {
				pct = 99
			}
			m.mu.Lock()
			if m.job.ID == jobID && i < len(m.job.Steps) {
				m.job.Steps[i].Percent = pct
				if msg != "" {
					m.job.Steps[i].Detail = msg
				}
				m.recomputeProgressLocked()
			}
			m.mu.Unlock()
		}

		var (
			status      StepStatus
			detail      string
			actionURL   string
			actionLabel string
			err         error
		)
		if m.cbRun != nil {
			status, detail, actionURL, actionLabel, err = m.cbRun(step, env, cb, emit)
		} else {
			status, detail, actionURL, actionLabel, err = m.executeStep(ctx, step, productsCopy, env, cb, emit)
		}

		if ctx.Err() != nil && errors.Is(err, context.Canceled) {
			m.mu.Lock()
			if m.job.ID == jobID && i < len(m.job.Steps) {
				m.job.Steps[i].Status = StepFailed
				m.job.Steps[i].Error = "已取消"
				m.job.Steps[i].DurationMs = time.Since(start).Milliseconds()
			}
			m.mu.Unlock()
			m.finishJob(jobID, "canceled", "任务已取消，已完成的步骤已保留")
			return
		}

		m.mu.Lock()
		if m.job.ID != jobID || i >= len(m.job.Steps) {
			m.mu.Unlock()
			return
		}
		m.job.Steps[i].DurationMs = time.Since(start).Milliseconds()
		m.job.Steps[i].ActionURL = actionURL
		m.job.Steps[i].ActionLabel = actionLabel
		if err != nil {
			m.job.Steps[i].Status = StepFailed
			m.job.Steps[i].Error = clitools.SanitizeOutput(err.Error(), 320)
			m.job.Steps[i].Detail = detail
			m.job.Steps[i].Percent = 100
			m.appendLogLocked("error", fmt.Sprintf("失败: %s — %s", step.Title, err.Error()))
		} else {
			if status == "" {
				status = StepDone
			}
			m.job.Steps[i].Status = status
			m.job.Steps[i].Detail = detail
			m.job.Steps[i].Percent = 100
			level := "ok"
			if status == StepNeedsAction {
				level = "warn"
			} else if status == StepSkipped {
				level = "info"
			}
			m.appendLogLocked(level, fmt.Sprintf("%s: %s", step.Title, detail))
		}
		m.recomputeProgressLocked()
		m.mu.Unlock()
	}

	m.mu.RLock()
	var doneN, skipN, warnN, failN int
	for _, st := range m.job.Steps {
		switch st.Status {
		case StepDone:
			doneN++
		case StepSkipped:
			skipN++
		case StepNeedsAction:
			warnN++
		case StepFailed:
			failN++
		}
	}
	m.mu.RUnlock()

	finalStatus := "done"
	switch {
	case failN > 0 && doneN == 0 && skipN == 0 && warnN == 0:
		finalStatus = "failed"
	case failN > 0 || warnN > 0:
		finalStatus = "partial"
	}
	summary := fmt.Sprintf("完成 %d 步 · 跳过 %d 步 · 待确认 %d 步 · 失败 %d 步", doneN, skipN, warnN, failN)
	m.finishJob(jobID, finalStatus, summary)
}

func (m *Manager) finishJob(jobID, status, summary string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job.ID != jobID {
		return
	}
	m.job.Status = status
	m.job.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	m.job.CurrentStep = ""
	m.job.Summary = summary
	if status == "done" {
		m.job.Percent = 100
	} else {
		m.recomputeProgressLocked()
	}
	lvl := "ok"
	if status == "failed" {
		lvl = "error"
	} else if status == "partial" || status == "canceled" {
		lvl = "warn"
	}
	m.appendLogLocked(lvl, summary)
}

func (m *Manager) executeStep(
	ctx context.Context,
	step SetupStep,
	products []string,
	env InstallerEnv,
	cb ConfigCallbacks,
	emit func(int, string),
) (StepStatus, string, string, string, error) {
	spec := productSpecs[step.Product]
	switch step.Kind {
	case "enable_pack":
		if cb.EnablePack == nil {
			return StepSkipped, "未配置域包回调，已跳过", "", "", nil
		}
		if err := cb.EnablePack(spec.PackID); err != nil {
			return StepFailed, "", "", "", err
		}
		return StepDone, fmt.Sprintf("已启用 %s 安全域包并热同步 PAC / 扩展规则", spec.PackID), "", "", nil

	case "desktop":
		res, err := InstallDesktopApp(ctx, env, step.Product, emit)
		if err != nil {
			return StepFailed, "可点击下方链接前往官方下载页手动安装", spec.OfficialURL, "打开官方下载页", err
		}
		if res.Skipped {
			return StepSkipped, res.Message, "", "", nil
		}
		return StepDone, res.Message, "", "", nil

	case "cli":
		res, err := InstallProductCLI(ctx, env, step.Product, emit)
		if err != nil {
			return StepFailed, "", "", "", err
		}
		if res.Skipped {
			return StepSkipped, res.Message, "", "", nil
		}
		return StepDone, res.Message, "", "", nil

	case "isolation":
		if cb.EnsureIsolation == nil {
			return StepSkipped, "未配置隔离目录回调，已跳过", "", "", nil
		}
		msg, err := cb.EnsureIsolation(step.Product)
		if err != nil {
			return StepFailed, "", "", "", err
		}
		if msg == "" {
			msg = fmt.Sprintf("已确认 %s 隔离配置目录就绪", spec.Name)
		}
		return StepDone, msg, "", "", nil

	case "privacy":
		if cb.ApplyClaudePrivacy == nil {
			return StepSkipped, "未配置隐私开关回调，已跳过", "", "", nil
		}
		msg, err := cb.ApplyClaudePrivacy()
		if err != nil {
			return StepFailed, "", "", "", err
		}
		return StepDone, msg, "", "", nil

	case "cli_wrapper":
		if cb.EnsureClaudeCLIWrapper == nil {
			return StepSkipped, "未配置 CLI 包装器回调，已跳过", "", "", nil
		}
		msg, err := cb.EnsureClaudeCLIWrapper()
		if err != nil {
			return StepFailed, "", "", "", err
		}
		if strings.Contains(msg, "未检测到") || strings.Contains(msg, "跳过") {
			return StepSkipped, msg, "", "", nil
		}
		return StepDone, msg, "", "", nil

	case "browser_router":
		if cb.EnsureBrowserRouter == nil {
			return StepSkipped, "当前环境不支持自动配置智能浏览器路由", "", "", nil
		}
		ready, needsAction, msg, err := cb.EnsureBrowserRouter()
		if err != nil {
			return StepFailed, "", "", "", err
		}
		if ready {
			return StepDone, msg, "", "", nil
		}
		if needsAction {
			return StepNeedsAction, msg, "", "打开系统设置", nil
		}
		return StepSkipped, msg, "", "", nil

	case "workbenches":
		if cb.WireInstalledWorkbenches == nil {
			return StepSkipped, "未配置工作台联动回调，已跳过", "", "", nil
		}
		msg, err := cb.WireInstalledWorkbenches(products)
		if err != nil {
			return StepFailed, "", "", "", err
		}
		if strings.Contains(msg, "未检测到") || strings.Contains(msg, "跳过") {
			return StepSkipped, msg, "", "", nil
		}
		return StepDone, msg, "", "", nil

	default:
		return StepSkipped, "未知步骤类型，已跳过", "", "", nil
	}
}
