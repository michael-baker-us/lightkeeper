GO ?= go
SWIFT = swift
GO_SRC = src/go
MAC = src/macos
PACKAGING = packaging
INTEGRATION = tests/integration
APP = build/Portside.app/Contents
CLI = build/portside
.PHONY: build-cli demo test test-race test-cross build-app test-app package test-package install-service disable-service uninstall-service

build-cli:
	$(GO) -C $(GO_SRC) build -trimpath -ldflags="-s -w" -o "$(CURDIR)/$(CLI)" ./cmd/portside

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
	PORTSIDE_CROSS=1 $(GO) -C $(GO_SRC) test -count=1 -v -run TestOwnedListener ./integration

build/Portside.icns: $(PACKAGING)/Icon.swift
	mkdir -p build/Portside.iconset
	$(SWIFT) $< build/Portside.iconset
	iconutil -c icns build/Portside.iconset -o $@

build-app: build-cli build/Portside.icns
	$(SWIFT) build --package-path $(MAC) -c release
	mkdir -p $(APP)/MacOS $(APP)/Resources $(APP)/Helpers
	cp $(CLI) $(APP)/Helpers/portside
	cp $(MAC)/.build/release/Portside $(APP)/MacOS/
	cp $(PACKAGING)/Info.plist $(APP)/
	cp build/Portside.icns $(APP)/Resources/
	plutil -lint $(APP)/Info.plist

test-app:
	$(SWIFT) test --package-path $(MAC)

package: build-cli build-app
	mkdir -p build/dist/Portside
	ditto build/Portside.app build/dist/Portside/Portside.app
	cp $(CLI) $(PACKAGING)/service.sh README.md build/dist/Portside/
	ditto -c -k --keepParent build/dist/Portside build/Portside.zip

test-package: package
	sh $(INTEGRATION)/check_package.sh

install-service: build-cli
	sh $(PACKAGING)/service.sh enable
disable-service:
	sh $(PACKAGING)/service.sh disable
uninstall-service:
	sh $(PACKAGING)/service.sh uninstall
