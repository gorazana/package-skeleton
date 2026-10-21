package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestExecutableRunsFromWorkbenchDirectory(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "workbench-command")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	goBinary := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goBinary += ".exe"
	}
	build := exec.Command(goBinary, "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build workbench command: %v\n%s", err, output)
	}
	t.Run("help works outside a workspace", func(t *testing.T) {
		cmd := exec.Command(binary, "--help")
		cmd.Dir = t.TempDir()
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("help failed: %v\n%s", err, output)
		}
		for _, usage := range []string{
			"go run -C workbench ./cmd/workbench serve",
			"go run ./cmd/workbench serve",
		} {
			if !strings.Contains(string(output), usage) {
				t.Errorf("help does not include %q:\n%s", usage, output)
			}
		}
	})
	t.Run("setup resolves the parent package", func(t *testing.T) {
		root := fixture(t, "APP_KEY=fixture-key\nCUSTOM_SETTING=preserved\n")
		workbench := filepath.Join(root, "workbench")
		cmd := exec.Command(binary, "setup")
		cmd.Dir = workbench
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("setup from workbench failed: %v\n%s", err, output)
		}
		if got := readFile(t, filepath.Join(workbench, ".env")); got != "APP_KEY=fixture-key\nCUSTOM_SETTING=preserved\n" {
			t.Fatalf("setup did not preserve the environment: %q", got)
		}
		if !strings.Contains(string(output), "Workbench is ready.") || strings.Contains(string(output), "fixture-key") {
			t.Fatalf("setup did not report success or disclosed its key:\n%s", output)
		}
		if _, err := os.Stat(filepath.Join(root, ".env")); !os.IsNotExist(err) {
			t.Fatalf("setup wrote outside the workbench: %v", err)
		}
	})
}

func TestExecuteCommandPreservesDirectoryEnvironmentAndStreams(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	var stdout, stderr bytes.Buffer
	cmd := command{
		name: executable, args: []string{"-test.run=^TestCommandHelperProcess$"}, dir: directory,
		env:   append(os.Environ(), "WORKBENCH_COMMAND_HELPER=echo", "WORKBENCH_CUSTOM_ENV=preserved"),
		stdin: strings.NewReader("test input"), stdout: &stdout, stderr: &stderr,
	}
	if err := executeCommand(context.Background(), cmd); err != nil {
		t.Fatalf("execute: %v: %s", err, stderr.String())
	}
	gotDirectory, remainingOutput, ok := strings.Cut(stdout.String(), "\n")
	if !ok || remainingOutput != "preserved\ntest input" || stderr.String() != "test error output" {
		t.Fatalf("unexpected command streams: stdout %q, stderr %q", stdout.String(), stderr.String())
	}
	wantDirectory, err := os.Stat(directory)
	if err != nil {
		t.Fatal(err)
	}
	actualDirectory, err := os.Stat(gotDirectory)
	if err != nil {
		t.Fatalf("inspect child working directory %q: %v", gotDirectory, err)
	}
	// Windows can report an 8.3 short path, while macOS can resolve a temporary
	// directory through a symlink. Compare directory identity, not its spelling.
	if !os.SameFile(wantDirectory, actualDirectory) {
		t.Fatalf("child working directory %q is not the requested directory %q", gotDirectory, directory)
	}
}

func TestExecuteCommandCancellationStopsTheChild(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	done := make(chan error, 1)
	go func() {
		done <- executeCommand(ctx, command{
			name: executable, args: []string{"-test.run=^TestCommandHelperProcess$"}, dir: t.TempDir(),
			env: append(os.Environ(), "WORKBENCH_COMMAND_HELPER=wait"), stdout: writer, stderr: io.Discard,
		})
	}()
	ready := make(chan error, 1)
	go func() {
		message := make([]byte, len("ready"))
		_, err := io.ReadFull(reader, message)
		if err == nil && string(message) != "ready" {
			err = fmt.Errorf("unexpected readiness message %q", message)
		}
		ready <- err
	}()
	select {
	case err := <-ready:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("child did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation error = %v, want context.Canceled", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancellation did not terminate and wait for the native child")
	}
}

func TestCommandHelperProcess(t *testing.T) {
	switch os.Getenv("WORKBENCH_COMMAND_HELPER") {
	case "echo":
		directory, err := os.Getwd()
		if err != nil {
			os.Exit(2)
		}
		fmt.Fprintln(os.Stdout, directory)
		fmt.Fprintln(os.Stdout, os.Getenv("WORKBENCH_CUSTOM_ENV"))
		_, _ = io.Copy(os.Stdout, os.Stdin)
		fmt.Fprint(os.Stderr, "test error output")
		os.Exit(0)
	case "wait":
		fmt.Fprint(os.Stdout, "ready")
		for {
			time.Sleep(time.Hour)
		}
	default:
		t.Skip("helper process only")
	}
}

func TestCurrentGoToolchainIsPreferredOverPATH(t *testing.T) {
	got, err := currentGoBinary()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		want += ".exe"
	}
	if got != want {
		t.Fatalf("Go executable = %s, want current toolchain %s", got, want)
	}
}

func TestColorRespectsExplicitDisablingAndRedirectedOutput(t *testing.T) {
	for _, example := range []struct {
		env  []string
		want bool
	}{
		{nil, true}, {[]string{"TERM=xterm-256color"}, true},
		{[]string{"NO_COLOR="}, false}, {[]string{"NO_COLOR=1"}, false},
		{[]string{"TERM=dumb"}, false},
	} {
		if got := colorAllowed(example.env); got != example.want {
			t.Errorf("colorAllowed(%q) = %v, want %v", example.env, got, example.want)
		}
	}
	var output bytes.Buffer
	app := testApplication(t.TempDir(), &output, nil)
	app.help()
	if strings.Contains(output.String(), "\x1b[") {
		t.Fatalf("redirected output includes ANSI color: %q", output.String())
	}
}

func TestCancelledCommandReturnsInterruptedStatusWithoutSideEffects(t *testing.T) {
	root := fixture(t, "APP_KEY=\n")
	var output bytes.Buffer
	called := false
	app := testApplication(root, &output, func(ctx context.Context, cmd command) error { called = true; return nil })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if code := app.run(ctx, []string{"setup"}); code != 130 || called {
		t.Fatalf("cancelled setup exit = %d, child ran = %v; want 130 and no subprocess", code, called)
	}
	if _, err := os.Stat(filepath.Join(root, "workbench", ".env")); !os.IsNotExist(err) {
		t.Fatalf("cancelled setup created .env: %v", err)
	}
}
