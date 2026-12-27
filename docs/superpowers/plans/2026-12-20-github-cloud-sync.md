# GitHub 账号与零后端加密多机同步实现计划

## 目标与定位
为 **PeaceClaude** 增加终端用户账号能力（基于 **GitHub OAuth Device Flow / `gh` CLI / PAT** 登录，零自建后端、零第三方 Go 依赖）与基于用户本人 **GitHub 私有仓库（`peaceclaude-sync`）** 的多机加密同步引擎：
- 多台物理设备登录同一 GitHub 账号后，共享同一套 **Profile 隔离档案**元数据与真实应用层身份 ID（`.claude.json` 的 `machineID` / `userID` 与 Desktop 的 `ant-did`）；
- 通过 **PBKDF2-SHA256 (600,000 次迭代) + AES-256-GCM** 本地端到端加密（E2EE）同步上游静态代理凭据与 CLI OAuth 凭据；
- 自动采集并汇总名下所有设备的环境检测快照（OS、版本、出口 IP、门禁、飞连/Clash、PAC/pf、CLI 版本）与跨机差异诊断；
- 通过活跃设备软租约（`locks/<profile>.json`）防止多机同时使用同一 Profile 造成 OAuth Refresh Token 互踢或并发风控。

## 三层同步边界（Hard Constraints）
1. **明文控制面（私有仓库）**：
   - `manifest.json`（协议版本、E2EE Canary 校验密文、仓库元数据）
   - `devices/<host_id>.json`（各机环境检测快照、活跃 Profile、出口 IP 与门禁状态）
   - `profiles/<name>/meta.json`（档案名、昵称、时区、语言、预期 IP、逻辑及应用层指纹）
   - `locks/<profile>.json`（当前持有设备软租约）
   - `rules/<item>`（可选同步的 `shared-rules/` 安全文本文件，单文件 ≤ 256KB）
2. **端到端加密金库（PBKDF2-SHA256 + AES-256-GCM，AAD 绑定文件路径）**：
   - `vault/upstream.enc.json`（上游静态代理模式、地址、账密、备用上游）
   - `vault/profiles/<name>-cli.enc.json`（Claude CLI `.credentials.json` 标准化 JSON）
3. **严禁上传（仅留本地）**：
   - `desktop-data/Cookies`、`browser-profile/`、`oauth:tokenCache`（绑定本机 Keychain/DPAPI，跨机不可解且体积庞大）
   - 审计/抓包日志（`logs/*.jsonl`）、`.env`、私钥与临时文件
4. **硬安全门禁**：
   - 仓库必须为 **Private**；检测到 `private == false` 立即硬拒绝一切读写；
   - `go.mod` 保持 **0 外部第三方依赖**（纯 Go 1.25 标准库）；
   - 所有控制面写接口强制 `withCSRF`；Token、主口令、上游密码、OAuth Token 绝不出现在状态 API 响应、日志或 CLI stdout；
   - GitHub API 请求默认优先复用本地 PeaceClaude 代理，不可达时优雅回退直连。

## E2EE 加密信封规范 (`VaultEnvelope`)
```json
{
  "version": 1,
  "alg": "PBKDF2-SHA256-AES-256-GCM",
  "kdf_iter": 600000,
  "salt_b64": "...",
  "nonce_b64": "...",
  "aad": "vault/upstream.enc.json",
  "ciphertext_b64": "...",
  "updated_at": "2026-12-20T10:00:00Z",
  "updated_by_host": "host-xxxx"
}
```

## 控制面 API 列表
- `GET  /api/cloud/status`
- `POST /api/cloud/auth/device/start`
- `POST /api/cloud/auth/device/poll`
- `POST /api/cloud/auth/gh-cli`
- `POST /api/cloud/auth/pat`
- `POST /api/cloud/auth/logout`
- `POST /api/cloud/repo/setup`
- `POST /api/cloud/vault/unlock`
- `POST /api/cloud/vault/lock`
- `POST /api/cloud/sync`
- `POST /api/cloud/lease/claim`
- `POST /api/cloud/device/remove`

## 验收清单
- [x] 步骤 1：计划文档、配置结构与 Profile 应用层身份模型及单测
- [x] 步骤 2：零依赖 `internal/cloudsync` 包（crypto / types / store / github / engine / 双机端到端模拟单测）
- [x] 步骤 3：守护进程 API、后台同步循环、`account` CLI 与 API 单测
- [x] 步骤 4：控制台前端「账号与多机同步」页面、多账号租约提示与 `CONTEXT.md`
- [x] 步骤 5：`node --check`、Linux/Windows 跨平台构建、全仓无缓存单测、重装重启及 `ego-browser` 实景截图验收
