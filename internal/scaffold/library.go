package scaffold

import (
	"fmt"
	"os"
	"sort"
)

func libraryFiles(root *os.Root, result Result) ([]file, error) {
	license, err := root.ReadFile("LICENSE")
	if err != nil {
		return nil, fmt.Errorf("library license: %w", err)
	}
	sources := map[string]string{
		"go.mod":                "module " + result.Module + "\n\ngo 1.25.0\n",
		"package.gorazana.json": fmt.Sprintf("{\"schema\":1,\"module\":%q,\"name\":%q,\"family\":\"library\",\"delivery\":\"embedded\",\"capabilities\":[],\"components\":{}}\n", result.Module, result.Package),
		"package.go":            "// Package " + result.Package + " " + result.Description + "\npackage " + result.Package + "\n",
		"package_test.go":       "package " + result.Package + "\n\nimport \"testing\"\n\n// TestPackageCompiles only proves the package builds. Replace it with tests\n// of your first exported behaviour; coverage reports N/A until code exists.\nfunc TestPackageCompiles(t *testing.T) {}\n",
		"README.md":             "# " + RepositoryName(result.Module) + "\n\n" + result.Description + "\n\n" + libraryReadmeBadges + "\nModule: " + result.Module + "\n\nEmbedded Go library: no Goravel dependency or published resources.\n\n" + libraryTesting,
		".gitignore":            "/vendor/\n/.build/\n",
	}
	// Share release/community assets instead of maintaining a less capable
	// second GitHub template. The verification script detects absent workbenches.
	assets := map[string]string{
		".github/workflows/ci.yml":           ".github/workflows/ci.yml",
		".github/workflows/publish.yml":      ".github/workflows/publish.yml",
		".github/dependabot.yml":             "internal/scaffold/templates/library/dependabot.yml",
		".github/ISSUE_TEMPLATE/bug.yml":     ".github/ISSUE_TEMPLATE/bug.yml",
		".github/ISSUE_TEMPLATE/feature.yml": ".github/ISSUE_TEMPLATE/feature.yml",
		".github/ISSUE_TEMPLATE/config.yml":  ".github/ISSUE_TEMPLATE/config.yml",
		".github/PULL_REQUEST_TEMPLATE.md":   ".github/PULL_REQUEST_TEMPLATE.md",
		".github/release.yml":                ".github/release.yml",
		".github/CODEOWNERS":                 ".github/CODEOWNERS",
		".gitattributes":                     ".gitattributes",
		"CONTRIBUTING.md":                    "CONTRIBUTING.md",
		"SECURITY.md":                        "SECURITY.md",
		"SUPPORT.md":                         "SUPPORT.md",
		"CODE_OF_CONDUCT.md":                 "CODE_OF_CONDUCT.md",
		"CHANGELOG.md":                       "docs/CHANGELOG.package.md",
		"scripts/ci/verify.sh":               "scripts/ci/verify.sh",
		"scripts/ci/verify-release.sh":       "scripts/ci/verify-release.sh",
		"scripts/coverage/run.sh":            "scripts/coverage/run.sh",
		"scripts/coverage/report.py":         "scripts/coverage/report.py",
		"scripts/coverage/report_html.py":    "scripts/coverage/report_html.py",
		"scripts/coverage/report.css":        "scripts/coverage/report.css",
		"scripts/coverage/report.js":         "scripts/coverage/report.js",
		"scripts/coverage/gate.py":           "scripts/coverage/gate.py",
		"scripts/coverage/test_coverage.py":  "scripts/coverage/test_coverage.py",
		"scripts/coverage/summary.sh":        "scripts/coverage/summary.sh",
		"docs/TESTING_AND_COVERAGE.md":       "docs/TESTING_AND_COVERAGE.md",
		"scripts/release/guard.py":           "scripts/release/guard.py",
		"scripts/release/test_guard.py":      "scripts/release/test_guard.py",
		"scripts/release/test_publish.py":    "scripts/release/test_publish.py",
		"scripts/release/publish.sh":         "scripts/release/publish.sh",
	}
	for target, source := range assets {
		if _, err := inspectSource(root, source); err != nil {
			return nil, err
		}
		content, err := root.ReadFile(source)
		if err != nil {
			return nil, fmt.Errorf("library template %s: %w", source, err)
		}
		sources[target] = string(content)
	}
	sources[".gitignore"] = "/vendor/\n/.build/\n/coverage.out\n/coverage/\n__pycache__/\n*.py[cod]\n"
	sources["Makefile"] = libraryMakefile
	files := make([]file, 0, len(sources)+1)
	for name, content := range sources {
		files = append(files, file{name: name, data: []byte(content), mode: 0644})
	}
	files = append(files, file{name: "LICENSE", data: license, mode: 0644})
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files, nil
}

// Library badges describe shipped assets, not verification results.
const libraryReadmeBadges = `[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Go: 1.25+](https://img.shields.io/badge/Go-1.25%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![CI: workflows included](https://img.shields.io/badge/CI-workflows%20included-64748B?style=flat-square)](.github/workflows/ci.yml)
`

// libraryMakefile mirrors the framework targets. Library-only scopes that do
// not exist say "not applicable" rather than failing or claiming to pass.
const libraryMakefile = `GO ?= go
.PHONY: test test-fast vet verify integration coverage coverage-all coverage-check coverage-release coverage-baseline coverage-workbench coverage-workbench-baseline coverage-report-tests
test:
	$(GO) test -race -count=1 ./...
test-fast:
	$(GO) test -short -count=1 ./...
vet:
	$(GO) vet ./...
verify:
	bash scripts/ci/verify.sh
integration:
	@echo 'Not applicable: plain libraries have no Goravel consumer integration suite.'
coverage-report-tests:
	python3 -m unittest discover -s scripts/coverage -p 'test_*.py'
coverage: coverage-report-tests
	bash scripts/coverage/run.sh
coverage-workbench:
	@echo 'Not applicable: plain libraries have no workbench module.'
coverage-workbench-baseline: coverage-workbench
coverage-all: coverage
coverage-check:
	python3 scripts/coverage/gate.py coverage/report.json
coverage-release:
	COVERAGE_REQUIRE_BASELINE=1 $(MAKE) coverage
coverage-baseline: coverage-report-tests
	COVERAGE_NO_GATE=1 bash scripts/coverage/run.sh
	python3 scripts/coverage/gate.py coverage/report.json --set-baseline
`

const libraryTesting = "## Check tests and coverage\n\n" +
	"```sh\n" +
	"go mod download                        # install dependencies (once)\n" +
	"make test-fast                         # quick check while you work\n" +
	"make test                              # every test, with the race detector\n" +
	"make verify                            # everything CI runs; ends with \"Package verification passed.\"\n" +
	"go test -count=1 -run '^TestName$' -v . # one test\n" +
	"make coverage                          # then open coverage/index.html: red lines never ran\n" +
	"```\n\n" +
	"Each package prints `ok` or `FAIL`; any failure makes the command exit with an error. " +
	"The last lines of `make coverage` show the percentage and the gate: `PASS` (at or above your baseline), " +
	"`FAIL` (below it) or `NOT RUN` (no baseline yet). A new library has no code, so coverage is N/A until you add some. " +
	"Then record your own baseline with `make coverage-baseline` and commit `.coverage-baseline.json`.\n\n" +
	"See [testing and coverage](docs/TESTING_AND_COVERAGE.md) for the reports, the regression gate and pull-request evidence.\n"
