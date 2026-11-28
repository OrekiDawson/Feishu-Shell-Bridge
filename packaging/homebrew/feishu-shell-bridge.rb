class FeishuShellBridge < Formula
  desc "Independent Feishu to local Shell bridge"
  homepage "https://github.com/oreki/feishu-shell-bridge"
  url "https://github.com/oreki/feishu-shell-bridge/archive/refs/tags/v0.1.0.tar.gz"
  version "0.1.0"
  license "MIT"
  depends_on "go" => :build
  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=v#{version}")
  end
  test do
    assert_match "smoke PASS", shell_output("#{bin}/feishu-shell-bridge --smoke")
  end
end
