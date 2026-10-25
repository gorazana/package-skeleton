GO ?= go
GOFMT ?= gofmt

.PHONY: test test-fast integration vet format format-check verify coverage coverage-all coverage-workbench coverage-workbench-baseline coverage-baseline coverage-check coverage-release coverage-report-tests

test:
	$(GO) test -race -parallel=2 -timeout=30m -count=1 ./...

# Quick check while you work: skips the slow generator/consumer suites.
test-fast:
	$(GO) test -short -count=1 ./...

vet:
	$(GO) vet ./...

format:
	find . -path './workbench' -prune -o -type f -name '*.go' -exec $(GOFMT) -w {} +

format-check:
	@files="$$(find . -path './workbench' -prune -o -type f -name '*.go' -exec $(GOFMT) -l {} +)" || exit 1; if test -n "$$files"; then printf '%s\n' "$$files"; echo 'Run make format'; exit 1; fi

integration:
	$(GO) test -tags=integration -count=1 ./tests/e2e

# Everything CI runs: formatting, vet, race tests, integration, workbench,
# terminal smoke (skeleton only), release guards and go mod tidy check.
verify:
	bash scripts/ci/verify.sh

# Coverage: see docs/TESTING_AND_COVERAGE.md. Reports are written to coverage/.
coverage-report-tests:
	python3 -m unittest discover -s scripts/coverage -p 'test_*.py'

# Root module: unit/feature tests plus real consumer processes (tests/e2e).
coverage: coverage-report-tests
	bash scripts/coverage/run.sh

# Nested workbench module, measured and gated separately ("not applicable" if absent).
coverage-workbench: coverage-report-tests
	bash scripts/coverage/workbench.sh

coverage-all: coverage coverage-workbench

# Re-check the last reports against the committed baselines without re-running tests.
coverage-check:
	python3 scripts/coverage/gate.py coverage/report.json
	@if [ ! -f workbench/go.mod ]; then echo 'Workbench coverage: not applicable (no workbench module).'; \
	elif [ ! -f coverage/workbench.json ]; then echo 'Workbench coverage: NOT RUN (no report yet; run make coverage-workbench).'; \
	else python3 scripts/coverage/gate.py coverage/workbench.json --baseline .coverage-workbench-baseline.json; fi

# Release evidence: every scope must have a committed baseline and pass it.
coverage-release:
	COVERAGE_REQUIRE_BASELINE=1 $(MAKE) coverage-all

# Deliberately (re)record this package's own baseline; review and commit the file.
coverage-baseline: coverage-report-tests
	COVERAGE_NO_GATE=1 bash scripts/coverage/run.sh
	python3 scripts/coverage/gate.py coverage/report.json --set-baseline

coverage-workbench-baseline: coverage-report-tests
	@if [ ! -f workbench/go.mod ]; then echo 'Not applicable: no workbench module.'; exit 0; fi; \
	COVERAGE_NO_GATE=1 bash scripts/coverage/workbench.sh && \
	python3 scripts/coverage/gate.py coverage/workbench.json --baseline .coverage-workbench-baseline.json --set-baseline
