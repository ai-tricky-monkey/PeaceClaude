package cloudsync

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"peaceclaude/internal/config"
	"peaceclaude/internal/egress"
	"peaceclaude/internal/host"
	"peaceclaude/internal/profile"
	"peaceclaude/internal/version"
)

var safeTokenRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$`)

func isSafeToken(s string) bool {
	return safeTokenRe.MatchString(strings.TrimSpace(s))
}

func writeJSONAtomic0600(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	renamed = true
	return nil
}

// EnsureHostID shares the exact host_identity.json file and schema used by internal/remote.
func EnsureHostID() string {
	idPath := config.HostIdentityPath()
	if raw, err := os.ReadFile(idPath); err == nil {
		var saved struct {
			HostID string `json:"host_id"`
		}
		if json.Unmarshal(raw, &saved) == nil && isSafeToken(saved.HostID) {
			return strings.TrimSpace(saved.HostID)
		}
	}
	buf := make([]byte, 9)
	var id string
	if _, err := rand.Read(buf); err != nil {
		id = fmt.Sprintf("host-%d", time.Now().UnixNano())
	} else {
		id = "host-" + base64.RawURLEncoding.EncodeToString(buf)
	}
	_ = config.EnsureDirs()
	_ = writeJSONAtomic0600(idPath, map[string]string{"host_id": id})
	return id
}

func ResolveDeviceName(cfg *config.Config) string {
	if cfg != nil && strings.TrimSpace(cfg.CloudSync.DeviceName) != "" {
		return strings.TrimSpace(cfg.CloudSync.DeviceName)
	}
	if hn, err := os.Hostname(); err == nil && strings.TrimSpace(hn) != "" {
		return strings.TrimSpace(hn)
	}
	return "workstation"
}

func LoadAuth() (*AuthState, error) {
	raw, err := os.ReadFile(config.CloudSyncAuthPath())
	if err != nil {
		return nil, err
	}
	var a AuthState
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func SaveAuth(a *AuthState) error {
	if a == nil {
		return os.ErrInvalid
	}
	if err := config.EnsureDirs(); err != nil {
		return err
	}
	return writeJSONAtomic0600(config.CloudSyncAuthPath(), a)
}

func ClearAuth() error {
	err := os.Remove(config.CloudSyncAuthPath())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func LoadSyncState() *LocalSyncState {
	raw, err := os.ReadFile(config.CloudSyncStatePath())
	if err != nil {
		return &LocalSyncState{}
	}
	var st LocalSyncState
	if json.Unmarshal(raw, &st) != nil {
		return &LocalSyncState{}
	}
	return &st
}

func SaveSyncState(st *LocalSyncState) error {
	if st == nil {
		return nil
	}
	if err := config.EnsureDirs(); err != nil {
		return err
	}
	return writeJSONAtomic0600(config.CloudSyncStatePath(), st)
}

// EnvInput supplies lightweight host probes so CollectLocalDeviceSnapshot stays fast and testable.
type EnvInput struct {
	HostID             string
	DeviceName         string
	ActiveProfile      string
	Profiles           []string
	Gate               egress.GateSnapshot
	ExpectedIP         string
	UpstreamMode       string
	PAC                host.BrowserPACStatus
	VMProxy            host.VMProxyStatus
	Clash              host.ClashStatus
	CorporateVPNActive bool
	HasClaudeCLI       bool
	HasDesktopApp      bool
	HasLoginBrowser    bool
	CLIVersions        map[string]string
}

func BuildDeviceSnapshot(in EnvInput) DeviceSnapshot {
	hostID := strings.TrimSpace(in.HostID)
	if hostID == "" {
		hostID = EnsureHostID()
	}
	devName := strings.TrimSpace(in.DeviceName)
	if devName == "" {
		devName = ResolveDeviceName(nil)
	}
	profs := append([]string(nil), in.Profiles...)
	sort.Strings(profs)
	egressIP := strings.TrimSpace(in.Gate.LastGood.EgressIP)
	if egressIP == "" {
		egressIP = strings.TrimSpace(in.Gate.LastProbe.EgressIP)
	}
	return DeviceSnapshot{
		HostID:        hostID,
		DeviceName:    devName,
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		AppVersion:    version.Version,
		ActiveProfile: in.ActiveProfile,
		Profiles:      profs,
		Env: DeviceEnvCheck{
			GateOpen:           in.Gate.Open,
			EgressIP:           egressIP,
			EgressCountry:      in.Gate.LastGood.Country,
			EgressCity:         in.Gate.LastGood.City,
			EffectiveTimezone:  in.Gate.EffectiveTimezone,
			EffectiveLanguage:  in.Gate.EffectiveLanguage,
			ExpectedIP:         in.ExpectedIP,
			UpstreamMode:       in.UpstreamMode,
			SystemPACEnabled:   in.PAC.SystemPACEnable,
			PACMatchesPeace:    in.PAC.MatchesPeace,
			PFShieldInstalled:  in.VMProxy.PeacePFAnchorExists || in.VMProxy.LegacyPFAnchorExists,
			ClashDetected:      in.Clash.Available,
			CorporateVPNActive: in.CorporateVPNActive,
			HasClaudeCLI:       in.HasClaudeCLI,
			HasDesktopApp:      in.HasDesktopApp,
			HasLoginBrowser:    in.HasLoginBrowser,
			CLIVersions:        in.CLIVersions,
		},
		UpdatedAt: time.Now().UTC(),
	}
}

// ComputeEnvDiffs compares the local workstation against peer snapshots and surfaces actionable warnings.
func ComputeEnvDiffs(local DeviceSnapshot, peers []DeviceSnapshot) []EnvDiffItem {
	var diffs []EnvDiffItem
	if local.Env.CorporateVPNActive {
		diffs = append(diffs, EnvDiffItem{
			Severity: "warn",
			Code:     "corp_vpn",
			Title:    "本机检测到企业 VPN（如飞连）活动",
			Detail:   "网络切换可能触发 Chromium ERR_NETWORK_CHANGED；隔离浏览器 v1.2.0 护盾已支持自动退避重载，建议确认物理口绕行正常。",
			HostID:   local.HostID,
		})
	}
	if !local.Env.PACMatchesPeace {
		diffs = append(diffs, EnvDiffItem{
			Severity: "info",
			Code:     "pac_missing",
			Title:    "本机系统浏览器 PAC 未绑定 PeaceClaude",
			Detail:   "隔离浏览器与隔离 Desktop 仍受保护，如需保护日常浏览器请开启系统 PAC。",
			HostID:   local.HostID,
		})
	}
	if runtime.GOOS == "darwin" && !local.Env.PFShieldInstalled {
		diffs = append(diffs, EnvDiffItem{
			Severity: "info",
			Code:     "pf_missing",
			Title:    "本机尚未安装内核 pf 防直连护盾",
			Detail:   "可在「安全检测」中一键安装 pf 护盾以防止宿主机进程直连泄漏。",
			HostID:   local.HostID,
		})
	}

	localIP := strings.TrimSpace(local.Env.EgressIP)
	for _, peer := range peers {
		if peer.HostID == local.HostID {
			continue
		}
		peerIP := strings.TrimSpace(peer.Env.EgressIP)
		if localIP != "" && peerIP != "" && localIP != peerIP {
			diffs = append(diffs, EnvDiffItem{
				Severity: "warn",
				Code:     "egress_ip_mismatch",
				Title:    fmt.Sprintf("出口 IP 与设备「%s」不一致", peer.DeviceName),
				Detail:   fmt.Sprintf("本机当前出口 %s，远端设备 %s 为 %s；同一账号在不同出口 IP 下切换可能触发风控，请同步并解锁上游代理配置。", localIP, peer.DeviceName, peerIP),
				HostID:   peer.HostID,
			})
		}
		if peer.OS != "" && local.OS != "" && peer.OS != local.OS {
			diffs = append(diffs, EnvDiffItem{
				Severity: "info",
				Code:     "os_mismatch",
				Title:    fmt.Sprintf("与设备「%s」跨操作系统（%s / %s）", peer.DeviceName, local.OS, peer.OS),
				Detail:   "跨平台浏览器 UA/TLS/硬件指纹天然不同，已通过静态出口 IP 与应用层 ID（machineID / ant-did）尽量保持一致。",
				HostID:   peer.HostID,
			})
		}
		if peer.Env.CorporateVPNActive {
			diffs = append(diffs, EnvDiffItem{
				Severity: "info",
				Code:     "corp_vpn",
				Title:    fmt.Sprintf("远端设备「%s」检测到企业 VPN", peer.DeviceName),
				Detail:   "若该设备出现代理波动或系统 PAC 被关闭，请在对应设备检查物理口绕行与 PAC 状态。",
				HostID:   peer.HostID,
			})
		}
	}
	return diffs
}

func localProfilesAsNames(cfg *config.Config) []string {
	list, err := profile.List(cfg)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(list))
	for _, p := range list {
		names = append(names, p.Name)
	}
	sort.Strings(names)
	return names
}
