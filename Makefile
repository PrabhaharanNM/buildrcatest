APP_NAME := sample-app
VERSION := 1.2.0
DIST_DIR := dist
BINARY := $(DIST_DIR)/$(APP_NAME)

# Read FAIL_MODE from environment to inject build failures
# Values: none (default), compile, test
FAIL_MODE ?= none

# Set Go build tags based on FAIL_MODE
ifneq ($(FAIL_MODE),none)
  GOFLAGS := -tags=fail_$(FAIL_MODE)
endif

.PHONY: all build test package post-process clean

all: build test package post-process

build:
	@echo "=== Stage: Build ==="
	@echo "FAIL_MODE=$(FAIL_MODE) GOFLAGS=$(GOFLAGS)"
	@mkdir -p $(DIST_DIR)
	GOFLAGS="$(GOFLAGS)" CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY) .
	@echo "Binary built: $(BINARY)"

test:
	@echo "=== Stage: Test ==="
	GOFLAGS="$(GOFLAGS)" go test -v -count=1 ./...

package:
	@echo "=== Stage: Package ==="
	@mkdir -p $(DIST_DIR)
	tar -czf $(DIST_DIR)/$(APP_NAME)-$(VERSION)-linux-amd64.tar.gz -C $(DIST_DIR) $(APP_NAME)
	@echo "Archive created: $(DIST_DIR)/$(APP_NAME)-$(VERSION)-linux-amd64.tar.gz"

post-process:
	@echo "=== Stage: Post-Process ==="
	@mkdir -p $(DIST_DIR)/release
	cp $(DIST_DIR)/$(APP_NAME)-$(VERSION)-linux-amd64.tar.gz $(DIST_DIR)/release/
	cd $(DIST_DIR) && sha256sum $(APP_NAME)-$(VERSION)-linux-amd64.tar.gz > $(APP_NAME)-$(VERSION).sha256
	@echo "Release artifacts:"
	@ls -la $(DIST_DIR)/release/
	@cat $(DIST_DIR)/$(APP_NAME)-$(VERSION).sha256

clean:
	rm -rf $(DIST_DIR)
