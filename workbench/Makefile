GO ?= go
GOFMT ?= gofmt

.PHONY: setup install serve test vet format format-check verify commands migrate rollback

setup:
	$(GO) run ./cmd/workbench setup

install: setup

serve:
	$(GO) run ./cmd/workbench serve

test:
	$(GO) test -race -count=1 ./...

vet:
	$(GO) vet ./...

format:
	$(GOFMT) -w .

format-check:
	@files="$$($(GOFMT) -l .)" || exit 1; if test -n "$$files"; then printf '%s\n' "$$files"; echo 'Run make -C workbench format from the package root'; exit 1; fi

verify:
	GO="$(GO)" GOFMT="$(GOFMT)" bash ci/verify.sh

commands: setup
	$(GO) run . artisan list

migrate: setup
	WORKBENCH_MIGRATIONS=true $(GO) run . artisan migrate

rollback: setup
	WORKBENCH_MIGRATIONS=true $(GO) run . artisan migrate:rollback
