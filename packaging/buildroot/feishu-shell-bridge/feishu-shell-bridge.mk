################################################################################
# Feishu Shell Bridge Buildroot package definition
################################################################################

FEISHU_SHELL_BRIDGE_VERSION = 0.1.0
FEISHU_SHELL_BRIDGE_SITE = https://github.com/OrekiDawson/Feishu-Shell-Bridge/archive/refs/tags/v$(FEISHU_SHELL_BRIDGE_VERSION).tar.gz
FEISHU_SHELL_BRIDGE_SITE_METHOD = wget
FEISHU_SHELL_BRIDGE_LICENSE = MIT
FEISHU_SHELL_BRIDGE_LICENSE_FILES = LICENSE
FEISHU_SHELL_BRIDGE_GOMOD = $(FEISHU_SHELL_BRIDGE_DIR)/go.mod
FEISHU_SHELL_BRIDGE_GOBIN = feishu-shell-bridge
FEISHU_SHELL_BRIDGE_BUILD_OPTS = CGO_ENABLED=0 GOOS=linux GOARCH=$(BR2_GOMOD_GOARCH)

define FEISHU_SHELL_BRIDGE_BUILD_CMDS
	$(FEISHU_SHELL_BRIDGE_BUILD_OPTS) $(TARGET_MAKE_ENV) $(BR2_GOMOD_GOTOOLCHAIN) \
		build -trimpath -ldflags '-s -w -X main.version=v$(FEISHU_SHELL_BRIDGE_VERSION)' \
		-o $(@D)/$(FEISHU_SHELL_BRIDGE_GOBIN) $(@D)
endef

define FEISHU_SHELL_BRIDGE_INSTALL_TARGET_CMDS
	$(INSTALL) -D -m 0755 $(@D)/$(FEISHU_SHELL_BRIDGE_GOBIN) \
		$(TARGET_DIR)/usr/bin/feishu-shell-bridge
endef

$(eval $(golang-package))
