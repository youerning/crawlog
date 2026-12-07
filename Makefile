BIN ?= crawlog
CONFIG ?= examples/crawlog.yaml

.PHONY: build build-go web test fmt vet clean run scan dev-web update-ipranges

build: web build-go

web:
	cd web && pnpm install --frozen-lockfile && pnpm build

build-go:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN) ./cmd/crawlog

test:
	go test ./...

fmt:
	gofmt -w cmd internal
	go vet ./...

vet:
	go vet ./...

clean:
	rm -f $(BIN) report.html

run: build-go
	./$(BIN) serve -config $(CONFIG)

scan: build-go
	./$(BIN) scan -config $(CONFIG) -input '*.log' -out report.html

dev-web:
	cd web && pnpm dev

update-ipranges:
	go run ./cmd/crawlog rules update -config examples/crawlog.yaml -out internal/verify/ipranges
