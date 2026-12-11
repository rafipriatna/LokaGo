.PHONY: fmt vet test race lint ci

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
