BINARY := skill-tests-runner
GO     := go

.PHONY: all build fmt test vet run clean

all: vet test build

build:
	$(GO) build -o $(BINARY) ./cmd/skill-tests-runner/

test: clean
	$(GO) test -v ./...

.PHONY: fmt
fmt:
	$(GO) fmt ./...
	command -v shfmt > /dev/null || curl -s "https://i.jpillora.com/mvdan/sh!!?as=shfmt" | bash
	shfmt -l -w -s -i 4 .
	command -v yamlfmt > /dev/null || curl -s "https://i.jpillora.com/google/yamlfmt!!" | bash
	yamlfmt -dstar **/*.{yaml,yml}
	command -v prettier > /dev/null || npm install prettier
	npx prettier . --write

vet:
	$(GO) vet ./...

run: build
	./$(BINARY)

clean:
	$(GO) clean
	rm -f $(BINARY)
