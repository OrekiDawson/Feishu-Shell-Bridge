#define MyAppName "Feishu Shell Bridge"
#ifndef MyAppVersion
#define MyAppVersion GetEnv("FSB_VERSION")
#endif
#ifndef MyAppArch
#define MyAppArch GetEnv("FSB_ARCH")
#if MyAppArch == ""
#error FSB_ARCH is not set; pass amd64 or arm64 explicitly
#endif
#endif
#define MyAppPublisher "Feishu Shell Bridge contributors"
#define MyAppExeName "feishu-shell-bridge.exe"
[Setup]
AppId={{E9D0DF36-7B66-4C7F-9C91-5E8B8D664B7D}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
DefaultDirName={localappdata}\FeishuShellBridge
PrivilegesRequired=lowest
Uninstallable=yes
SourceDir=..\..
OutputDir=dist
OutputBaseFilename=feishu-shell-bridge-{#MyAppVersion}-windows-{#MyAppArch}-setup-unsigned
#if MyAppArch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
[Files]
Source: "dist\feishu-shell-bridge.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "config.example.yaml"; DestDir: "{app}"; Flags: onlyifdoesntexist
[Icons]
Name: "{userprograms}\Feishu Shell Bridge"; Filename: "{app}\{#MyAppExeName}"; Parameters: "setup"
[Run]
Filename: "{app}\{#MyAppExeName}"; Parameters: "setup"; Flags: postinstall nowait skipifsilent
