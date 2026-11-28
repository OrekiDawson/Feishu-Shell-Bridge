VERSION ?= v0.1.0
GO ?= go
LDFLAGS ?= -s -w -X main.version=$(VERSION)

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags='$(LDFLAGS)' -o feishu-shell-bridge .

test:
	$(GO) test ./...

install: build
	mkdir -p $(HOME)/.local/bin $(HOME)/.config/feishu-shell-bridge $(HOME)/.config/systemd/user
	cp feishu-shell-bridge $(HOME)/.local/bin/feishu-shell-bridge
	install -m 600 config.example.yaml $(HOME)/.config/feishu-shell-bridge/config.yaml.example
	sed 's|@HOME@|$(HOME)|g' packaging/systemd/feishu-shell-bridge.service > $(HOME)/.config/systemd/user/feishu-shell-bridge.service
