include $(TOPDIR)/rules.mk

PKG_NAME:=feishu-shell-bridge
PKG_VERSION:=0.1.0
PKG_RELEASE:=1
PKG_LICENSE:=MIT
PKG_MAINTAINER:=Feishu Shell Bridge maintainers
PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
FSB_GOARCH ?=

# Set these at release time to a real immutable source commit and hash. The
# template deliberately refuses to pretend that a release archive was tested.
PKG_SOURCE_PROTO:=git
PKG_SOURCE_URL:=https://github.com/oreki/feishu-shell-bridge.git
PKG_SOURCE_VERSION:=REPLACE_WITH_RELEASE_COMMIT
PKG_MIRROR_HASH:=REPLACE_WITH_RELEASE_HASH

include $(INCLUDE_DIR)/package.mk

define Package/feishu-shell-bridge
  SECTION:=net
  CATEGORY:=Network
  TITLE:=Feishu Shell Bridge
  URL:=https://github.com/oreki/feishu-shell-bridge
  DEPENDS:=+libpthread
endef

define Package/feishu-shell-bridge/description
 Private Feishu WebSocket bridge to a restricted OpenWrt shell.
endef

define Build/Compile
	test -n "$(FSB_GOARCH)" || { echo "Set FSB_GOARCH to the Go architecture matching this SDK target"; exit 1; }
	CGO_ENABLED=0 GOOS=linux GOARCH=$(FSB_GOARCH) go build -trimpath \
		-ldflags "-s -w -X main.version=v$(PKG_VERSION)" \
		-o $(PKG_BUILD_DIR)/feishu-shell-bridge .
endef

define Package/feishu-shell-bridge/install
	$(INSTALL_DIR) $(1)/usr/bin $(1)/etc/init.d $(1)/etc/feishu-shell-bridge
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/feishu-shell-bridge $(1)/usr/bin/feishu-shell-bridge
	$(INSTALL_BIN) ./files/etc/init.d/feishu-shell-bridge $(1)/etc/init.d/feishu-shell-bridge
	$(INSTALL_DATA) ./files/etc/feishu-shell-bridge/config.example.yaml $(1)/etc/feishu-shell-bridge/config.example.yaml
endef

define Package/feishu-shell-bridge/conffiles
/etc/feishu-shell-bridge/config.yaml
endef

$(eval $(call BuildPackage,feishu-shell-bridge))
