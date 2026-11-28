# Feishu Shell Bridge

**把电脑的终端，装进飞书聊天窗口。**

不在电脑旁边，也能查看编译进度、管理文件、执行命令，或者中断一项跑得太久的任务。只需打开飞书，找到自己的机器人，像使用本地终端一样发送 Shell 命令。

Feishu Shell Bridge 是一个独立的 Go 程序。它不接入大语言模型，也不猜测你想做什么，而是直接将授权消息交给本机 Shell，并将终端输出送回飞书。

[下载安装](https://github.com/OrekiDawson/Feishu-Shell-Bridge/releases) · [中文安装指南](INSTALL.zh-CN.md) · [English installation guide](INSTALL.en.md) · [平台支持情况](docs/platform-support.md) · [报告问题](https://github.com/OrekiDawson/Feishu-Shell-Bridge/issues)

[![原生平台测试](https://github.com/OrekiDawson/Feishu-Shell-Bridge/actions/workflows/native-platforms.yml/badge.svg)](https://github.com/OrekiDawson/Feishu-Shell-Bridge/actions/workflows/native-platforms.yml)

> 项目目前处于早期开发阶段。下载前请查看发布说明和平台支持情况；构建通过并不代表已经完成安装或实际使用验收。

## 为什么做这个工具？

假设你让家里的电脑编译一个项目，出门后想看看它是否已经完成。通常需要打开 SSH 客户端、连接远程桌面，或者再搭建一套远程访问服务。

但如果你平时就用飞书，为什么不能直接给电脑发一条消息？

这个项目尝试把远程终端缩减为一件简单的事：**发出命令，收到输出。**

- 不需要 AI，不消耗模型 API Token。
- 不依赖 SSH 服务、BotMux 或数据库。
- 使用飞书官方 WebSocket 长连接，无需暴露公网入站端口。
- 保留 Shell 会话，不必为每条命令重新启动一个终端。
- 支持扫码注册机器人，并提供手动配置方式。

它不是另一个 AI 编程助手，也不是 SSH 的安全协议替代品，更不提供图形远程桌面。它就是连接飞书消息与本机终端的一座桥。

## 使用起来是什么样的？

下面是预期交互的示意，而非真实测试截图。实际返回内容取决于你的操作系统和 Shell。

```text
你：pwd
机器人：/home/user

你：cd projects
你：pwd
机器人：/home/user/projects

你：git status --short
机器人： M README.md

你：/status
机器人：返回当前终端的状态信息
```

普通消息作为终端输入发送；带有特定斜杠的管理命令由桥接程序处理。

| 命令 | 用途 |
|---|---|
| `/help` | 查看内置命令 |
| `/new` | 创建新的终端会话 |
| `/stop` | 向当前终端发送中断请求 |
| `/status` | 查看终端状态 |
| `/reset` | 重建终端会话 |
| `/eof` | 向终端发送 EOF 控制输入 |

当前版本对长任务输出、交互式终端以及部分平台的中断行为仍需完善，不能保证所有全屏 TUI 程序正常使用。

## 它是怎样工作的？

```mermaid
flowchart LR
    U["你的飞书客户端"] <--> F["飞书机器人"]
    F <-->|WebSocket / API| B["Feishu Shell Bridge"]
    B <-->|终端输入与输出| S["本机 Shell"]
```

桥接程序运行在你希望管理的设备上。它主动连接飞书，接收消息、校验发送者身份，并通过 PTY（伪终端）或 Windows ConPTY 与本机 Shell 通信。

设备需要保持运行，并能访问飞书服务。电脑关机、程序退出或网络中断时，聊天窗口不会凭空变成一台在线终端。

## 下载与安装

请先查看 [GitHub Releases](https://github.com/OrekiDawson/Feishu-Shell-Bridge/releases)。如果尚无适合你的版本，可以从源码构建，或等待对应平台通过验收。

以下是主要平台的**目标分发方式**，不表示所有安装包已经发布。

| 平台 | 目标安装方式 |
|---|---|
| Linux | DEB、RPM、APK、AppImage、TAR.GZ 等 |
| Windows | EXE 安装器、MSI、便携 ZIP |
| macOS | DMG 内的 PKG 安装器 |
| Android（Termux） | Termux 专用 DEB、原生二进制 |
| 鸿蒙电脑 | HNP / HAP 等原生产物，实验性 |
| NAS、路由器、BSD 及其他系统 | 对应平台软件包或便携版本，实验性 |

安装包及启动服务的具体步骤见 [中文安装指南](INSTALL.zh-CN.md)。实际支持的架构、测试结果和限制见 [平台支持情况](docs/platform-support.md)。

### 第一次连接飞书

在 Linux 或 macOS 的终端中运行以下命令。Windows 可在 PowerShell 7 中运行对应的可执行程序。

为了让安装向导与后续程序使用同一个配置文件，Linux/macOS 示例显式设置配置路径：

```bash
export FEISHU_SHELL_CONFIG="$HOME/.config/feishu-shell-bridge/config.yaml"
feishu-shell-bridge setup
```

安装向导尝试通过飞书的扫码注册流程创建机器人：

1. 用手机扫描终端显示的二维码，完成授权。
2. 等待程序取得应用凭据和创建者身份。
3. 根据向导提示完成机器人能力、事件订阅、长连接及必要的管理员审批。
4. 配置完成后，启动桥接程序：

```bash
feishu-shell-bridge
```

打开飞书中的机器人私聊，先发送一条无副作用的命令，例如 `pwd`，确认连接和身份授权正常。

扫码注册不可用时，可以使用 `feishu-shell-bridge setup --manual` 配置已有应用。国际版 Lark 用户可在安装向导中指定 `--domain lark`，但实际兼容性仍需验证。

### 让它在后台运行

Linux 可使用用户级 systemd 服务，Windows 可使用当前用户的计划任务，macOS 可使用 LaunchAgent。无需为了运行桥接程序而创建 root 守护进程。

后台启动时应保证服务使用正确的配置路径。详细操作以 [安装指南](INSTALL.zh-CN.md) 和对应平台的打包脚本为准。

## 安全与隐私

**授权机器人意味着授权远程命令执行。** 请把它当作一个能够操作本机的终端，而不是普通聊天机器人。

- 仅允许配置中授权的飞书用户通过私聊执行命令，不接受群聊命令。
- 默认以当前用户权限运行，不自动获取管理员或 root 权限。
- 安装向导将 App Secret 单独保存到凭据文件；不要将其提交到 Git。
- 命令及终端输出会经过飞书服务，当前程序也会记录收到的命令。不要发送密码、密钥或其他敏感内容。
- 不要将机器人开放给不可信用户，也不要将其配置为多人共享的管理员终端。

若机器人凭据泄露，应立即停止桥接程序、撤销或轮换凭据，并检查受影响设备。

## 不止于桌面电脑

项目采用共享的 Go 核心与平台适配方式，希望在条件允许时把同样的终端体验带到手机、家用 NAS、路由器、开发板和小众 Unix 系统。

但平台数量不是兼容性的证明。我们分别记录源码支持、交叉编译、软件包生成、实际安装、原生运行及飞书连接等状态。

**能编译，不等于能安装；能安装，不等于能正常使用。**

完整清单见 [平台支持情况](docs/platform-support.md)，实验产物以实际发布标记为准。

## 从源码构建

需要 Go 1.27 或兼容的更新版本，以仓库中的 [go.mod](go.mod) 为准。

```bash
git clone https://github.com/OrekiDawson/Feishu-Shell-Bridge.git
cd Feishu-Shell-Bridge
go build -trimpath -o feishu-shell-bridge .
go test ./...
go vet ./...
```

Windows 请使用带有 `.exe` 后缀的输出文件名。

本地终端冒烟测试：

```bash
./feishu-shell-bridge --smoke
```

自动化测试不代替真实飞书连接验收。Windows、macOS 原生测试及其他平台构建结果可在 [GitHub Actions](https://github.com/OrekiDawson/Feishu-Shell-Bridge/actions) 查看。

自动化部署工具可使用 `setup --agent` 获取 NDJSON 格式的安装进度与授权请求，无需解析交互式终端文本。

## 参与开发

欢迎通过 [Issues](https://github.com/OrekiDawson/Feishu-Shell-Bridge/issues) 报告问题、分享设备兼容性或提出改进建议。反馈时请附上操作系统、架构、程序版本和经过脱敏的日志。

提交代码前，请阅读 [AGENTS.md](AGENTS.md) 中的开发及验收规范。新增平台时尤其要区分交叉编译与真实运行证据。

项目授权条款以仓库正式公布的许可证为准；在许可证确定前，请勿将公开源码视为已授予任意使用或再分发的许可。

---

电脑有终端，手机有飞书。中间只差一座桥。
