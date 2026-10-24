GO ?= go
GOFMT ?= gofmt

.PHONY: test integration vet format format-check verify

test:
	$(GO) test -race -parallel=2 -timeout=30m -count=1 ./...

vet:
	$(GO) vet ./...

format:
	find . -path './workbench' -prune -o -type f -name '*.go' -exec $(GOFMT) -w {} +

format-check:
	@files="$$(find . -path './workbench' -prune -o -type f -name '*.go' -exec $(GOFMT) -l {} +)" || exit 1; if test -n "$$files"; then printf '%s\n' "$$files"; echo 'Run make format'; exit 1; fi

integration:
	$(GO) test -tags=integration -count=1 ./tests/e2e

verify: format-check vet test integration
