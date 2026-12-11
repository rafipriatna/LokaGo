.PHONY: fmt vet test race lint ci run dev \
	podman-build podman-dev podman-up podman-down podman-logs podman-shell podman-stop

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./... -count=1

race:
	go test -race ./... -count=1

staticcheck:
	@command -v staticcheck >/dev/null 2>&1 || (echo "staticcheck not installed" && exit 1)
	staticcheck ./...

ci: vet test
	@echo "ci checks passed"

# Local (tanpa container)
run:
	go run .

dev:
	go run ./cmd/lokago serve --addr :8080 --watch --watch-cmd "go run ."

# Podman (development)
# Pakai `podman compose` (podman v4+) atau `podman-compose` jika tersedia.
PODMAN_COMPOSE := $(shell if command -v podman-compose >/dev/null 2>&1; then echo podman-compose; \
	elif podman compose version >/dev/null 2>&1; then echo "podman compose"; \
	else echo podman-compose; fi)

podman-build:
	podman build -t lokago-dev --target dev -f Containerfile .

podman-up:
	$(PODMAN_COMPOSE) -f compose.yaml up --build

podman-dev:
	$(PODMAN_COMPOSE) -f compose.yaml up --build

podman-down:
	$(PODMAN_COMPOSE) -f compose.yaml down

podman-stop:
	$(PODMAN_COMPOSE) -f compose.yaml stop

podman-logs:
	$(PODMAN_COMPOSE) -f compose.yaml logs -f app

podman-shell:
	$(PODMAN_COMPOSE) -f compose.yaml exec app bash
