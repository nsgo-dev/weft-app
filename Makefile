.PHONY: build-cli test test-headless test-macos vet-all website clean

build-cli:
	CGO_ENABLED=0 go build -o bin/weft ./cmd/weft

test:
	go test -race ./pkg/... ./cmd/...

test-headless:
	go tool nsgo test ./apps/terminal/...

test-macos:
	go tool nsgo test -target macos -activate -run TestVisualAcceptance ./apps/terminal/...

vet-all:
	go vet ./pkg/... ./cmd/... ./apps/terminal/...
	GOOS=linux CGO_ENABLED=0 go vet ./pkg/... ./cmd/... ./apps/terminal/...
	GOOS=windows CGO_ENABLED=0 go vet ./pkg/... ./cmd/... ./apps/terminal/...
	GOOS=js GOARCH=wasm go vet ./pkg/protocol/... ./pkg/layout/... ./pkg/osc/... ./pkg/config/... ./pkg/client/... ./apps/terminal/...

website:
	cd apps/website && bun install && bun run check && bun run build

clean:
	rm -rf bin dist apps/terminal/dist apps/website/dist
