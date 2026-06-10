BINARY := skill-tests-runner
GO     := go
DOCKER_CMD ?= $(shell which docker 2> /dev/null || which podman 2> /dev/null || echo docker)

.PHONY: all build fmt test vet run clean

all: vet test build

build:
	$(GO) build -o $(BINARY) ./cmd/skill-tests-runner/

test: clean
	$(GO) test -v ./...

.PHONY: lint
lint:
	sudo -E $(DOCKER_CMD) run --rm -v $$(pwd):/tmp/lint \
	-e RUN_LOCAL=true \
	-e LINTER_RULES_PATH=/ \
	-e KUBERNETES_KUBECONFORM_OPTIONS='-ignore-missing-schemas' \
	-e VALIDATE_GO_MODULES=false \
	-e VALIDATE_GO=false \
	-e VALIDATE_BIOME_FORMAT=false \
	-e VALIDATE_PRE_COMMIT=false \
	-e VALIDATE_SPELL_CODESPELL=false \
	ghcr.io/super-linter/super-linter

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
