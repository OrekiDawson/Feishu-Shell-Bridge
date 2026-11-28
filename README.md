# Feishu Shell Bridge

独立、轻量的飞书私聊 Shell 转发工具：消息直接进入本机持久终端，终端输出分段返回飞书。不使用 AI、BotMux、数据库、HTTP 公网回调或入站端口。

## Fedora/Linux 快速开始

1. 运行 `feishu-shell-bridge setup`。终端会显示二维码和链接，并打开飞书开发者后台供扫码登录；创建/选择应用后，将 App ID、App Secret 和授权用户 open_id 输入终端。Secret 不回显，只写入权限为 600 的配置文件。飞书官方不提供通过二维码直接创建企业自建应用和读取 App Secret 的公开 API，因此创建应用/复制 Secret 仍需在开发者后台完成。
2. 在飞书开发者后台为该应用开启机器人和 `im.message.receive_v1` 事件，事件接收方式选择 WebSocket 长连接，并授予发送/接收消息权限。
3. 也可以手动复制配置：`cp config.example.yaml config.yaml`，填写 `app_id`、`app_secret` 和至少一个授权用户的 `open_id`，并执行 `chmod 600 config.yaml`。
4. 运行：`FEISHU_SHELL_CONFIG=$PWD/config.yaml ./feishu-shell-bridge`。

只接受授权 open_id 的私聊；群聊、机器人消息和未授权用户均被忽略。`/help`、`/new`、`/stop`、`/status`、`/reset`、`/eof` 为内置命令。

## 安装为用户服务

`make install` 会安装到 `~/.local/bin`，并写入 `~/.config/systemd/user/feishu-shell-bridge.service`；随后执行 `systemctl --user daemon-reload && systemctl --user enable --now feishu-shell-bridge`。服务只会在 `config.yaml` 已存在且凭据有效时正常连接。

Windows 使用 `packaging/windows/install-task.ps1` 注册当前用户计划任务；macOS 使用 `packaging/macos/com.oreki.feishu-shell-bridge.plist`，替换路径后加载。

## 构建

需要 Go 1.27+。`CGO_ENABLED=0 go build -trimpath -o feishu-shell-bridge .`。GitHub Actions 会构建 Linux/Windows/macOS 的 amd64 和 arm64 产物并生成 SHA-256；Windows 的 ConPTY 适配器保留在 `pty_windows.go`，Linux/macOS 使用原生 PTY。

## 验收边界

本仓库的自动测试覆盖配置、UTF-8 分段、ANSI 清理和命令路由；交叉编译仅证明目标平台可编译。真实飞书交互（pwd、cd、ls、环境变量、长命令、Ctrl+C、断线重连、未授权拒绝）必须在配置真实 App 后执行并记录，不能用模拟结果替代。
