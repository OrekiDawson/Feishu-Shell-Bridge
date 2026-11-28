# HarmonyOS PC experimental target

This directory is deliberately separate from the stable release targets.

The standard Go toolchain used by this repository does not list `ohos` as a
GOOS target. An OpenHarmony-specific Go toolchain, Native SDK and Clang/LLVM
toolchain are therefore required before a native artifact can be produced.
This target never renames a Linux ARM64 binary as a HarmonyOS binary.

The implementation is currently a build-definition and inspection path:

* `build.sh` checks the OpenHarmony Go/toolchain environment and emits a
  status manifest.
* If the toolchain is absent, the command exits with `TOOLCHAIN_MISSING` and
  produces no executable or package.
* If present, it builds with the supplied toolchain, checks ELF machine and
  dynamic dependencies, and creates an experimental TAR.GZ.
* HNP/HAP/APP signing is not performed without the user's DevEco signing
  credentials. Such outputs must be marked `UNSIGNED`.
* Host-shell access, PTY and background-task behavior require a real
  HarmonyOS PC; until then the runtime status is `RUNTIME_UNTESTED`.

Expected optional environment variables are `OHOS_GO`, `OHOS_SDK_NATIVE`,
`DEVECO_SDK_HOME`, and `HNP`. The script does not download opaque SDKs or
silently fall back to a Linux build.
