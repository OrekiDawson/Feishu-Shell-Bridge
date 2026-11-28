SUMMARY = "Private Feishu WebSocket bridge to a target shell"
HOMEPAGE = "https://github.com/OrekiDawson/Feishu-Shell-Bridge"
LICENSE = "MIT"
LIC_FILES_CHKSUM = "file://LICENSE;md5=REPLACE_WITH_LICENSE_MD5"

SRC_URI = "git://github.com/OrekiDawson/Feishu-Shell-Bridge.git;branch=main;protocol=https"
SRCREV = "REPLACE_WITH_RELEASE_COMMIT"

inherit go-mod

GO_IMPORT = "github.com/oreki/feishu-shell-bridge"

do_compile() {
    export CGO_ENABLED="0"
    export GOOS="linux"
    go build -trimpath -ldflags "-s -w -X main.version=v${PV}" -o feishu-shell-bridge .
}

do_install() {
    install -d ${D}${bindir}
    install -m 0755 ${S}/feishu-shell-bridge ${D}${bindir}/feishu-shell-bridge
}
