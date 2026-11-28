#!/usr/bin/env bash
set -euo pipefail

SDK_ZIP="${HARMONY_SDK_ZIP:-/home/oreki/下载/commandline-tools-linux-x64-26.0.1.290.zip}"
TOOLS_ROOT="${HARMONY_TOOLS_ROOT:-/home/oreki/opt/harmonyos/command-line-tools/26.0.1.290/command-line-tools}"

test -r "$SDK_ZIP" || { echo "SDK archive not found: $SDK_ZIP" >&2; exit 2; }
unzip -tq "$SDK_ZIP"
test -x "$TOOLS_ROOT/bin/hvigorw"
test -x "$TOOLS_ROOT/bin/ohpm"
test -x "$TOOLS_ROOT/sdk/default/openharmony/toolchains/hdc"

export DEVECO_SDK_HOME="$TOOLS_ROOT"
export OHOS_SDK_NATIVE="$TOOLS_ROOT/sdk/default/openharmony/native"
export PATH="$TOOLS_ROOT/bin:$TOOLS_ROOT/tool/node/bin:$TOOLS_ROOT/tool/jre/bin:$TOOLS_ROOT/ohpm/bin:$TOOLS_ROOT/hvigor/bin:$TOOLS_ROOT/sdk/default/openharmony/toolchains:$PATH"

echo "archive=PASS"
echo "node=$(node -v)"
echo "hvigor=$($TOOLS_ROOT/bin/hvigorw -v)"
echo "ohpm=$($TOOLS_ROOT/bin/ohpm -v)"
echo "hdc=$($TOOLS_ROOT/sdk/default/openharmony/toolchains/hdc -v)"
echo "java=$($TOOLS_ROOT/tool/jre/bin/java -version 2>&1 | head -1)"
echo "sdk=$(sed -n '1,80p' "$TOOLS_ROOT/sdk/default/sdk-pkg.json" | tr '\n' ' ')"
echo "native_llvm=$($TOOLS_ROOT/sdk/default/openharmony/native/llvm/bin/clang --version | head -1)"
echo "devices=$($TOOLS_ROOT/sdk/default/openharmony/toolchains/hdc list targets | tr '\n' ' ')"
echo "status=SDK_VALIDATED_RUNTIME_UNTESTED"
