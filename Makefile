GO ?= go
GOFMT ?= gofmt

.PHONY: test integration vet format format-check verify coverage coverage-all coverage-workbench coverage-workbench-baseline coverage-baseline coverage-check coverage-report-tests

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

coverage-report-tests:
	python3 -m unittest discover -s scripts/coverage -p 'test_*.py'

coverage: coverage-report-tests
	bash scripts/coverage/run.sh

coverage-baseline: coverage-report-tests
	COVERAGE_NO_GATE=1 bash scripts/coverage/run.sh
	python3 scripts/coverage/gate.py coverage/report.json --set-baseline

coverage-check:
	python3 scripts/coverage/gate.py coverage/report.json

coverage-workbench: coverage-report-tests
	bash scripts/coverage/workbench.sh

coverage-all: coverage coverage-workbench

coverage-workbench-baseline: coverage-report-tests
	COVERAGE_NO_GATE=1 bash scripts/coverage/workbench.sh
	python3 scripts/coverage/gate.py coverage/workbench.json --baseline .coverage-workbench-baseline.json --set-baseline
