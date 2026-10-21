package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type command struct {
	name           string
	args           []string
	dir            string
	env            []string
	stdin          io.Reader
	stdout, stderr io.Writer
}

type commandRunner func(context.Context, command) error

type application struct {
	workbench, goBinary string
	environment         []string
	stdin               io.Reader
	stdout, stderr      io.Writer
	execute             commandRunner
}

func (a application) run(ctx context.Context, args []string) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h")) {
		a.help()
		return 0
	}
	noWatch := len(args) == 2 && args[0] == "serve" && args[1] == "--no-watch"
	if !noWatch && (len(args) != 1 || (args[0] != "setup" && args[0] != "install" && args[0] != "serve")) {
		fmt.Fprintln(a.stderr, "workbench: choose setup, install, or serve [--no-watch]")
		a.help()
		return 2
	}
	program := nativeProgram{app: a}
	defer program.close()
	if err := a.setup(ctx, &program); err != nil {
		return a.fail(err)
	}
	a.message("Workbench is ready.", "32")
	if args[0] == "serve" {
		if !noWatch {
			if err := a.serveWatch(ctx); err != nil {
				return a.fail(err)
			}
			return 0
		}
		binary, err := program.build(ctx)
		if err == nil {
			a.message("Starting the Goravel workbench. Press Ctrl+C to stop.", "1;36")
			err = a.runCommand(ctx, binary, a.workbench, false)
		}
		if err != nil {
			return a.fail(err)
		}
	}
	return 0
}

func (a application) fail(err error) int {
	if errors.Is(err, context.Canceled) {
		a.message("Workbench stopped.", "33")
		return 130
	}
	fmt.Fprintln(a.stderr, "workbench:", err)
	return 1
}

func (a application) help() {
	a.message("Goravel package workbench", "1;36")
	fmt.Fprintln(a.stdout, "\nRun from your package root:")
	fmt.Fprintln(a.stdout, "  go run -C workbench ./cmd/workbench serve")
	fmt.Fprintln(a.stdout, "\nOr run inside workbench/:")
	fmt.Fprintln(a.stdout, "  go run ./cmd/workbench serve             Prepare, watch, and rebuild with Air")
	fmt.Fprintln(a.stdout, "  go run ./cmd/workbench serve --no-watch  Build and run once")
	fmt.Fprintln(a.stdout, "  go run ./cmd/workbench setup             Prepare dependencies, .env, and APP_KEY")
	fmt.Fprintln(a.stdout, "  go run ./cmd/workbench install           Alias for setup")
	fmt.Fprintln(a.stdout, "\nExisting environment settings and application keys are preserved.")
}

func (a application) setup(ctx context.Context, program *nativeProgram) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	workbench := a.workbench
	if err := validateWorkspace(workbench); err != nil {
		return err
	}
	if err := validateEnvironment(workbench); err != nil {
		return err
	}
	for _, directory := range []string{filepath.Dir(workbench), workbench} {
		a.message(fmt.Sprintf("Downloading Go dependencies in %s...", directory), "36")
		if err := a.runCommand(ctx, a.goBinary, directory, false, "mod", "download"); err != nil {
			return err
		}
	}
	path := filepath.Join(workbench, ".env")
	contents, created, err := ensureEnvironment(workbench)
	if err != nil {
		return err
	}
	if created {
		a.message("Created workbench/.env.", "32")
	} else {
		a.message("Using existing workbench/.env.", "32")
	}
	if key, _ := environmentValue(a.environment, "APP_KEY"); strings.TrimSpace(key) != "" {
		a.message("Using APP_KEY from the process environment.", "32")
		return nil
	}
	prepared, hasKey, err := prepareKey(contents)
	if err != nil {
		return fmt.Errorf("prepare %s: %w", path, err)
	}
	if hasKey {
		a.message("Keeping the existing application key.", "32")
		return nil
	}
	binary, err := program.build(ctx)
	if err != nil {
		return err
	}
	staged, err := stageEnvironment(workbench, prepared)
	if err != nil {
		return err
	}
	defer removeStagedEnvironment(staged)
	a.message("Generating the application key with Goravel...", "36")
	// Goravel recognizes --env before Artisan dispatch. Isolate its write so a
	// native failure cannot truncate an existing environment or custom setting.
	if err := a.runCommand(ctx, binary, workbench, true, "--env="+staged, "artisan", "key:generate"); err != nil {
		return err
	}
	generated, err := readRegularFile(staged)
	if err != nil {
		return err
	}
	if !keyGenerationComplete(prepared, generated) {
		return fmt.Errorf("Goravel key:generate did not produce a complete APP_KEY update for %s; check APP_ENV and file write permissions, then rerun setup", path)
	}
	if err := replaceEnvironment(staged, path, contents); err != nil {
		return err
	}
	a.message("Application key generated.", "32")
	return nil
}

func (a application) runCommand(ctx context.Context, name, directory string, quiet bool, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	stdout, stderr := a.stdout, a.stderr
	stdin := a.stdin
	if quiet {
		stdout, stderr = io.Discard, io.Discard
		// Quiet key generation must never wait for an invisible production
		// confirmation prompt. Its persisted-key postcondition reports failure.
		stdin = nil
	}
	err := a.execute(ctx, command{
		name: name, args: args, dir: directory, env: a.environment,
		stdin: stdin, stdout: stdout, stderr: stderr,
	})
	if err != nil {
		return fmt.Errorf("%s %s failed in %s: %w", filepath.Base(name), strings.Join(args, " "), directory, err)
	}
	return nil
}

type nativeProgram struct {
	app       application
	binary    string
	directory string
}

func (p *nativeProgram) build(ctx context.Context) (string, error) {
	if p.binary != "" {
		return p.binary, nil
	}
	directory, err := os.MkdirTemp("", "goravel-workbench-")
	if err != nil {
		return "", err
	}
	p.directory = directory
	p.binary = filepath.Join(directory, "workbench")
	if runtime.GOOS == "windows" {
		p.binary += ".exe"
	}
	p.app.message("Building the native Goravel workbench...", "36")
	if err := p.app.runCommand(ctx, p.app.goBinary, p.app.workbench, false, "build", "-o", p.binary, "."); err != nil {
		return "", err
	}
	return p.binary, nil
}

func (p *nativeProgram) close() {
	if p.directory != "" {
		_ = os.RemoveAll(p.directory)
	}
}
