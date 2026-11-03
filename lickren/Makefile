BIN ?= bin/lickren

.PHONY: build test check fmt clean doctor e2e lint sec vuln

build:
	go build -trimpath -o $(BIN) ./cmd/lickren

test:
	go test -count=1 ./...

check:
	go vet ./...
	gofmt -l .

fmt:
	gofmt -w .

lint:
	golangci-lint run ./...

sec:
	@command -v gosec >/dev/null || { echo "gosec is not installed"; exit 1; }
	gosec ./...

vuln:
	govulncheck ./...

doctor: build
	./$(BIN) doctor

e2e: build
	./test/e2e.sh

clean:
	rm -rf bin
