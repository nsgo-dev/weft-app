.PHONY: build-cli install-cli build-macos build-android doctor test test-headless test-macos test-all vet-all website clean

INSTALL_DIR ?= $(HOME)/.local/bin

build-cli:
	CGO_ENABLED=0 go build -trimpath -o bin/weft ./cmd/weft

install-cli: build-cli
	mkdir -p "$(INSTALL_DIR)"
	install -m 0755 bin/weft "$(INSTALL_DIR)/weft"
	@echo "Installed weft to $(INSTALL_DIR)/weft"

build-macos:
	cd apps/terminal && go tool nsgo build -target macos_arm64 -installers=false

build-android:
	cd apps/terminal && go tool nsgo build -target android_arm64

doctor: build-cli
	./bin/weft config doctor

test:
	go test -race ./pkg/... ./cmd/...

test-headless:
	go tool nsgo test ./apps/terminal/...

test-macos:
	go tool nsgo test -target macos -activate -run TestVisualAcceptance ./apps/terminal/...

test-all: vet-all test test-headless

vet-all:
	go vet ./pkg/... ./cmd/... ./apps/terminal/...
	GOOS=linux CGO_ENABLED=0 go vet ./pkg/... ./cmd/... ./apps/terminal/...
	GOOS=windows CGO_ENABLED=0 go vet ./pkg/... ./cmd/... ./apps/terminal/...
	GOOS=js GOARCH=wasm go vet ./pkg/protocol/... ./pkg/layout/... ./pkg/osc/... ./pkg/config/... ./pkg/client/... ./apps/terminal/...

website:
	cd apps/website && bun install && bun run check && bun run build

clean:
	rm -rf bin dist dist-desktop apps/terminal/dist apps/website/dist
