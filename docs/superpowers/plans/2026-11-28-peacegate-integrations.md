# PeaceGate v0.3.0：品牌升级 + 多 AI 域包 + 工作台一键接入

## 目标
1. 品牌 PeaceClaude → **PeaceGate（安门）**，双轨兼容：`~/.peaceclaude/`、端口 18897/18898/18899、LaunchAgent、`peaceclaude`/`pclaude` 命令与 `/peaceclaude.pac` 全部保留；新增 `peacegate`/`pgate`、`/peacegate.pac`、`PeaceGate.app`。
2. 多 AI 安全域包（`internal/policy/packs.go`）：claude(必选) / openai / antigravity / cursor，`shield.enabled_provider_packs` 控制，PAC、网关策略、原生浏览器护航与企业直连防穿透共用同一来源。
3. 一键接入引擎（`internal/integrations/`）：Orca（profile-state.db settings 域）、T3 Code（~/.t3/userdata/settings.json providerInstances）、全机 Claude CLI（~/.local/bin/claude wrapper + 停用 ~/.cac）；检测 / 备份 / 接入 / 读回校验 / 回滚 / 切号同步。
4. Daemon API：`/api/providers[/update]`、`/api/integrations[/apply|rollback|sync-profile|settings]`、`/peacegate.pac`；CLI：`peacegate providers|integrate`；Web UI 新页「工作台接入」。

## 约束
- 零第三方依赖；Orca SQLite 通过系统 `sqlite3` CLI（hex 读 + readfile 写），不引入 CGO。
- 所有测试在 `t.TempDir()` / TMP_HOME 沙盒中执行，不触碰真实 Orca / T3 Code 或用户日常隔离档案。
- 不写入真实 IP / 邮箱 / 上游密码。
- 改源码重装后主动重启后台网关并验证 gate.open / direct_leaks_count。

## 验收
- `go test -race ./...`、`scripts/regression-test.sh` 全绿。
- `peacegate integrate status --json` 在真实宿主机只读识别 Orca / T3 Code / Claude CLI。
- Web UI `#integrations` 亮/暗截图人工核查。
