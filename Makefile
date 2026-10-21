GO ?= go

.PHONY: test integration vet format format-check verify workbench-test workbench-serve

test:
	$(GO) test -race -count=1 ./...

vet:
	$(GO) vet ./...
	cd workbench && $(GO) vet ./...

format:
	gofmt -w .

format-check:
	@test -z "$$(gofmt -l .)" || (echo 'Run make format'; exit 1)

integration:
	$(GO) test -tags=integration -count=1 ./tests/integration

workbench-test:
	cd workbench && $(GO) test -race -count=1 ./...

workbench-serve:
	cd workbench && $(GO) run .

verify: format-check vet test integration workbench-test
