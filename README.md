# Feishu Shell Bridge

独立、轻量的飞书私聊 Shell 转发工具：消息直接进入本机持久终端，终端输出分段返回飞书。不使用 AI、BotMux、数据库、HTTP 公网回调或入站端口。

## Fedora/Linux 快速开始

1. 运行 `feishu-shell-bridge setup`。向导调用飞书真实 Scan-to-Create device-code 接口，终端显示注册二维码和 `verification_url`；手机扫码授权后，程序自动轮询并获取 App ID、App Secret、创建者 open_id。Secret 单独保存为 600 权限凭据文件。
2. 向导生成配置指南，列出机器人能力、最小权限 `im:message.p2p_msg:readonly` / `im:message:send_as_bot`、`im.message.receive_v1` 和 WebSocket 长连接配置。飞书接口无法代替管理员审批时，向导不会伪报成功。
3. Agent 模式：`feishu-shell-bridge setup --agent`。stdout 每行一个 NDJSON 事件，包含 `progress`、`action_required`（`verification_url`、`user_code`）和 `completed`/`failed`；授权期间后台持续轮询，并以 `.registration-state.json` 支持恢复。
4. 手动降级：`feishu-shell-bridge setup --manual`；也可以复制 `config.example.yaml`。运行：`FEISHU_SHELL_CONFIG=$PWD/config.yaml ./feishu-shell-bridge`。

只接受授权 open_id 的私聊；群聊、机器人消息和未授权用户均被忽略。`/help`、`/new`、`/stop`、`/status`、`/reset`、`/eof` 为内置命令。

## 安装为用户服务

`make install` 会安装到 `~/.local/bin`，并写入 `~/.config/systemd/user/feishu-shell-bridge.service`；随后执行 `systemctl --user daemon-reload && systemctl --user enable --now feishu-shell-bridge`。服务只会在 `config.yaml` 已存在且凭据有效时正常连接。

Windows 使用 `packaging/windows/install-task.ps1` 注册当前用户计划任务；macOS 使用 `packaging/macos/com.oreki.feishu-shell-bridge.plist`，替换路径后加载。

## 构建

需要 Go 1.27+。`CGO_ENABLED=0 go build -trimpath -o feishu-shell-bridge .`。`--smoke` 运行本机 PTY/ConPTY、UTF-8、长任务和 Ctrl+C 检查。GitHub Actions 将交叉编译与 Windows/macOS 原生 runner 测试分开，并构建 DEB/RPM/APK/AppImage/TAR.GZ、PKG/DMG、Windows EXE/MSI/ZIP。

## Experimental targets

实验发布位于 `packaging/experimental/`，不会进入稳定版推荐下载列表。Termux 使用 Android/Bionic 目标和独立 Termux 包定义，不复用桌面 Linux DEB；其 ARM64 产物仍需真机安装验证。HarmonyOS PC 只有在检测到 OpenHarmony Go/Native SDK 后才会生成原生文件，缺少工具链时只生成 `TOOLCHAIN_MISSING` 状态，不会把 Linux ARM64 改名为鸿蒙程序。实验产物均标记 `INSTALL_UNTESTED`、`RUNTIME_UNTESTED` 或 `UNSIGNED`，不得据此推断运行通过。

## 验收边界

本仓库的自动测试覆盖配置、UTF-8 分段、ANSI 清理和命令路由；交叉编译仅证明目标平台可编译。真实飞书交互（pwd、cd、ls、环境变量、长命令、Ctrl+C、断线重连、未授权拒绝）必须在配置真实 App 后执行并记录，不能用模拟结果替代。
