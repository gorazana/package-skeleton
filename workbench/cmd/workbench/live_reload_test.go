package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Exercise the development command across real processes and two Go modules.
// A browser refresh must see package and application edits without restarting
// the command. A small HTTP app keeps the watcher test independent of Goravel's
// process-global facades; the workbench suite separately boots the native app.
func TestServeReloadsPackageAndWorkbench(t *testing.T) {
	// macOS exposes its temporary directory through a /var symlink. Go's
	// workspace paths and the shell's physical working directory must agree.
	temporary, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(temporary, "package with spaces")
	workbench := filepath.Join(root, "workbench")
	if err := os.MkdirAll(filepath.Join(workbench, "resources", "views"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/parcel\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(workbench, "go.mod"), "module example.com/parcel/workbench\n\ngo 1.25.0\n\nrequire example.com/parcel v0.0.0\n\nreplace example.com/parcel => ..\n")
	workspacePath := filepath.Join(root, "go.work")
	writeFile(t, workspacePath, "go 1.25.0\n\nuse (\n.\n./workbench\n)\n")
	writeFile(t, filepath.Join(workbench, ".env.example"), "APP_KEY=fixture-key\nRELOAD_MARKER=env-before\n")
	packagePath := filepath.Join(root, "parcel.go")
	packageSource := "package parcel\nfunc Greeting() string { return \"package-before\" }\n"
	writeFile(t, packagePath, packageSource)
	mainPath := filepath.Join(workbench, "main.go")
	writeFile(t, mainPath, reloadFixtureSource)
	viewPath := filepath.Join(workbench, "resources", "views", "greeting.tmpl")
	writeFile(t, viewPath, "view-before")
	if err := os.MkdirAll(filepath.Join(workbench, "storage", "logs"), 0755); err != nil {
		t.Fatal(err)
	}
	runtimePath := filepath.Join(workbench, "storage", "logs", "runtime.go")
	writeFile(t, runtimePath, "runtime output must not rebuild\n")
	// These files are absent before the regression is fixed. With the old
	// command the app starts successfully, then the first edit remains stale.
	for _, name := range []string{".air.toml", "tools/go.mod", "tools/go.sum"} {
		contents, err := os.ReadFile(filepath.Join("../..", filepath.FromSlash(name)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(workbench, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, string(contents))
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	goBinary, err := currentGoBinary()
	if err != nil {
		t.Fatal(err)
	}
	var output synchronizedBuffer
	app := application{
		workbench: workbench, goBinary: goBinary,
		environment: append(os.Environ(), "WORKBENCH_TEST_ADDRESS="+address, "GOWORK="+workspacePath, "GOFLAGS=-buildvcs=false", "NO_COLOR=1"),
		stdin:       strings.NewReader(""), stdout: &output, stderr: &output, execute: executeCommand,
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- app.run(ctx, []string{"serve"}) }()
	stopped := false
	t.Cleanup(func() {
		cancel()
		if !stopped {
			select {
			case <-done:
			case <-time.After(15 * time.Second):
				t.Error("development command did not stop after cancellation")
			}
		}
	})
	client := &http.Client{Timeout: time.Second}
	url := "http://" + address
	request := func() (string, string, error) {
		response, err := client.Get(url)
		if err != nil {
			return "", "", err
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		return string(body), response.Header.Get("X-Process-ID"), err
	}
	await := func(description string, timeout time.Duration, condition func() bool) {
		t.Helper()
		deadline := time.NewTimer(timeout)
		defer deadline.Stop()
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			if condition() {
				return
			}
			select {
			case code := <-done:
				stopped = true
				t.Fatalf("%s: command exited %d\n%s", description, code, output.String())
			case <-deadline.C:
				t.Fatalf("%s never became visible\n%s", description, output.String())
			case <-ticker.C:
			}
		}
	}
	want := "package-before/workbench-before/env-before/view-before"
	awaitBody := func(description string, timeout time.Duration) {
		t.Helper()
		await(description, timeout, func() bool { body, _, err := request(); return err == nil && body == want })
	}
	awaitBody("initial application", 3*time.Minute)
	packageSource = strings.ReplaceAll(packageSource, "package-before", "package-after")
	// Atomic saves are common in editors and must remain watched after rename.
	writeFile(t, packagePath+".new", packageSource)
	if err := os.Rename(packagePath+".new", packagePath); err != nil {
		t.Fatal(err)
	}
	want = strings.ReplaceAll(want, "package-before", "package-after")
	awaitBody("parent package change", 30*time.Second)
	writeFile(t, mainPath, strings.ReplaceAll(reloadFixtureSource, "workbench-before", "workbench-after"))
	want = strings.ReplaceAll(want, "workbench-before", "workbench-after")
	awaitBody("workbench source change", 30*time.Second)
	envPath := filepath.Join(workbench, ".env")
	writeFile(t, envPath, strings.ReplaceAll(readFile(t, envPath), "env-before", "env-after"))
	want = strings.ReplaceAll(want, "env-before", "env-after")
	awaitBody("environment change", 30*time.Second)
	writeFile(t, viewPath, "view-after")
	want = strings.ReplaceAll(want, "view-before", "view-after")
	awaitBody("view change", 30*time.Second)

	writeFile(t, packagePath, "package parcel\nthis does not compile\n")
	await("build error", 30*time.Second, func() bool { return strings.Contains(output.String(), "failed to build") })
	await("stale server shutdown", 10*time.Second, func() bool { _, _, err := request(); return err != nil })
	writeFile(t, packagePath, packageSource)
	awaitBody("recovery after fixing the build", 30*time.Second)

	_, pid, err := request()
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, runtimePath, "changed runtime output must not rebuild\n")
	// Observe beyond the configured debounce to catch output-triggered loops.
	end := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(end) {
		body, currentPID, err := request()
		if err != nil || body != want || currentPID != pid {
			t.Fatalf("runtime output restarted the app: %q, pid %q, error %v\n%s", body, currentPID, err, output.String())
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	select {
	case code := <-done:
		stopped = true
		if code != 130 {
			t.Fatalf("cancelled command exit = %d, want 130\n%s", code, output.String())
		}
	case <-time.After(15 * time.Second):
		t.Fatalf("watcher did not stop\n%s", output.String())
	}
	if _, _, err := request(); err == nil {
		t.Fatal("server still accepts requests after the watcher stopped")
	}
	if got := readFile(t, envPath); got != "APP_KEY=fixture-key\nRELOAD_MARKER=env-after\n" {
		t.Fatalf("reload changed environment settings: %q", got)
	}
}

type synchronizedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *synchronizedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *synchronizedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

const reloadFixtureSource = `package main
import (
 "fmt"
 "net/http"
 "os"
 "strings"
 "example.com/parcel"
)
func main() {
 environment, err := os.ReadFile(".env"); if err != nil { panic(err) }
 marker := ""
 for _, line := range strings.Split(string(environment), "\n") {
  if value, ok := strings.CutPrefix(line, "RELOAD_MARKER="); ok { marker = value }
 }
 view, err := os.ReadFile("resources/views/greeting.tmpl"); if err != nil { panic(err) }
 http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("X-Process-ID", fmt.Sprint(os.Getpid()))
  fmt.Fprintf(w, "%s/workbench-before/%s/%s", parcel.Greeting(), marker, view)
 })
 if err := http.ListenAndServe(os.Getenv("WORKBENCH_TEST_ADDRESS"), nil); err != nil { panic(err) }
}
`
