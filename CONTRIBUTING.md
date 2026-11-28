# 开发与贡献指南

本文面向希望构建、修改或移植 Feishu Shell Bridge 的开发者。普通用户请阅读 [项目首页](README.md)中的安装与配置说明。

## 1. 开始开发

安装仓库 [go.mod](go.mod) 所要求的 Go 工具链（当前为 1.27），以及 Git。平台专用 SDK 仅在对应适配和打包时需要。

```bash
git clone https://github.com/OrekiDawson/Feishu-Shell-Bridge.git
cd Feishu-Shell-Bridge
go build -trimpath -o feishu-shell-bridge .
```

Windows 使用 PowerShell 7，并将输出文件命名为 `feishu-shell-bridge.exe`。修改代码前阅读 [AGENTS.md](AGENTS.md)，其中记录长期开发、权限、验收与发布规则。

## 2. 源码导览

| 文件或目录 | 职责 |
|---|---|
| `main.go` | 程序入口、飞书事件接收及连接管理 |
| `config.go`、`config.example.yaml` | 配置加载及示例 |
| `setup.go`、`registration.go` | 安装向导及扫码注册 |
| `session.go` | Shell 会话与内置命令 |
| `pty_unix.go`、`pty_windows.go` | PTY / ConPTY 平台适配 |
| `transport.go`、`ansi.go` | 消息传输及终端文本处理 |
| `packaging/` | 各平台安装包与服务定义 |
| `scripts/`、`.github/workflows/` | 构建脚本及 CI |
| `platforms.yaml`、`docs/platform-support.md` | 平台支持台账 |

尽量复用平台无关的 Go 业务逻辑。新增系统时，优先补齐平台适配及打包定义，而不是复制飞书通信或会话管理代码。

## 3. 测试与调试

提交之前，根据改动执行必要的测试：

```bash
go test ./...
go vet ./...
go build -trimpath -o feishu-shell-bridge .
./feishu-shell-bridge --smoke
```

Windows 使用 `.\feishu-shell-bridge.exe --smoke`。冒烟测试用于发现本机终端适配问题，不代表已经验证完整飞书交互。

终端相关改动应检查工作目录与环境变量持久性、UTF-8、长任务输出、中断、退出和资源回收。飞书相关改动应检查身份校验、未授权拒绝、消息去重及断线行为。真实扫码与消息收发应在受控测试机器人中进行。

[GitHub Actions](https://github.com/OrekiDawson/Feishu-Shell-Bridge/actions) 提供原生构建与交叉编译记录；新增平台时请分别记录源码支持、编译、打包、安装、运行及飞书连接状态，更新 [平台支持情况](docs/platform-support.md)。

## 4. 自动化配置接口

自动化部署工具可运行：

```bash
feishu-shell-bridge setup --agent
```

该模式以 NDJSON 输出进度、授权请求及成功或失败事件。消费端应处理 `progress`、`action_required`、`completed` 和 `failed`，引导用户完成真实授权，而不是尝试绕过扫码或管理员审批。普通用户无需了解该接口。

测试时使用模拟凭据或独立测试环境。真实 App Secret、Token、授权状态文件及实际用户配置不得进入源码、日志附件或构建产物。

## 5. 平台移植与发布

使用 Go 工具链实际支持的目标组合以及相应原生 SDK。Windows 和 macOS 的核心终端能力应在对应原生运行环境验证；Termux、鸿蒙电脑、NAS 和其他特殊系统必须遵守各自的 ABI、权限及服务机制。

安装包的生成、安装、升级、卸载与运行应独立验证。实验性产物必须如实标记限制、签名及测试状态，不得将交叉编译结果当作运行通过。发布产物应与源码提交对应，并提供 SHA-256 校验值。

## 6. 提交贡献

欢迎通过 [Issues](https://github.com/OrekiDawson/Feishu-Shell-Bridge/issues) 报告问题、分享设备兼容性或提出建议。

报告问题时，请附上系统版本、架构、程序版本、复现步骤、预期结果、实际结果和经过脱敏的日志。提交 PR 时，说明改动目的、影响范围、已执行的验证以及尚未解决的问题。

保持改动聚焦，遵守分支保护及仓库审查要求；不得通过屏蔽测试或虚报状态来完成交付。

项目自有代码及文档采用 [MIT 许可证](LICENSE)。贡献代码时请确保有权按项目许可证提交；引入第三方代码、依赖或素材时，须遵守原许可证、保留适用的版权声明及许可文本，不得将第三方内容直接改称为本项目自有 MIT 内容。
