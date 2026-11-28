EAPI=8
DESCRIPTION="Experimental Feishu Shell Bridge"
HOMEPAGE="https://github.com/oreki/feishu-shell-bridge"
SRC_URI="https://github.com/oreki/feishu-shell-bridge/archive/v0.1.0.tar.gz -> ${P}.tar.gz"
LICENSE="MIT"
SLOT="0"
KEYWORDS="~amd64 ~arm64"
src_install() { dobin feishu-shell-bridge; dodoc README.md; }
