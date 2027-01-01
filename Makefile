GO ?= go
SWIFT = swift
GO_SRC = src/go
MAC = src/macos
PACKAGING = packaging
INTEGRATION = tests/integration
APP = build/Lightkeeper.app/Contents
CLI = build/lightkeeper
NOTICES = LICENSE THIRD_PARTY_NOTICES.md
.PHONY: notices check-notices build-cli demo test test-race test-cross build-app test-app package test-package install-service disable-service uninstall-service

build-cli:
	$(GO) -C $(GO_SRC) build -trimpath -ldflags="-s -w" -o "$(CURDIR)/$(CLI)" ./cmd/lightkeeper
	cp $(NOTICES) build/

notices:
	GO="$(GO)" python3 scripts/notices.py

check-notices:
	GO="$(GO)" python3 scripts/notices.py --check

demo: build-cli
	$(CLI) --demo

test: build-cli
	$(GO) -C $(GO_SRC) vet ./...
	$(GO) -C $(GO_SRC) test ./...
	python3 $(INTEGRATION)/check_terminal.py
	python3 $(INTEGRATION)/check_startup.py

test-race:
	$(GO) -C $(GO_SRC) test -race ./...

test-cross: build-cli
	LIGHTKEEPER_CROSS=1 $(GO) -C $(GO_SRC) test -count=1 -v -run TestOwnedListener ./integration

build/Lightkeeper.icns: $(PACKAGING)/Icon.swift
	mkdir -p build/Lightkeeper.iconset
	$(SWIFT) $< build/Lightkeeper.iconset
	iconutil -c icns build/Lightkeeper.iconset -o $@

build-app: build-cli build/Lightkeeper.icns
	$(SWIFT) build --package-path $(MAC) -c release
	mkdir -p $(APP)/MacOS $(APP)/Resources $(APP)/Helpers
	cp $(CLI) $(APP)/Helpers/lightkeeper
	cp $(MAC)/.build/release/Lightkeeper $(APP)/MacOS/
	cp $(PACKAGING)/Info.plist $(APP)/
	cp build/Lightkeeper.icns $(NOTICES) $(APP)/Resources/
	plutil -lint $(APP)/Info.plist
	codesign --force --sign - --timestamp=none build/Lightkeeper.app
	codesign --verify --deep --strict build/Lightkeeper.app

test-app:
	$(SWIFT) test --package-path $(MAC)

package: check-notices build-app
	mkdir -p build/dist/Lightkeeper/docs/images
	ditto build/Lightkeeper.app build/dist/Lightkeeper/Lightkeeper.app
	cp $(CLI) $(PACKAGING)/service.sh README.md $(NOTICES) CONTRIBUTING.md SECURITY.md AGENTS.md build/dist/Lightkeeper/
	cp docs/cli.md docs/development.md docs/files.md docs/ports.md docs/projects.md docs/service.md build/dist/Lightkeeper/docs/
	cp docs/images/*.png build/dist/Lightkeeper/docs/images/
	ditto -c -k --keepParent build/dist/Lightkeeper build/Lightkeeper.zip

test-package: package
	sh $(INTEGRATION)/check_package.sh

install-service: build-cli
	sh $(PACKAGING)/service.sh enable
disable-service:
	sh $(PACKAGING)/service.sh disable
uninstall-service:
	sh $(PACKAGING)/service.sh uninstall
