GO ?= go
PLUGIN_ID := compression
VERSION ?= 1.0.0
LANGUAGE ?= ru
PACKAGE ?= RUS
MANIFEST ?= plugin.rus.json
DIST_DIR := dist
BUNDLE_DIR := $(DIST_DIR)/$(PLUGIN_ID)
SERVER_DIST_DIR := $(BUNDLE_DIR)/server/dist

.PHONY: test test-eng vet build package package-language clean

test:
	$(GO) test ./...

test-eng:
	$(GO) test -ldflags="-X main.buildLanguage=en" ./...

vet:
	$(GO) vet ./...

# Mattermost does not localize plugin.json, so the settings shown in the
# System Console come from the manifest baked into the bundle. That is
# why there are two packages: they differ in the manifest language and
# in the baked fallback language for global strings (the
# /compression-stats command name). The command response itself is
# localized from each user's Mattermost locale (en/ru) at runtime in
# both packages.
build:
	rm -rf $(BUNDLE_DIR)
	mkdir -p $(SERVER_DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -tags nodynamic -trimpath -ldflags="-s -w -X main.buildLanguage=$(LANGUAGE)" -o $(SERVER_DIST_DIR)/plugin-linux-amd64 ./server
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -tags nodynamic -trimpath -ldflags="-s -w -X main.buildLanguage=$(LANGUAGE)" -o $(SERVER_DIST_DIR)/plugin-linux-arm64 ./server
	cp $(MANIFEST) $(BUNDLE_DIR)/plugin.json

package-language: build
	mkdir -p $(DIST_DIR)
	tar -C $(DIST_DIR) -czf $(DIST_DIR)/$(PLUGIN_ID)-$(PACKAGE)-$(VERSION).tar.gz $(PLUGIN_ID)

package:
	$(MAKE) package-language VERSION=$(VERSION) LANGUAGE=ru PACKAGE=RUS MANIFEST=plugin.rus.json
	$(MAKE) package-language VERSION=$(VERSION) LANGUAGE=en PACKAGE=ENG MANIFEST=plugin.json

clean:
	rm -rf $(DIST_DIR)
