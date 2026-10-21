package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

const generatedKey = "12345678901234567890123456789012"

func TestWorkspaceValidationUsesWorkbenchDirectory(t *testing.T) {
	root := fixture(t, "APP_KEY=\n")
	if err := validateWorkspace(filepath.Join(root, "workbench")); err != nil {
		t.Fatalf("valid workbench directory was rejected: %v", err)
	}
	for _, directory := range []string{root, t.TempDir()} {
		if err := validateWorkspace(directory); err == nil {
			t.Errorf("accepted %q as the workbench working directory", directory)
		}
	}
}

// These tests use real temporary files. Only child processes are substituted:
// downloading modules and launching a long-running server are external effects.
func TestSetupPreparesFreshWorkbench(t *testing.T) {
	root := fixture(t, "APP_NAME=Workbench\nAPP_KEY=\nCUSTOM_SETTING=keep-me\n")
	var output bytes.Buffer
	var calls []command
	app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
		calls = append(calls, cmd)
		if isKeyCommand(cmd) {
			path := keyEnvironmentPath(cmd)
			content := readFile(t, path)
			if content != "APP_NAME=Workbench\nAPP_KEY=\nCUSTOM_SETTING=keep-me\n" {
				t.Fatalf("key generation received unexpected environment: %q", content)
			}
			writeFile(t, path, strings.Replace(content, "APP_KEY=", "APP_KEY="+generatedKey, 1))
			fmt.Fprintln(cmd.stdout, generatedKey)
		}
		return nil
	})
	if code := app.run(context.Background(), []string{"setup"}); code != 0 {
		t.Fatalf("setup exit = %d: %s", code, output.String())
	}
	assertCommands(t, calls, root, [][]string{{"mod", "download"}, {"mod", "download"}, {"build", "-o", "<binary>", "."}, {"--env=<temporary>", "artisan", "key:generate"}})
	if got := readFile(t, filepath.Join(root, "workbench", ".env")); got != "APP_NAME=Workbench\nAPP_KEY="+generatedKey+"\nCUSTOM_SETTING=keep-me\n" {
		t.Fatalf("unexpected persisted environment: %q", got)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(root, "workbench", ".env"))
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("created .env permissions: %v, %v; want 0600", info, err)
		}
	}
	if strings.Contains(output.String(), generatedKey) || strings.Contains(output.String(), "\x1b[") {
		t.Fatalf("setup disclosed a key or colored redirected output: %q", output.String())
	}
}

func TestSetupPreservesExistingEnvironmentOnEveryRun(t *testing.T) {
	root := fixture(t, "APP_KEY=\nCUSTOM_SETTING=template\n")
	path := filepath.Join(root, "workbench", ".env")
	want := "# Personal settings\r\nAPP_KEY=existing-private-key\r\nCUSTOM_SETTING=custom\r\n"
	writeFile(t, path, want)
	var output bytes.Buffer
	for _, action := range []string{"setup", "install", "setup"} {
		var calls []command
		app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
			calls = append(calls, cmd)
			return nil
		})
		if code := app.run(context.Background(), []string{action}); code != 0 {
			t.Fatalf("%s exit = %d: %s", action, code, output.String())
		}
		assertCommands(t, calls, root, [][]string{{"mod", "download"}, {"mod", "download"}})
		if got := readFile(t, path); got != want {
			t.Fatalf("%s changed existing settings: %q", action, got)
		}
	}
	if strings.Contains(output.String(), "existing-private-key") {
		t.Fatal("existing APP_KEY was disclosed")
	}
}

func TestSetupAddsMissingOrNormalizesEmptyKeyBeforeNativeGeneration(t *testing.T) {
	for _, example := range []struct{ name, before, prepared string }{
		{"missing", "CUSTOM_SETTING=keep-me", "CUSTOM_SETTING=keep-me\nAPP_KEY=\n"},
		{"empty", "APP_KEY=\nCUSTOM_SETTING=keep-me\n", "APP_KEY=\nCUSTOM_SETTING=keep-me\n"},
		{"double quoted", "APP_KEY=\"\"\nCUSTOM_SETTING=keep-me\n", "APP_KEY=\nCUSTOM_SETTING=keep-me\n"},
		{"single quoted", "APP_KEY=''\nCUSTOM_SETTING=keep-me\n", "APP_KEY=\nCUSTOM_SETTING=keep-me\n"},
		{"spaces and comment", " export APP_KEY = \"\" # generated here\r\nCUSTOM_SETTING=keep-me\r\n", " export APP_KEY= # generated here\r\nCUSTOM_SETTING=keep-me\r\n"},
		{"commented key", "# APP_KEY=unused\nCUSTOM_SETTING=keep-me\n", "APP_KEY=\n# APP_KEY=unused\nCUSTOM_SETTING=keep-me\n"},
	} {
		t.Run(example.name, func(t *testing.T) {
			root := fixture(t, "APP_KEY=\n")
			path := filepath.Join(root, "workbench", ".env")
			writeFile(t, path, example.before)
			var output bytes.Buffer
			called := false
			app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
				if isKeyCommand(cmd) {
					called = true
					keyPath := keyEnvironmentPath(cmd)
					content := readFile(t, keyPath)
					if content != example.prepared {
						t.Errorf("native generation received %q; want %q", content, example.prepared)
					}
					// Goravel replaces the first exact APP_KEY=<configured value>.
					writeFile(t, keyPath, strings.Replace(content, "APP_KEY=", "APP_KEY="+generatedKey, 1))
				}
				return nil
			})
			if code := app.run(context.Background(), []string{"setup"}); code != 0 || !called {
				t.Fatalf("setup exit = %d, key generation = %v: %s", code, called, output.String())
			}
		})
	}
}

func TestSetupPreservesNoncanonicalExistingKeys(t *testing.T) {
	for _, contents := range []string{
		"APP_KEY: 12345678901234567890123456789012\nCUSTOM=keep\n",
		"APP_KEY: existing=key\nCUSTOM=keep\n",
		"export\tAPP_KEY=12345678901234567890123456789012\nCUSTOM=keep\n",
		"\ufeffAPP_KEY=12345678901234567890123456789012\nCUSTOM=keep\n",
	} {
		root := fixture(t, "APP_KEY=\n")
		path := filepath.Join(root, "workbench", ".env")
		writeFile(t, path, contents)
		var output bytes.Buffer
		var calls []command
		app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
			calls = append(calls, cmd)
			return nil
		})
		if code := app.run(context.Background(), []string{"setup"}); code != 0 {
			t.Fatalf("setup with existing valid key failed: %s", output.String())
		}
		if len(calls) != 2 || readFile(t, path) != contents {
			t.Fatal("valid existing dotenv key was not preserved")
		}
	}
}

func TestFailedNativeGenerationPreservesOriginalEnvironment(t *testing.T) {
	for _, example := range []struct {
		name, content string
		err           error
	}{
		{"nonzero error", "partial write\n", errors.New("native write failed")},
		{"empty key", "partial write\n", nil},
		{"truncated custom settings", "APP_KEY=" + generatedKey + "\n", nil},
	} {
		t.Run(example.name, func(t *testing.T) {
			root := fixture(t, "APP_KEY=\n")
			path := filepath.Join(root, "workbench", ".env")
			original := "APP_KEY=\"\"\nCUSTOM_SETTING=do-not-lose\n"
			writeFile(t, path, original)
			if err := os.Chmod(path, 0640); err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
				if isKeyCommand(cmd) {
					writeFile(t, keyEnvironmentPath(cmd), example.content)
					return example.err
				}
				return nil
			})
			if code := app.run(context.Background(), []string{"setup"}); code != 1 {
				t.Fatalf("setup exit = %d after native key failure; want 1", code)
			}
			if readFile(t, path) != original {
				t.Fatal("failed key generation changed existing environment contents")
			}
			assertNoStagedEnvironment(t, filepath.Dir(path))
		})
	}
}

func TestSuccessfulNativeGenerationPreservesEnvironmentPermissions(t *testing.T) {
	root := fixture(t, "APP_KEY=\n")
	path := filepath.Join(root, "workbench", ".env")
	writeFile(t, path, "APP_KEY=\"\"\nCUSTOM_SETTING=keep-me\n")
	if err := os.Chmod(path, 0640); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
		if isKeyCommand(cmd) {
			keyPath := keyEnvironmentPath(cmd)
			writeFile(t, keyPath, strings.Replace(readFile(t, keyPath), "APP_KEY=", "APP_KEY="+generatedKey, 1))
		}
		return nil
	})
	if code := app.run(context.Background(), []string{"setup"}); code != 0 {
		t.Fatalf("setup failed: %s", output.String())
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0640 {
		t.Fatalf("existing .env mode = %v, want 0640", info.Mode().Perm())
	}
	assertNoStagedEnvironment(t, filepath.Dir(path))
}

func TestSetupDoesNotOverwriteConcurrentEnvironmentChanges(t *testing.T) {
	root := fixture(t, "APP_KEY=\n")
	path := filepath.Join(root, "workbench", ".env")
	writeFile(t, path, "APP_KEY=\nCUSTOM_SETTING=original\n")
	operatorChange := "APP_KEY=operator-key\nCUSTOM_SETTING=changed-while-building\n"
	var output bytes.Buffer
	app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
		if isKeyCommand(cmd) {
			keyPath := keyEnvironmentPath(cmd)
			writeFile(t, keyPath, strings.Replace(readFile(t, keyPath), "APP_KEY=", "APP_KEY="+generatedKey, 1))
			writeFile(t, path, operatorChange)
		}
		return nil
	})
	if code := app.run(context.Background(), []string{"setup"}); code != 1 || readFile(t, path) != operatorChange {
		t.Fatalf("setup overwrote or did not report concurrent changes: exit = %d, output: %s", code, output.String())
	}
	assertNoStagedEnvironment(t, filepath.Dir(path))
}

func TestSetupHonorsAPPKEYFromProcessEnvironment(t *testing.T) {
	root := fixture(t, "APP_KEY=\nCUSTOM_SETTING=keep-me\n")
	var output bytes.Buffer
	var calls []command
	app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
		calls = append(calls, cmd)
		return nil
	})
	app.environment = append(app.environment, "APP_KEY=external-private-key")
	if code := app.run(context.Background(), []string{"setup"}); code != 0 {
		t.Fatalf("setup exit = %d: %s", code, output.String())
	}
	if len(calls) != 2 {
		t.Fatalf("external key should need only module downloads, got %d commands", len(calls))
	}
	for _, call := range calls {
		if !reflect.DeepEqual(call.env, app.environment) {
			t.Error("inherited APP_KEY was not passed to the child process")
		}
	}
	if got := readFile(t, filepath.Join(root, "workbench", ".env")); got != "APP_KEY=\nCUSTOM_SETTING=keep-me\n" {
		t.Fatalf("external APP_KEY unexpectedly changed .env: %q", got)
	}
	if strings.Contains(output.String(), "external-private-key") {
		t.Fatal("process APP_KEY was disclosed")
	}
}

func TestSetupVerifiesNativeKeyGenerationActuallyChangedTheFile(t *testing.T) {
	root := fixture(t, "APP_KEY=\n")
	var output bytes.Buffer
	app := testApplication(root, &output, func(ctx context.Context, cmd command) error { return nil })
	if code := app.run(context.Background(), []string{"setup"}); code != 1 {
		t.Fatalf("setup exit = %d after native key generation left APP_KEY empty; want 1", code)
	}
	if !strings.Contains(output.String(), "APP_KEY") || !strings.Contains(output.String(), filepath.Join(root, "workbench", ".env")) {
		t.Fatalf("failure is not actionable: %s", output.String())
	}
}

func TestServeWithoutWatchPreparesThenRunsNativeApplication(t *testing.T) {
	for _, hasKey := range []bool{false, true} {
		t.Run(fmt.Sprintf("existing_key_%t", hasKey), func(t *testing.T) {
			root := fixture(t, "APP_KEY=\n")
			if hasKey {
				writeFile(t, filepath.Join(root, "workbench", ".env"), "APP_KEY=existing-key\n")
			}
			var output bytes.Buffer
			var calls []command
			app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
				calls = append(calls, cmd)
				if isKeyCommand(cmd) {
					writeFile(t, keyEnvironmentPath(cmd), "APP_KEY="+generatedKey+"\n")
				}
				return nil
			})
			if code := app.run(context.Background(), []string{"serve", "--no-watch"}); code != 0 {
				t.Fatalf("serve exit = %d: %s", code, output.String())
			}
			want := [][]string{{"mod", "download"}, {"mod", "download"}, {"build", "-o", "<binary>", "."}}
			if !hasKey {
				want = append(want, []string{"--env=<temporary>", "artisan", "key:generate"})
			}
			want = append(want, nil)
			assertCommands(t, calls, root, want)
		})
	}
}

func TestFailuresStopBeforeLaterCommandsAndIncludeWorkingDirectory(t *testing.T) {
	for _, failedStep := range []int{0, 1, 2, 3, 4} {
		t.Run(fmt.Sprintf("command_%d", failedStep), func(t *testing.T) {
			root := fixture(t, "APP_KEY=\n")
			var output bytes.Buffer
			var calls []command
			app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
				calls = append(calls, cmd)
				if len(calls)-1 == failedStep {
					return errors.New("child process failed")
				}
				if isKeyCommand(cmd) {
					writeFile(t, keyEnvironmentPath(cmd), "APP_KEY="+generatedKey+"\n")
				}
				return nil
			})
			if code := app.run(context.Background(), []string{"serve", "--no-watch"}); code != 1 {
				t.Fatalf("serve exit = %d after failed command; want 1: %s", code, output.String())
			}
			if len(calls) != failedStep+1 {
				t.Fatalf("ran %d commands after failure at %d", len(calls), failedStep)
			}
			if !strings.Contains(output.String(), calls[failedStep].dir) || !strings.Contains(output.String(), "child process failed") {
				t.Fatalf("failure did not include command working directory: %s", output.String())
			}
			for _, call := range calls {
				if len(call.args) == 4 && call.args[0] == "build" {
					if _, err := os.Stat(filepath.Dir(call.args[2])); !os.IsNotExist(err) {
						t.Errorf("failed command left a temporary binary directory: %v", err)
					}
				}
			}
		})
	}
}

func TestHelpAndInvalidArgumentsDoNotPrepareAnything(t *testing.T) {
	for _, example := range []struct {
		args []string
		code int
	}{
		{nil, 0}, {[]string{"--help"}, 0}, {[]string{"-h"}, 0}, {[]string{"help"}, 0},
		{[]string{"unknown"}, 2}, {[]string{"serve", "unexpected"}, 2},
		{[]string{"setup", "--no-watch"}, 2}, {[]string{"serve", "--no-watch", "unexpected"}, 2},
	} {
		t.Run(strings.Join(example.args, "_"), func(t *testing.T) {
			var output bytes.Buffer
			called := false
			app := testApplication(t.TempDir(), &output, func(ctx context.Context, cmd command) error {
				called = true
				return nil
			})
			if code := app.run(context.Background(), example.args); code != example.code {
				t.Errorf("exit = %d, want %d: %s", code, example.code, output.String())
			}
			if called || !strings.Contains(output.String(), "go run -C workbench ./cmd/workbench serve") {
				t.Fatalf("help/usage should show the first-run command without launching children: %s", output.String())
			}
		})
	}
}

func TestSetupRefusesUnsafeOrMissingFilesBeforeRunningCommands(t *testing.T) {
	for _, name := range []string{"go.mod", "workbench/go.mod", "workbench/.env", "workbench/.env.example"} {
		t.Run(name, func(t *testing.T) {
			root := fixture(t, "APP_KEY=\n")
			target := filepath.Join(t.TempDir(), "untouched")
			writeFile(t, target, "APP_KEY=do-not-change\n")
			path := filepath.Join(root, filepath.FromSlash(name))
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Skipf("cannot create symlink on this platform: %v", err)
			}
			var output bytes.Buffer
			called := false
			app := testApplication(root, &output, func(ctx context.Context, cmd command) error {
				called = true
				return nil
			})
			if code := app.run(context.Background(), []string{"setup"}); code != 1 || called {
				t.Fatalf("unsafe %s: exit = %d, child ran = %v: %s", name, code, called, output.String())
			}
			if !strings.Contains(output.String(), path) || readFile(t, target) != "APP_KEY=do-not-change\n" {
				t.Fatalf("unsafe path was not reported or its target changed: %s", output.String())
			}
		})
	}
	t.Run("wrong working directory", func(t *testing.T) {
		var output bytes.Buffer
		called := false
		root := t.TempDir()
		app := testApplication(root, &output, func(ctx context.Context, cmd command) error { called = true; return nil })
		if code := app.run(context.Background(), []string{"setup"}); code != 1 || called || !strings.Contains(output.String(), "package root") {
			t.Fatalf("wrong working directory: exit = %d, child ran = %v: %s", code, called, output.String())
		}
	})
}

func fixture(t *testing.T, template string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "workbench"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/parcel\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(root, "workbench", "go.mod"), "module example.com/parcel/workbench\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(root, "workbench", ".env.example"), template)
	return root
}

func testApplication(root string, output io.Writer, execute commandRunner) application {
	return application{
		workbench: filepath.Join(root, "workbench"), goBinary: "test-go", environment: []string{"PATH=/test/bin", "CUSTOM_ENV=kept"},
		stdin: strings.NewReader(""), stdout: output, stderr: output, execute: execute,
	}
}

func assertCommands(t *testing.T, calls []command, root string, args [][]string) {
	t.Helper()
	if len(calls) != len(args) {
		t.Fatalf("commands = %d, want %d: %+v", len(calls), len(args), calls)
	}
	binary := ""
	for i, call := range calls {
		directory := filepath.Join(root, "workbench")
		if i == 0 {
			directory = root
		}
		wantName := "test-go"
		wantArgs := append([]string(nil), args[i]...)
		if len(wantArgs) > 0 && wantArgs[0] == "build" && len(call.args) == 4 {
			binary = call.args[2]
			wantArgs[2] = binary
		} else if len(wantArgs) == 0 || wantArgs[0] == "--env=<temporary>" {
			wantName = binary
			if len(wantArgs) > 0 {
				wantArgs[0] = "--env=" + keyEnvironmentPath(call)
				if filepath.Dir(keyEnvironmentPath(call)) != filepath.Join(root, "workbench") || filepath.Base(keyEnvironmentPath(call)) == ".env" {
					t.Errorf("native key generation did not use a temporary environment file in workbench")
				}
			}
		}
		if call.name != wantName || call.dir != directory || !reflect.DeepEqual(call.args, wantArgs) {
			t.Errorf("command %d = %q %v in %q; want %q %v in %q", i, call.name, call.args, call.dir, wantName, wantArgs, directory)
		}
		if !reflect.DeepEqual(call.env, []string{"PATH=/test/bin", "CUSTOM_ENV=kept"}) {
			t.Errorf("command %d environment = %q; current process environment was not preserved", i, call.env)
		}
	}
	if binary != "" {
		if _, err := os.Stat(filepath.Dir(binary)); !os.IsNotExist(err) {
			t.Fatalf("temporary build directory survived command completion: %v", err)
		}
	}
}

func isKeyCommand(cmd command) bool {
	return len(cmd.args) >= 2 && reflect.DeepEqual(cmd.args[len(cmd.args)-2:], []string{"artisan", "key:generate"})
}

func keyEnvironmentPath(cmd command) string {
	for _, arg := range cmd.args {
		if path, ok := strings.CutPrefix(arg, "--env="); ok {
			return path
		}
	}
	return filepath.Join(cmd.dir, ".env")
}

func assertNoStagedEnvironment(t *testing.T, directory string) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(directory, ".env.workbench-*"))
	if err != nil || len(paths) != 0 {
		t.Fatalf("temporary environment file survived: paths=%v, error=%v", paths, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
