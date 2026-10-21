.PHONY: setup serve test commands migrate rollback

setup:
	go mod download
	@if test ! -f .env; then cp .env.example .env; go run . artisan key:generate; fi

serve:
	go run .

test:
	go test ./...

commands:
	go run . artisan list

migrate:
	WORKBENCH_MIGRATIONS=true go run . artisan migrate

rollback:
	WORKBENCH_MIGRATIONS=true go run . artisan migrate:rollback
