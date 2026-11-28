# Feishu Shell Bridge installation

Linux packages install the binary and a user-level systemd unit only; no root daemon is created. User configuration and credentials are preserved on uninstall. Run `feishu-shell-bridge setup` to register the bot and wait for Feishu QR authorization. Without systemd, run the binary directly.

The macOS DMG contains an Apple PKG installing into `/usr/local/bin`; LaunchAgent lifecycle remains user-level. Windows installers target the current user, use a user-level scheduled task, and check for PowerShell 7.

The App Secret is stored separately in a permission-restricted credentials file and never logged.
