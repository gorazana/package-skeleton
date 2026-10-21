GO ?= go

.PHONY: setup serve test commands migrate rollback

setup:
	cd .. && $(GO) run ./cmd/workbench setup

serve:
	cd .. && $(GO) run ./cmd/workbench serve

test:
	$(GO) test ./...

commands: setup
	$(GO) run . artisan list

migrate: setup
	WORKBENCH_MIGRATIONS=true $(GO) run . artisan migrate

rollback: setup
	WORKBENCH_MIGRATIONS=true $(GO) run . artisan migrate:rollback
