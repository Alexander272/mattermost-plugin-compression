GO ?= go
PLUGIN_ID := compression
VERSION ?= 1.0.0
MANIFEST ?= plugin.rus.json
DIST_DIR := dist
BUNDLE_DIR := $(DIST_DIR)/$(PLUGIN_ID)
SERVER_DIST_DIR := $(BUNDLE_DIR)/server/dist

.PHONY: test vet build package clean

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

build:
	rm -rf $(BUNDLE_DIR)
	mkdir -p $(SERVER_DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -tags nodynamic -trimpath -o $(SERVER_DIST_DIR)/plugin-linux-amd64 ./server
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -tags nodynamic -trimpath -o $(SERVER_DIST_DIR)/plugin-linux-arm64 ./server
	cp $(MANIFEST) $(BUNDLE_DIR)/plugin.json

package: build
	mkdir -p $(DIST_DIR)
	tar -C $(DIST_DIR) -czf $(DIST_DIR)/$(PLUGIN_ID)-$(VERSION).tar.gz $(PLUGIN_ID)

clean:
	rm -rf $(BUNDLE_DIR) $(DIST_DIR)
