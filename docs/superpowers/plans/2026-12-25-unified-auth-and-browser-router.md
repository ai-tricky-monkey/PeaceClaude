# PeaceClaude 全栈登录融合与 macOS 智能浏览器路由计划

## 目标
一步到位落地第 1 + 2 + 3 层登录与浏览器路由融合能力，消除隔离浏览器 / Claude Desktop / Claude CLI 登录割裂、Desktop `session_stale_relogin` 隐性掉线及默认浏览器外链漏 IP 问题：
1. **第 1 层（三端登录态健康感知）**：识别 `Desktop`（含 `oauth:staleSessionLatch` 检测）、`CLI`（Keychain / `.credentials.json` 过期时间）与 `隔离 Web` 三端状态，高亮告警并将按钮文案精准更正为「隔离 Web 浏览器」。
2. **第 2 层（临时 PAC 护航 + CLI 自动进隔离 Chrome + 剪贴板 OAuth 承接）**：一键临时开启系统 PAC（5 分钟或 `oauth:staleSessionLatch` 消除自动还原）、CLI 启动环境自动注入 `BROWSER` 与 `open` 垫片将 AI OAuth 链接导向隔离 Chrome、支持一键承接剪贴板 OAuth 链接进隔离 Chrome。
3. **第 3 层（macOS 智能浏览器路由）**：`PeaceClaude.app` 声明 `http`/`https`/`peaceclaude` URL Scheme，作为可选默认浏览器拦截 AI/OAuth 链接进对应隔离 Chrome，其余所有日常链接显式 `-b <bundle_id>` 无缝转交给 Dia / Arc / Chrome / Safari 等原浏览器，内置防自递归死循环硬守卫与卸载自动还原。

## 硬约束
- `go.mod` 保持 `go 1.25.0` 纯标准库，0 外部第三方依赖；
- Fallback 浏览器绝不允许为 `com.peaceclaude.launcher.app`，派发非 AI 链接绝不调用裸 `open <url>`；
- 路由记录强制剥离 query 与 fragment，绝不记录 OAuth `code` / `state` / Token；
- 所有控制面写接口强制 `withCSRF`；
- 测试与验证阶段绝不修改用户真实默认浏览器（Dia）、绝不强杀正在运行的隔离 Chrome 或 Claude Desktop、绝不执行 `git commit` / `git push`。

## 验收清单
- [x] 步骤 1：配置模型、三端登录态健康感知（含 `oauth:staleSessionLatch` 检测）及单测
- [x] 步骤 2：macOS 智能浏览器路由引擎、`RouteHistory` 脱敏队列、防递归守卫及单测
- [x] 步骤 3：CLI `BROWSER`/`open` 垫片、`Info.plist` `CFBundleURLTypes`、`app_macos.swift` URL Router 及单测
- [x] 步骤 4：守护进程 `/api/router/*` 与 `/api/auth/*` 端点、临时 PAC 护航、CLI `route-url`/`router`、卸载自动还原及单测
- [x] 步骤 5：前端全局临时护航倒计时条、多账号三端微状态灯与修复条、网络与策略「智能浏览器路由」卡片及 `CONTEXT.md`
- [x] 步骤 6：`node --check`、跨平台构建、目标包全绿测试、重装重启客户端及 `ego-browser` 实景截图验收
