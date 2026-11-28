# HarmonyOS SDK 26.0.1 Beta1 本机验证记录

验证日期：2026-11-28（Asia/Shanghai）

## 工具链来源与安装

原始压缩包未修改：

`/home/oreki/下载/commandline-tools-linux-x64-26.0.1.290.zip`

`unzip -tq` 完整性检查通过。工具链解压到仓库外：

`/home/oreki/opt/harmonyos/command-line-tools/26.0.1.290/`

未修改全局 PATH；验证命令只在临时进程环境中设置 PATH 和
`DEVECO_SDK_HOME` / `OHOS_SDK_NATIVE`。

## 实际检测结果

| 项目 | 实际结果 |
|---|---|
| glibc | 2.44，满足 >= 2.28 |
| JDK | 工具链自带 Temurin 21.0.12.1 LTS |
| Node.js | 工具链自带 v24.14.1 |
| Hvigor | 6.26.21 |
| ohpm | 26.0.1.220 |
| hdc | 3.2.0f |
| SDK | HarmonyOS 26.0.1 / API 26 / Beta1，SDK package version 26.0.1.120 |
| Native LLVM | OHOS clang 15.0.4 |
| Native sysroot | 包含 `pty.h`、`unistd.h`、`termios.h` 及 arm64/x86_64 OHOS 头文件 |
| HDC 设备 | `hdc list targets` 返回 `[Empty]` |

## 独立测试工程

工程位于仓库外：

`/home/oreki/opt/harmonyos/feishu-shell-bridge-sdk-probe/`

它包含一个 Stage HAP、ArkTS 页面和 Native C++ 组件。Native 组件实际编译
了 `openpty()` 依赖，并被打入 HAP。

构建命令：

```sh
ohpm install
hvigorw assembleHap --mode module -p product=default --no-daemon
```

实际结果：

- Hvigor：33 个任务全部成功。
- HAP：`entry/build/default/outputs/default/entry-default-unsigned.hap`
- HAP SHA-256：
  `c5a3692973eca4f5ff103d9e50318ea5dd918bfd4494dac8228a12d5b7857ae8`
- HAP 内含：`libs/arm64-v8a/libfeishu_shell_probe.so`
- ELF Machine：AArch64。
- Native 动态依赖：`libc++_shared.so`、`libc.so`。
- HAP 不含 `META-INF` 签名目录，状态为 `UNSIGNED`。

## 未完成项目

- 没有鸿蒙 PC 或模拟器设备连接，不能执行 HAP 安装、进程创建、Shell
  调用、PTY 运行、WebSocket 收发或飞书连接验收。
- SDK 中包含 emulator 组件，但直接启动时缺少主机库
  `libbz2.so.1.0`；未通过安装系统包或修改全局环境绕过。
- DevEco Command Line Tools 不包含 Go 编译器。标准 Go 的 `go tool dist list`
  也不提供独立 `ohos` GOOS；Feishu Shell Bridge 的 Go 原生鸿蒙构建仍需
  单独接入并验证 OpenHarmony Go 移植工具链，不能用 Linux ARM64 替代。
- 当前验证属于 `SOURCE_SUPPORTED=YES`、`NATIVE_BUILT=YES`、
  `PACKAGE_GENERATED=YES`、`PACKAGE_VALIDATED=YES`；
  `INSTALL_TESTED=NO`、`RUNTIME_TESTED=NO`、`FEISHU_CONNECTED=NO`。

Beta1 构建仅用于本地开发和实验，不作为正式商店发布版本，不伪造签名。
