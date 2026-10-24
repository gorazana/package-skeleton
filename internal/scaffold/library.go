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
		"package_test.go":       "package " + result.Package + "\n\nimport \"testing\"\n\nfunc TestPackageCompiles(t *testing.T) {}\n",
		"README.md":             "# " + RepositoryName(result.Module) + "\n\n" + result.Description + "\n\nModule: " + result.Module + "\n\nEmbedded Go library: no Goravel dependency or published resources.\n",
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
	sources[".gitignore"] = "/vendor/\n/.build/\n/coverage.out\n__pycache__/\n*.py[cod]\n"
	sources["Makefile"] = "GO ?= go\n.PHONY: test vet verify\ntest:\n\t$(GO) test -race -count=1 ./...\nvet:\n\t$(GO) vet ./...\nverify:\n\tbash scripts/ci/verify.sh\n"
	files := make([]file, 0, len(sources)+1)
	for name, content := range sources {
		files = append(files, file{name: name, data: []byte(content), mode: 0644})
	}
	files = append(files, file{name: "LICENSE", data: license, mode: 0644})
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files, nil
}
