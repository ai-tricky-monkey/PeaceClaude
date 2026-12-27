package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"peaceclaude/internal/cloudsync"
	"peaceclaude/internal/config"
	"peaceclaude/internal/launcher"
)

func cloudDaemonRequest(cfg *config.Config, method, path string, body any) ([]byte, int, error) {
	if alive, _ := launcher.DaemonHealth(cfg); !alive {
		return nil, 0, errors.New("PeaceClaude 守护进程未运行，请先执行 `peaceclaude service start` 或打开 PeaceClaude.app")
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, cfg.ControlURL()+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", cfg.ControlURL())
	client := &http.Client{Timeout: 65 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return out, resp.StatusCode, err
}

func printCloudError(out []byte, code int) error {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(out, &e) == nil && strings.TrimSpace(e.Error) != "" {
		return errors.New(e.Error)
	}
	return fmt.Errorf("请求失败 (HTTP %d)", code)
}

func cmdAccount(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Print(`用法: peaceclaude account <子命令> [参数]

子命令:
  status [--json]                            查看 GitHub 登录态、E2EE 保险箱与多设备摘要
  login [--device] [--repo NAME]             使用 GitHub 一键授权登录（默认，内置官方 OAuth App，免 API Key）
  login --gh [--repo NAME] [--device-name N] 复用本机 gh auth 登录并自动绑定私有仓库
  login --pat [--repo NAME] [--device-name N] 使用 GitHub PAT 登录（从 PEACECLAUDE_GH_TOKEN 或 stdin 读取）
  logout                                     退出当前 GitHub 同步会话（不删除云端仓库）
  unlock [--persist]                         输入 E2EE 主口令解锁（从 PEACECLAUDE_VAULT_PASSPHRASE 或 stdin 读取）
  lock                                       锁定内存中的 E2EE 保险箱密钥
  sync [--push|--pull] [--claim] [--json]    执行多机状态、应用层 ID 与加密金库同步
  devices [--json]                           列出名下所有设备与环境差异诊断
  claim <profile>                            将指定 Profile 的活跃租约接管到本机
`)
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch sub {
	case "status":
		fs := flag.NewFlagSet("account status", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "输出 JSON")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		out, code, err := cloudDaemonRequest(cfg, http.MethodGet, "/api/cloud/status", nil)
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		if *asJSON {
			fmt.Println(string(out))
			return nil
		}
		var st cloudsync.CloudStatus
		if err := json.Unmarshal(out, &st); err != nil {
			return err
		}
		if !st.Auth.LoggedIn {
			fmt.Printf("状态: 未登录 GitHub\n本机: %s (%s)\n提示: 运行 `peaceclaude account login --gh` 或打开控制台「账号与多机同步」登录。\n", st.DeviceName, st.HostID)
			return nil
		}
		vault := "已锁定"
		if st.VaultUnlocked {
			vault = "已解锁"
		}
		fmt.Printf("账号: @%s (%s)\n仓库: %s/%s (private=%t)\n本机: %s (%s)\n金库: %s | 设备数: %d | 差异告警: %d\n",
			st.Auth.Login, st.Auth.AuthMethod, st.Auth.RepoOwner, st.Auth.RepoName, st.Auth.RepoPrivate,
			st.DeviceName, st.HostID, vault, len(st.Devices), len(st.EnvDiffs))
		if !st.LastSyncAt.IsZero() {
			fmt.Printf("上次同步: %s\n", st.LastSyncAt.Local().Format("2006-01-02 15:04:05"))
		}
		return nil

	case "login":
		fs := flag.NewFlagSet("account login", flag.ContinueOnError)
		useGH := fs.Bool("gh", false, "复用本机 gh CLI 登录态")
		usePAT := fs.Bool("pat", false, "使用 PAT 登录")
		useDev := fs.Bool("device", false, "使用 GitHub Device Flow 登录")
		clientID := fs.String("client-id", "", "GitHub OAuth App Client ID")
		repoName := fs.String("repo", "", "私有仓库名（默认 peaceclaude-sync）")
		repoOwner := fs.String("owner", "", "仓库 Owner（默认当前 GitHub 用户）")
		devName := fs.String("device-name", "", "本机显示名")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if !*useGH && !*usePAT && !*useDev {
			*useDev = true
		}
		switch {
		case *useGH:
			out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/auth/gh-cli", map[string]any{
				"repo_owner":  *repoOwner,
				"repo_name":   *repoName,
				"device_name": *devName,
			})
			if err != nil {
				return err
			}
			if code >= 400 {
				return printCloudError(out, code)
			}
			var st cloudsync.CloudStatus
			_ = json.Unmarshal(out, &st)
			fmt.Printf("已通过 gh CLI 登录 @%s，私有同步仓库: %s/%s\n", st.Auth.Login, st.Auth.RepoOwner, st.Auth.RepoName)
			return nil
		case *usePAT:
			tok := strings.TrimSpace(os.Getenv("PEACECLAUDE_GH_TOKEN"))
			if tok == "" {
				fmt.Fprint(os.Stderr, "请输入 GitHub PAT（将不会回显/不会写入日志）: ")
				var buf [512]byte
				n, _ := os.Stdin.Read(buf[:])
				tok = strings.TrimSpace(string(buf[:n]))
			}
			out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/auth/pat", map[string]any{
				"token":       tok,
				"repo_owner":  *repoOwner,
				"repo_name":   *repoName,
				"device_name": *devName,
			})
			if err != nil {
				return err
			}
			if code >= 400 {
				return printCloudError(out, code)
			}
			var st cloudsync.CloudStatus
			_ = json.Unmarshal(out, &st)
			fmt.Printf("已登录 @%s，私有同步仓库: %s/%s\n", st.Auth.Login, st.Auth.RepoOwner, st.Auth.RepoName)
			return nil
		case *useDev:
			out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/auth/device/start", map[string]any{
				"client_id":   *clientID,
				"repo_name":   *repoName,
				"device_name": *devName,
			})
			if err != nil {
				return err
			}
			if code >= 400 {
				return printCloudError(out, code)
			}
			var pf cloudsync.PendingDeviceFlow
			_ = json.Unmarshal(out, &pf)
			fmt.Printf("请在浏览器打开: %s\n并输入一次性授权码: %s\n正在等待授权确认...\n", pf.VerificationURI, pf.UserCode)
			wait := time.Duration(pf.IntervalSec+1) * time.Second
			if wait < 6*time.Second {
				wait = 6 * time.Second
			}
			deadline := pf.ExpiresAt
			for time.Now().Before(deadline) {
				time.Sleep(wait)
				pOut, pCode, pErr := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/auth/device/poll", map[string]any{})
				if pErr != nil {
					return pErr
				}
				var res struct {
					Authorized    bool   `json:"authorized"`
					State         string `json:"state"`
					RetryAfterSec int    `json:"retry_after_sec"`
					IntervalSec   int    `json:"interval_sec"`
					Error         string `json:"error"`
				}
				_ = json.Unmarshal(pOut, &res)
				if res.Authorized {
					fmt.Println("GitHub 设备授权成功！已绑定私有同步仓库。")
					return nil
				}
				if pCode >= 400 {
					return errors.New(res.Error)
				}
				if res.RetryAfterSec > 0 {
					wait = time.Duration(res.RetryAfterSec) * time.Second
				} else if res.IntervalSec > 0 {
					wait = time.Duration(res.IntervalSec+1) * time.Second
				}
			}
			return errors.New("设备授权等待超时")
		default:
			return errors.New("请指定登录方式: --gh | --pat | --device")
		}

	case "logout":
		out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/auth/logout", map[string]any{})
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		fmt.Println("已退出 GitHub 云同步会话（云端私有仓库数据已保留）。")
		return nil

	case "unlock":
		fs := flag.NewFlagSet("account unlock", flag.ContinueOnError)
		persist := fs.Bool("persist", false, "在本地 0600 配置文件中记住派生密钥")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		pass := strings.TrimSpace(os.Getenv("PEACECLAUDE_VAULT_PASSPHRASE"))
		if pass == "" {
			fmt.Fprint(os.Stderr, "请输入 E2EE 保险箱主口令: ")
			var buf [512]byte
			n, _ := os.Stdin.Read(buf[:])
			pass = strings.TrimSpace(string(buf[:n]))
		}
		out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/vault/unlock", map[string]any{
			"passphrase":  pass,
			"persist_key": *persist,
		})
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		fmt.Println("E2EE 加密保险箱已解锁。")
		return nil

	case "lock":
		out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/vault/lock", map[string]any{})
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		fmt.Println("E2EE 加密保险箱已锁定。")
		return nil

	case "sync":
		fs := flag.NewFlagSet("account sync", flag.ContinueOnError)
		push := fs.Bool("push", false, "仅推送本机到云端")
		pull := fs.Bool("pull", false, "仅从云端拉取到本机")
		claim := fs.Bool("claim", false, "同时将当前活跃 Profile 租约切至本机")
		asJSON := fs.Bool("json", false, "输出 JSON")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		dir := "both"
		if *push && !*pull {
			dir = "push"
		} else if *pull && !*push {
			dir = "pull"
		}
		out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/sync", map[string]any{
			"direction":    dir,
			"claim_active": *claim,
		})
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		if *asJSON {
			fmt.Println(string(out))
			return nil
		}
		var res struct {
			Report          *cloudsync.SyncReport `json:"report"`
			UpstreamApplied bool                  `json:"upstream_applied"`
		}
		_ = json.Unmarshal(out, &res)
		if res.Report != nil {
			fmt.Printf("同步完成 (%s · %s)\n设备数: %d | 推送档案: %v | 拉取档案: %v | 上游金库: %s | 租约数: %d\n",
				res.Report.Direction, res.Report.RepoFullName, res.Report.DevicesCount,
				res.Report.ProfilesPushed, res.Report.ProfilesPulled, res.Report.UpstreamSynced, res.Report.LeasesCount)
			for _, w := range res.Report.Warnings {
				fmt.Printf("  [提醒] %s\n", w)
			}
		}
		return nil

	case "devices":
		fs := flag.NewFlagSet("account devices", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "输出 JSON")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		out, code, err := cloudDaemonRequest(cfg, http.MethodGet, "/api/cloud/status", nil)
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		var st cloudsync.CloudStatus
		if err := json.Unmarshal(out, &st); err != nil {
			return err
		}
		if *asJSON {
			printJSON(map[string]any{"devices": st.Devices, "env_diffs": st.EnvDiffs})
			return nil
		}
		if len(st.Devices) == 0 {
			fmt.Println("暂无已同步设备，请先运行 `peaceclaude account sync`。")
			return nil
		}
		for _, d := range st.Devices {
			mark := " "
			if d.HostID == st.HostID {
				mark = "*"
			}
			fmt.Printf("%s %s (%s/%s · v%s) · IP=%s · 档案=%s\n",
				mark, d.DeviceName, d.OS, d.Arch, d.AppVersion, d.Env.EgressIP, d.ActiveProfile)
		}
		for _, diff := range st.EnvDiffs {
			fmt.Printf("  [%s] %s — %s\n", diff.Severity, diff.Title, diff.Detail)
		}
		return nil

	case "claim":
		if len(rest) == 0 {
			return errors.New("用法: peaceclaude account claim <profile>")
		}
		out, code, err := cloudDaemonRequest(cfg, http.MethodPost, "/api/cloud/lease/claim", map[string]any{
			"profile": rest[0],
		})
		if err != nil {
			return err
		}
		if code >= 400 {
			return printCloudError(out, code)
		}
		fmt.Printf("已将档案 %s 的活跃设备租约接管到本机。\n", rest[0])
		return nil

	default:
		return fmt.Errorf("未知 account 子命令 %q（运行 `peaceclaude account --help` 查看用法）", sub)
	}
}
