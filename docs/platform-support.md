# 平台支持情况

Feishu Shell Bridge 面向桌面电脑、服务器、移动设备、NAS 和网络设备，尽可能复用同一套核心代码，并针对各系统适配终端、进程管理和软件包。

本文是项目对外说明平台支持情况的依据。只有取得相应的验证证据，才能确认某项支持状态。**能够交叉编译，不代表能够安装或正常运行。**

## 平台支持矩阵

| 平台与包格式 | 处理器架构 | 构建方式 | 当前进度 | 已知限制 |
|---|---|---|---|---|
| Fedora / Linux（DEB、RPM、APK、AppImage、TAR.GZ） | x86-64 | 本机原生构建 / Linux CI | 源码已支持；已完成交叉编译及软件包生成 | 本机 AppImage 采用解包运行方式；尚未实际验证 Fedora 软件包升级 |
| Windows（ConPTY） | x64、ARM64 | Windows 原生 CI | 源码已支持；计划通过 CI 完成原生构建 | 尚需运行器提供验证证据 |
| macOS（原生 PTY） | Intel、Apple Silicon | macOS 原生 CI | 源码已支持；计划通过 CI 完成原生构建 | 尚需运行器提供验证证据 |
| Android（Termux） | ARM64 优先；ARM、x86、x86-64 为实验性目标 | Go Android 目标工具链与 termux-packages | 源码已支持；已完成交叉编译 | 尚未完成安装、运行及飞书连接测试 |
| OpenWrt / ImmortalWrt（IPK） | 依具体设备目标而定 | OpenWrt SDK / 软件源 | 源码已支持 | 当前环境缺少 SDK 和路由器运行环境 |
| 群晖 DSM（SPK） | 依 DSM 版本及机型而定 | Synology Toolkit | 仅提供打包定义 | 缺少 DSM SDK 及机型适配矩阵 |
| 威联通 QTS / QuTS hero（QPKG） | 依系统版本及机型而定 | QDK | 仅提供打包定义 | 缺少 QDK 和 NAS 运行环境 |
| TrueNAS SCALE | AMD64、ARM64 | Apps / 容器部署定义 | 仅提供部署定义 | 容器内的 Shell 不等同于宿主机 Shell |
| TrueNAS CORE / FreeBSD | AMD64、ARM64 | FreeBSD / Ports | 实验性支持 | PTY 与发布版本的运行情况尚未验证 |
| ChromeOS（Crostini） | 依 Debian 容器而定 | DEB / 用户空间安装 | 仅提供部署定义 | 面向 Linux 容器，而非 ChromeOS 宿主系统 |
| SteamOS / ChimeraOS | x86-64 | TAR.GZ / Arch 软件包 | 仅提供部署定义 | 受不可变系统的安装策略限制 |
| Raspberry Pi OS / Armbian / DietPi | ARMv7、ARM64 | DEB | 已列入交叉编译目标 | 尚未进行原生设备测试 |
| FreeBSD / OpenBSD / NetBSD / DragonFly BSD | Go 工具链支持的目标架构 | 实验性构建 | 可用目标已进行交叉编译 | 尚未完成软件包及运行测试 |
| illumos / Solaris / AIX | Go 工具链支持的目标架构 | 实验性构建 | 可用目标已进行交叉编译 | 存在 PTY 及软件包运行方面的限制 |
| 鸿蒙电脑（HarmonyOS PC） | ARM64 优先 | OpenHarmony Go 与 Native SDK | 尚缺所需工具链 | 不以 Linux 二进制文件替代鸿蒙原生产物；尚未确认未签名 HNP / HAP 产物 |
| Haiku / Plan 9 / ReactOS | 依具体目标而定 | 后续实验性构建 | 尚未开始 | 需要核查依赖及 PTY 兼容性 |
| MIPS、MIPSLE、MIPS64、LoongArch、RISC-V、PPC64LE、s390x | 依 Go 工具链支持情况而定 | 交叉编译 | 部分尚未开始，部分已完成交叉编译 | 必须分别验证 libc、ABI 和 PTY |

## 如何理解支持状态

每份构建产物均应独立记录以下状态。保留英文标识，以便与 CI 工作流及机器可读的产物状态清单对应。

| 状态标识 | 中文含义 |
|---|---|
| `SOURCE_SUPPORTED` | 源码已支持该目标 |
| `CROSS_COMPILED` | 已完成交叉编译 |
| `NATIVE_BUILT` | 已在目标系统原生环境中完成构建 |
| `PACKAGE_GENERATED` | 已生成软件包 |
| `PACKAGE_VALIDATED` | 已验证软件包 |
| `INSTALL_TESTED` | 已进行安装测试 |
| `RUNTIME_TESTED` | 已进行实际运行测试 |
| `FEISHU_CONNECTED` | 已验证飞书连接 |

状态值可以为 `NO`（未通过或未完成）、`UNTESTED`（未经测试）或 `NOT_APPLICABLE`（不适用）。发布自动化不得将未填写或未经测试的状态自动认定为 `PASS`（通过）。

## 验证与发布原则

产物状态清单应记录验证日期、操作系统版本、处理器架构、ABI 与 libc、Go 版本、打包工具链、源码提交及 SHA-256 校验值。

实验性平台的构建任务不阻塞稳定版本发布，其产物与稳定版产物分开分发。对于尚未完成安装或运行测试的平台，应如实说明限制，不将构建结果当作实际兼容性保证。
