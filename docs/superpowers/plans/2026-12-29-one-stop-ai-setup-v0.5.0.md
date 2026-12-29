# PeaceClaude v0.5.0 — AI 产品一站式下载与配置中心实施计划

- **目标**：为 Claude、GPT·Codex、Google Antigravity、Cursor 四大 AI 产品提供一站式自动检测、官方源签名校验直装、配套 CLI 安装、安全域包/隔离目录/隐私开关/智能浏览器路由/工作台联动编排，并通过实时分步进度面板持续反馈状态。
- **原则**：
  - 零改包、零篡改、严格官方源域名与协议白名单（HTTPS）；
  - 可选 SHA-256 强制校验与 macOS `codesign` TeamIdentifier 归属核验；
  - 沙盒保护：`HomeDir` 非真实宿主目录时绝不写入 `/Applications` 或修改真实系统默认浏览器；
  - 已安装组件自动跳过下载，失败步骤支持单独重试；
  - 绝不代输账号密码或绕过任何服务条款。

## 官方分发源白名单

| 产品 | 桌面端 App | 清单源 | 下载域名白名单 | Bundle ID / Team ID |
|---|---|---|---|---|
| `claude` | `Claude.app` | `downloads.claude.ai/releases/darwin/universal/RELEASES.json` | `downloads.claude.ai` | `com.anthropic.claudefordesktop` / `Q6L2SF6YDW` |
| `codex` | `ChatGPT.app` | `formulae.brew.sh/api/cask/chatgpt.json` | `persistent.oaistatic.com` | `com.openai.codex` / `2DC432GLL2`（仅 Apple Silicon） |
| `antigravity` | `Antigravity.app` | `formulae.brew.sh/api/cask/antigravity.json` | `storage.googleapis.com`（`/antigravity-public/`） | `com.google.antigravity` / `EQHXZ8M8AV` |
| `cursor` | `Cursor.app` / `Grok Build.app` | `www.cursor.com/api/download` | `downloads.cursor.com` | `com.todesktop.230313mzl4w4u92` / `VDXQ22DGB9` |

## API 契约

- `GET /api/onestop/catalog`：返回 4 个产品的桌面端、CLI、域包、隔离目录、隐私开关与路由就绪态；
- `GET /api/onestop/status`：返回当前/最近一次一站式任务快照（进度%、分步状态、耗时、脱敏日志）；
- `POST /api/onestop/start`（CSRF 保护）：启动多选产品与可勾选环节的异步编排任务；
- `POST /api/onestop/cancel`（CSRF 保护）：取消运行中的任务；
- `POST /api/onestop/retry`（CSRF 保护）：仅重试上次任务中 `failed` / `needs_action` 的步骤。

## 双入口交互

1. **总览与引导 & 30 秒向导成功页**：顶部新增「⚡ 一站式配置 AI 产品」按钮，向导成功页新增直达入口；
2. **AI 产品与工作台**：矩阵头部新增统一入口，4 张产品卡均展示桌面端状态徽章与「⚡ 一键安装并配置」/「补全 / 检查配置」按钮。

## 任务清单

- [x] 新增 `internal/onestop/`（`types.go`、`installer.go`、`manager.go`、`onestop_test.go`）
- [x] 接入 `internal/daemon/onestop_api.go`、`daemon.go`、`api.go`、`products_api.go` 与 `onestop_api_test.go`
- [x] 在 `scripts/regression-test.sh` 新增 `# 16n.` 一站式 API / CSRF / 编排回归门禁
- [x] 新增前端统一弹窗 `#onestop-setup-modal` 与双入口联动，修复 `#btn-guide-refresh` 顺手刷 `accountsData`
- [x] 完成单测、回归、`make install` 重装重启与 `ego-browser` 3 张实机截图亲眼核查
- [x] 升级版本至 `v0.5.0`，同步官网 `latest.json`/`install.sh`/`index.html`/`app.js`、README 与 `CONTEXT.md`
- [x] 跨平台打包 8 份安装包 + `SHA256SUMS.txt`，推送 `main` 与 `v0.5.0` 并发布 GitHub Release
- [x] 验证 Release 9 份资产 HTTP 200、GitHub Pages 部署成功、本机升级至 `0.5.0`
