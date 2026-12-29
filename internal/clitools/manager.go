package clitools

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const DefaultCacheTTL = 6 * time.Hour

var ErrUpgradeInProgress = errors.New("该 CLI 工具正在升级中，请稍候")

type cachedMeta struct {
	LatestVersion string
	LatestSource  string
	CheckedAt     string
	CheckError    string
	CheckedTime   time.Time
}

type localSnapshot struct {
	Known     bool
	Installed bool
	Version   string
}

// UpgradeHooks customizes pre-flight, pre-swap (for app bundles), and post-upgrade callbacks.
type UpgradeHooks struct {
	PreHook     func(EnvOptions) any
	PreSwapHook func(EnvOptions) (any, error)
	PostHook    func(EnvOptions, any, *UpgradeResult)
}

// Manager coordinates cached update checks and serialized per-tool upgrades.
type Manager struct {
	mu        sync.RWMutex
	cache     map[ToolID]cachedMeta
	local     map[ToolID]localSnapshot
	checking  bool
	checkedAt string
	upgrading map[ToolID]bool
	progress  map[ToolID]string
	opMu      map[ToolID]*sync.Mutex
}

func NewManager() *Manager {
	opMu := make(map[ToolID]*sync.Mutex, len(AllTools))
	for _, id := range AllTools {
		opMu[id] = &sync.Mutex{}
	}
	return &Manager{
		cache:     make(map[ToolID]cachedMeta, len(AllTools)),
		local:     make(map[ToolID]localSnapshot, len(AllTools)),
		upgrading: make(map[ToolID]bool, len(AllTools)),
		progress:  make(map[ToolID]string, len(AllTools)),
		opMu:      opMu,
	}
}

func (m *Manager) setProgress(id ToolID, text string) {
	m.mu.Lock()
	if text == "" {
		delete(m.progress, id)
	} else {
		m.progress[id] = text
	}
	m.mu.Unlock()
}

func (m *Manager) lockFor(id ToolID) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mu, ok := m.opMu[id]; ok {
		return mu
	}
	mu := &sync.Mutex{}
	m.opMu[id] = mu
	return mu
}

// SeedForTest seeds cached remote metadata for deterministic sandbox / UI verification.
func (m *Manager) SeedForTest(id ToolID, latest, source, checkErr string, checkedAt time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ts := checkedAt.UTC().Format(time.RFC3339)
	m.cache[id] = cachedMeta{
		LatestVersion: latest,
		LatestSource:  source,
		CheckedAt:     ts,
		CheckError:    checkErr,
		CheckedTime:   checkedAt,
	}
	m.checkedAt = ts
}

// Summary returns a fast non-blocking update summary from the in-memory cache for /api/status.
func (m *Manager) Summary(o EnvOptions) UpdateSummary {
	m.mu.RLock()
	defer m.mu.RUnlock()

	items := make([]UpdateItem, 0, len(AllTools))
	avail := 0
	for _, id := range AllTools {
		cm := m.cache[id]
		ls := m.local[id]
		upd := ls.Installed && IsUpdateAvailable(ls.Version, cm.LatestVersion)
		if upd {
			avail++
		}
		items = append(items, UpdateItem{
			ID:              id,
			Name:            toolSpecs[id].Name,
			Installed:       ls.Installed,
			CurrentVersion:  ls.Version,
			LatestVersion:   cm.LatestVersion,
			UpdateAvailable: upd,
			Upgrading:       m.upgrading[id],
			ProgressText:    m.progress[id],
		})
	}
	return UpdateSummary{
		AvailableCount: avail,
		Checking:       m.checking,
		CheckedAt:      m.checkedAt,
		Items:          items,
	}
}

// CachedList inspects all local tools immediately and overlays cached remote versions.
func (m *Manager) CachedList(o EnvOptions) ([]ToolStatus, UpdateSummary) {
	o = o.Resolved()
	list := make([]ToolStatus, len(AllTools))
	for i, id := range AllTools {
		st := InspectTool(o, id)
		m.mu.Lock()
		m.local[id] = localSnapshot{Known: true, Installed: st.Installed, Version: st.CurrentVersion}
		cm := m.cache[id]
		upgrading := m.upgrading[id]
		progressText := m.progress[id]
		m.mu.Unlock()

		st.LatestVersion = cm.LatestVersion
		st.LatestSource = cm.LatestSource
		st.CheckedAt = cm.CheckedAt
		st.CheckError = cm.CheckError
		st.Upgrading = upgrading
		st.ProgressText = progressText
		st.UpdateAvailable = st.Installed && IsUpdateAvailable(st.CurrentVersion, st.LatestVersion)
		list[i] = st
	}
	return list, m.summaryFromList(list)
}

func (m *Manager) summaryFromList(list []ToolStatus) UpdateSummary {
	m.mu.RLock()
	checking := m.checking
	checkedAt := m.checkedAt
	m.mu.RUnlock()

	items := make([]UpdateItem, 0, len(list))
	avail := 0
	for _, st := range list {
		if st.UpdateAvailable {
			avail++
		}
		items = append(items, UpdateItem{
			ID:              st.ID,
			Name:            st.Name,
			Installed:       st.Installed,
			CurrentVersion:  st.CurrentVersion,
			LatestVersion:   st.LatestVersion,
			UpdateAvailable: st.UpdateAvailable,
			Upgrading:       st.Upgrading,
			ProgressText:    st.ProgressText,
		})
	}
	return UpdateSummary{
		AvailableCount: avail,
		Checking:       checking,
		CheckedAt:      checkedAt,
		Items:          items,
	}
}

// CheckAll checks local tools and fetches latest remote versions if force=true or cache is stale.
func (m *Manager) CheckAll(ctx context.Context, o EnvOptions, force bool) ([]ToolStatus, UpdateSummary) {
	o = o.Resolved()
	if !force && m.cacheFresh() {
		return m.CachedList(o)
	}

	m.mu.Lock()
	m.checking = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.checking = false
		m.mu.Unlock()
	}()

	fresh := InspectAllWithCheck(ctx, o)
	now := time.Now()
	nowStr := now.UTC().Format(time.RFC3339)

	m.mu.Lock()
	for _, st := range fresh {
		m.local[st.ID] = localSnapshot{Known: true, Installed: st.Installed, Version: st.CurrentVersion}
		prev := m.cache[st.ID]
		next := cachedMeta{
			LatestVersion: st.LatestVersion,
			LatestSource:  st.LatestSource,
			CheckedAt:     nowStr,
			CheckError:    st.CheckError,
			CheckedTime:   now,
		}
		if next.LatestVersion == "" && prev.LatestVersion != "" {
			next.LatestVersion = prev.LatestVersion
			next.LatestSource = prev.LatestSource
		}
		m.cache[st.ID] = next
	}
	m.checkedAt = nowStr
	m.mu.Unlock()

	return m.CachedList(o)
}

func (m *Manager) cacheFresh() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.cache) < len(AllTools) {
		return false
	}
	now := time.Now()
	for _, id := range AllTools {
		cm, ok := m.cache[id]
		if !ok || cm.CheckedTime.IsZero() || now.Sub(cm.CheckedTime) > DefaultCacheTTL {
			return false
		}
	}
	return true
}

// Upgrade runs serialized upgrade for one tool with optional pre/post hooks (e.g. wrapper preservation).
func (m *Manager) Upgrade(
	ctx context.Context,
	o EnvOptions,
	id ToolID,
	preHook func(EnvOptions) any,
	postHook func(EnvOptions, any, *UpgradeResult),
) (UpgradeResult, error) {
	return m.UpgradeWithHooks(ctx, o, id, UpgradeHooks{
		PreHook:  preHook,
		PostHook: postHook,
	})
}

// UpgradeWithHooks runs a serialized upgrade for one tool or desktop app bundle with progress tracking.
func (m *Manager) UpgradeWithHooks(
	ctx context.Context,
	o EnvOptions,
	id ToolID,
	hooks UpgradeHooks,
) (UpgradeResult, error) {
	opMu := m.lockFor(id)
	if !opMu.TryLock() {
		return UpgradeResult{}, ErrUpgradeInProgress
	}
	defer opMu.Unlock()

	m.mu.Lock()
	m.upgrading[id] = true
	delete(m.progress, id)
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.upgrading[id] = false
		delete(m.progress, id)
		m.mu.Unlock()
	}()

	o = o.Resolved()
	var state any
	if hooks.PreHook != nil {
		state = hooks.PreHook(o)
	}
	var res UpgradeResult
	if id == ToolClaudeDesktop {
		progressFn := func(msg string) { m.setProgress(id, msg) }
		var swapState any
		res, swapState = upgradeClaudeDesktop(ctx, o, progressFn, hooks.PreSwapHook)
		if swapState != nil {
			state = swapState
		}
	} else {
		res = UpgradeTool(ctx, o, id)
	}
	if hooks.PostHook != nil {
		hooks.PostHook(o, state, &res)
	}

	post := InspectTool(o, id)
	checkCtx, checkCancel := context.WithTimeout(ctx, 8*time.Second)
	latest, src, checkErr := CheckLatest(checkCtx, o, post)
	checkCancel()

	now := time.Now()
	nowStr := now.UTC().Format(time.RFC3339)

	m.mu.Lock()
	m.local[id] = localSnapshot{Known: true, Installed: post.Installed, Version: post.CurrentVersion}
	cm := m.cache[id]
	if latest != "" {
		cm.LatestVersion = latest
		cm.LatestSource = src
		cm.CheckError = ""
	} else if post.CurrentVersion != "" && (cm.LatestVersion == "" || (res.OK && res.Upgraded && CompareSemver(cm.LatestVersion, post.CurrentVersion) < 0)) {
		cm.LatestVersion = post.CurrentVersion
	} else if checkErr != "" && cm.LatestVersion == "" {
		cm.CheckError = checkErr
	}
	if res.OK && post.CurrentVersion != "" && cm.LatestVersion != "" && CompareSemver(post.CurrentVersion, cm.LatestVersion) >= 0 {
		cm.CheckError = ""
	}
	cm.CheckedAt = nowStr
	cm.CheckedTime = now
	m.cache[id] = cm
	m.checkedAt = nowStr
	cachedLatest := cm.LatestVersion
	cachedSource := cm.LatestSource
	m.mu.Unlock()

	if res.OK && !res.Upgraded && post.CurrentVersion != "" && cachedLatest != "" {
		if CompareSemver(post.CurrentVersion, cachedLatest) < 0 {
			if post.InstallMethod == MethodHomebrew {
				res.Message = fmt.Sprintf("%s 本机 Homebrew 通道仍停留在 %s（远端最新 %s），本地索引可能未更新，请先在终端运行 brew update 后重试", post.Name, post.CurrentVersion, cachedLatest)
			} else {
				res.Message = fmt.Sprintf("%s 升级后仍为 %s（远端最新 %s），可能是包源/镜像缓存尚未同步，请稍后重试", post.Name, post.CurrentVersion, cachedLatest)
			}
		} else if cachedSource != "" {
			res.Message = fmt.Sprintf("%s（%s 通道）已是最新版本 %s", post.Name, cachedSource, post.CurrentVersion)
		}
	}

	return res, nil
}
