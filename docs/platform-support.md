# Platform support matrix

This file is the source of truth for platform claims. A status is only true
when the corresponding evidence exists; a cross-compiled binary does not imply
installation or runtime support.

| Platform / format | Architecture | Build path | Current status | Known limitation |
|---|---|---|---|---|
| Fedora/Linux DEB/RPM/APK/AppImage/TAR.GZ | x86-64 | native local / Linux CI | SOURCE_SUPPORTED; CROSS_COMPILED; PACKAGE_GENERATED | local AppImage used extract-and-run; no real Fedora package upgrade test yet |
| Windows ConPTY | x64, arm64 | native Windows CI | SOURCE_SUPPORTED; NATIVE_BUILT planned in CI | runner evidence required |
| macOS native PTY | Intel, Apple Silicon | native macOS CI | SOURCE_SUPPORTED; NATIVE_BUILT planned in CI | runner evidence required |
| Termux Android | arm64 priority; arm/386/amd64 experimental | Android Go target + termux-packages | SOURCE_SUPPORTED; CROSS_COMPILED | INSTALL_TESTED/RUNTIME_TESTED/FEISHU_CONNECTED = NO |
| OpenWrt / ImmortalWrt IPK | target-specific | OpenWrt SDK/feed | SOURCE_SUPPORTED | no SDK or router runtime in current environment |
| Synology DSM SPK | DSM/model-specific | Synology Toolkit | PACKAGE_DEFINITION_ONLY | DSM SDK and model matrix unavailable |
| QNAP QPKG | QTS/QuTS/model-specific | QDK | PACKAGE_DEFINITION_ONLY | QDK and NAS runtime unavailable |
| TrueNAS SCALE | amd64/arm64 | Apps/container definition | DEFINITION_ONLY | container shell is not host shell |
| TrueNAS CORE / FreeBSD | amd64/arm64 | FreeBSD/ports | EXPERIMENTAL | PTY and release runtime untested |
| ChromeOS Crostini | Debian container | DEB/user-space | DEFINITION_ONLY | not a ChromeOS host package |
| SteamOS/ChimeraOS | x86-64 | TAR.GZ/Arch | DEFINITION_ONLY | immutable OS policy applies |
| Raspberry Pi OS/Armbian/DietPi | armv7/arm64 | DEB | CROSS_COMPILE_TARGETS | native device tests absent |
| FreeBSD/OpenBSD/NetBSD/DragonFly | listed Go targets | experimental build | CROSS_COMPILED where available | package/runtime tests absent |
| illumos/Solaris/AIX | listed Go targets | experimental build | CROSS_COMPILED where available | PTY/package runtime restrictions |
| HarmonyOS PC | arm64 priority | OpenHarmony Go + Native SDK | TOOLCHAIN_MISSING | no Linux binary substitution; unsigned HNP/HAP not claimed |
| Haiku/Plan 9/ReactOS | target-dependent | future experimental | NOT_STARTED | requires dependency and PTY audit |
| MIPS/MIPSLE/MIPS64, LoongArch, RISC-V, PPC64LE, s390x | Go target-dependent | cross build | NOT_STARTED or CROSS_COMPILED | libc, ABI and PTY must be verified separately |

## Status vocabulary

Each artifact should record these fields independently:

`SOURCE_SUPPORTED`, `CROSS_COMPILED`, `NATIVE_BUILT`, `PACKAGE_GENERATED`,
`PACKAGE_VALIDATED`, `INSTALL_TESTED`, `RUNTIME_TESTED`, `FEISHU_CONNECTED`.

`NO`, `UNTESTED`, and `NOT_APPLICABLE` are valid values. Release automation must
not turn an unset or untested value into `PASS`.

## Evidence policy

The date, OS version, architecture, ABI/libc, Go version, package toolchain,
commit and SHA-256 belong in the artifact status manifest. Experimental jobs
are non-blocking and are published separately from stable releases.
