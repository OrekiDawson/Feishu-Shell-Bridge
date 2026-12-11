# AGENTS.md

本文件规定 Feishu Shell Bridge 仓库的长期开发、测试与交付要求，适用于所有维护者及开发 Agent。用户最新明确授权优先；不得将临时任务进度写成长期规则。

跨项目约束继承本仓的[适用规则快照](.governance/user-rules.md)。[版本锁](.governance/rules.lock.json)记录发行版本和 SHA-256。CI 核对文件完整性，发布前由授权维护者核对该版本和实际摘要是否仍然适用。

## 1. 项目定位

### 1.1 核心目标

将用户授权的本机 Shell 直接接入飞书私聊，实现持久终端会话、交互输入和实时输出回传。工具独立运行，不依赖 AI 模型、BotMux、SSH、数据库或公网 HTTP 回调，不消耗模型 API Token。

### 1.2 开发原则

采用快速迭代式开发，优先交付实际可用的功能，不进行无意义的重复审计。保持 Go 核心跨平台复用；仅在 PTY、进程、信号、凭据、服务及打包确有差异时增加平台适配。以当前稳定工具链及实际兼容性为依据，不为凑平台数量重写核心。

## 2. 飞书接入与终端行为

### 2.1 安装向导

参考 Hermes Agent 的 Scan-to-Create 和 Twinny 的 Agent 安装流程，优先使用真实飞书扫码注册及授权接口，自动轮询并获取应用凭据和创建者身份。不得伪造二维码、授权、发布或连接结果。

保留交互式 setup、非 TTY 的 setup --agent 及手动配置降级路径。Agent 模式 stdout 使用 NDJSON，提供 progress、action_required、completed、failed 等事件；需要授权时提供真实 verification_url、user_code，并支持中断恢复。能够自动完成的配置应自动完成；必须由用户或管理员完成的审批应准确说明。

### 2.2 Shell 会话

普通授权消息直接进入持久终端，不经 AI 解释。保留工作目录、环境变量和交互状态；支持长任务、实时输出、中文 UTF-8、ANSI 处理、消息分段、Ctrl+C、EOF、断线重连和消息去重。内置管理命令不得泄漏到 Shell 输入。Linux/macOS 优先使用用户默认 Shell，Windows 优先使用 pwsh；保留配置覆盖。

## 3. 安全边界

### 3.1 身份与权限

默认拒绝未授权用户，仅允许白名单中的飞书 open_id 私聊操作；不得执行群聊、机器人自身或其他机器人的消息。以用户授权的普通账户运行，不默认使用 root、管理员或 LocalSystem。遵循系统权限、沙箱及后台运行机制，不擅自修改 sudo、UAC、SELinux 或其他安全配置。

### 3.2 凭据保护

App Secret、Token、授权状态文件及实际用户配置不得提交到 Git、写入日志或包含在发行产物中。使用操作系统适当的凭据保护机制和最小文件权限。不开放公网入站端口；CI 使用模拟凭据或受控测试环境，禁止让不可信 PR 获得真实机器人凭据。任何容器或应用沙箱内的终端均不得声称为宿主 Shell。

## 4. 跨平台支持

### 4.1 主流平台

Linux、Windows、macOS 为正式支持目标。Linux 覆盖主流发行版及可用架构；Windows 和 macOS 至少覆盖 AMD64 与 ARM64，必须在对应 GitHub Actions 原生运行器上实际构建并测试。Termux ARM64 为正式支持候选，需 Android 真机验收；其他 Termux 架构可实验性发布。

### 4.2 扩展平台

尽可能覆盖国产 Linux 发行版、WSL、ChromeOS Crostini、HarmonyOS PC、移动 Linux、NAS、OpenWrt/ImmortalWrt、Entware、游戏掌机、不可变系统、开发板、BSD、illumos/Solaris、AIX 及其他具备可行工具链的系统。具体平台范围与状态以平台台账为准。

以锁定 Go 版本的 go tool dist list -json 为基础确定真实支持的 GOOS/GOARCH 组合，核对 ABI、libc、CPU 指令要求和 PTY 能力。必要时采用平台原生 SDK 或经过验证的 Go 移植工具链。不得将普通 Linux 二进制改名冒充 Termux 或鸿蒙原生产物，不得将交叉编译结果冒充原生测试。没有可行工具链或必要系统能力时标明限制，不无限投入。

### 4.3 服务与打包

主流平台必须提供可安装的软件包：
- Linux：DEB、RPM、Alpine APK、Arch 软件包、AppImage、TAR.GZ；按可行性扩展其他发行版原生包及构建配方。
- Windows：EXE Installer、MSI、便携 ZIP；支持用户级安装及后台启动。
- macOS：PKG 安装器，外层使用 DMG 分发；提供 Intel 与 Apple Silicon 产物，支持合法签名和公证。
- Termux：独立 DEB 与 Termux 构建定义，不复用桌面 Linux DEB。
- 鸿蒙电脑：在工具链允许时生成 HNP/HAP 等真正的原生包。
- NAS、路由器及其他 Unix：优先原生软件包；不能可靠生成时提供明确标注的便携产物或构建配方。OpenWrt 按版本选用 IPK 或 APK。

后台服务适配 systemd、launchd、Windows Task Scheduler、runit、OpenRC、procd、rc.d 等实际可用机制，不将某一 init 系统作为核心依赖。安装、升级、卸载应保留用户配置和凭据，除非用户明确要求清除。

## 5. 测试与证据

### 5.1 最小必要验证

按改动范围运行 go test ./...、go vet ./...、构建及相关功能测试；平台适配变更应覆盖原生 PTY/ConPTY、命令执行、UTF-8、会话持久性、长任务和中断。主流安装包应验证安装、启动、升级、卸载及配置保留。CI 应独立执行各平台任务，实验性失败不得阻塞主流稳定版。

真实飞书扫码、授权及消息收发需要实际连接验收；无头 CI 可模拟授权状态机与通信接口，但不得把模拟通过当作真实连接通过。无法测试时明确注明原因。

### 5.2 平台台账

持续更新 [平台支持文档](docs/platform-support.md) 及机器可读产物清单（存在时）。每个 OS、版本、架构、ABI 和包格式独立记录 SOURCE_SUPPORTED、CROSS_COMPILED、NATIVE_BUILT、PACKAGE_GENERATED、PACKAGE_VALIDATED、INSTALL_TESTED、RUNTIME_TESTED、FEISHU_CONNECTED。

记录验证日期、工具链版本、源码提交、SHA-256、证据和已知限制。未测试、未完成、不适用必须区分；不得伪造任何通过记录。

## 6. GitHub 与发布

### 6.1 持续交付

持续提交、推送和滚动发布，不等全部实验平台完成才交付主流版本。使用 GitHub Actions 原生运行器及相应官方 SDK 完成 CI；保留失败原因、测试日志和产物。禁止为通过 CI 而屏蔽有效测试。

协作前检查当前分支、远端及工作区状态，避免覆盖其他维护者的修改。仅提交本任务相关文件；不擅自丢弃用户修改，不强制推送，不将 SDK、缓存、构建产物和私有配置纳入源码仓库。遵循仓库分支保护及 PR 审查规则。完成后报告真实提交、PR（如有）、Actions 及 Release 链接。

### 6.2 发布门禁

统一版本号、源码提交及 SHA-256 校验值；正式版与预发布版均遵守真实性要求。实验性产物独立标记 EXPERIMENTAL / UNTESTED，缺少签名时标记 UNSIGNED，不进入默认稳定版推荐下载列表。仅构建成功不能宣称运行通过；未经验证的平台不阻塞合格主流版本。

## 7. 文档与维护

### 7.1 文档规范

面向用户的主要文档使用自然、准确的简体中文；保留必要的英文安装指南、命令、API 名称和机器可读标识。汉字与 ASCII 单词或数字之间按中文排版习惯留空格。保持 README、安装指南、平台清单与实际程序一致，不编造功能或兼容性。

### 7.2 文件组织

优先整理人工维护的文件与目录，保护 Go 包路径、平台 build tags、CI、打包规范等技术关键名称和引用。平台扩展优先放入相应适配和打包目录，不将临时日志、工具链或产物堆积于仓库根目录。

### 7.3 任务收口

及时反馈真实进展、阻塞和下一步。完成当前目标并取得必要验收证据后收口；不能完成的实验目标应记录明确状态及原因，不无止境扩展范围。
