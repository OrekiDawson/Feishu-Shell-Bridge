class FeishuShellBridge < Formula
  desc "Feishu Shell Bridge experimental HarmonyOS PC build definition"
  homepage "https://github.com/oreki/feishu-shell-bridge"
  version "0.1.0"
  on_arm do
    url "https://github.com/oreki/feishu-shell-bridge/releases/download/v#{version}/feishu-shell-bridge-harmonyos-arm64-experimental.tar.gz"
    sha256 "REPLACE_WITH_RELEASE_SHA256"
  end
  def install
    bin.install "feishu-shell-bridge-harmonyos-arm64-experimental" => "feishu-shell-bridge"
  end
  def caveats
    "Experimental HarmonyOS PC build; unsigned and runtime untested."
  end
end
