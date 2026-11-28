# Feishu Shell Bridge 安装

Linux 包默认只安装程序和用户级 systemd unit，不创建 root 守护进程；用户配置和凭据始终保留。首次运行 `feishu-shell-bridge setup`，自动注册机器人并等待飞书扫码授权。无 systemd 时直接运行 `feishu-shell-bridge`。

macOS 使用 DMG 内的 PKG，安装到 `/usr/local/bin`；服务由用户级 LaunchAgent 管理。Windows 安装器使用当前用户目录，登录启动使用用户级计划任务，并在启动向导中检查 PowerShell 7。

App Secret 单独保存在权限受限凭据文件中，不写入日志。
