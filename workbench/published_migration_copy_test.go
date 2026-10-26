package main_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCopyWorkbenchSourcePreservesEmbeddedResources(t *testing.T) {
	source, host := filepath.Join(t.TempDir(), "source"), filepath.Join(t.TempDir(), "host")
	fixtures := map[string]string{
		"go.mod": "module example.org/copied-host\n\ngo 1.25.0\n",
		"main.go": `package main
import _ "embed"
//go:embed resources/templates/page.html
var page string
//go:embed resources/css/site.css
var style string
//go:embed dist/app.css
var bundle string
func main() {}
`,
		"workbench_test.go": `package main
import "testing"
func TestEmbeddedHost(t *testing.T) {
    if page != "<h1>Host template</h1>" || style != "body { color: teal; }" || bundle != "generated" { t.Fatal("missing embedded resources") }
}
`,
		"resources/templates/page.html": "<h1>Host template</h1>",
		"resources/css/site.css":        "body { color: teal; }",
		"resources/css/local.css":       "body { margin: 0; }",
		"resources/images/icon.svg":     "<svg></svg>",
		"config/app.go":                 "package config\n",
		"parent_test.go":                "package main\nfunc init() { panic(\"parent test copied\") }\n",
		"resources/parent_test.go":      "package resources\n",
		".env":                          "PRIVATE=value",
		".env.local":                    "PRIVATE=value",
		"config/private.json":           `{"token":"private"}`,
		"config/credentials.yaml":       "token: private",
		"config/secrets.toml":           "token = 'private'",
		"config/app.local.yaml":         "token: private",
		"certificates/private.key":      "private key",
		"database/app.sqlite":           "database",
		"database/app.sqlite-wal":       "journal",
		"database/cache.db":             "database",
		"runtime/server.log":            "log",
		"runtime/server.log.1":          "old log",
		"logs/output.txt":               "log",
		"storage/public/upload.txt":     "private upload",
		"build/generated.go":            "package build\n",
		"dist/app.css":                  "generated",
		".git/config":                   "private",
		"vendor/dependency/source.go":   "package dependency\n",
		"node_modules/asset/style.css":  "generated",
		"tools/go.mod":                  "module tools\n",
		"tools/tool.go":                 "package tools\n",
		"nested-module/go.mod":          "module nested\n",
		"nested-module/main.go":         "package nested\n",
	}
	for name, content := range fixtures {
		path := filepath.Join(source, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyWorkbenchSource(t, source, host)
	for _, name := range []string{"go.mod", "main.go", "workbench_test.go", "resources/templates/page.html", "resources/css/site.css", "resources/css/local.css", "resources/images/icon.svg", "config/app.go", "dist/app.css"} {
		content, err := os.ReadFile(filepath.Join(host, filepath.FromSlash(name)))
		if err != nil || string(content) != fixtures[name] {
			t.Errorf("copied source %s: %q (%v)", name, content, err)
		}
		delete(fixtures, name)
	}
	for name := range fixtures {
		if _, err := os.Lstat(filepath.Join(host, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("copied private, runtime, recursive test or tool file %s (%v)", name, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "test", "-count=1", "-run=^TestEmbeddedHost$", "./...")
	command.Dir = host
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("copied host must compile its embedded resources and process helper test: %v\n%s", err, output)
	}
}
