// Command workbench prepares and runs a package's native Goravel workbench.
// It intentionally uses only the standard library so it can bootstrap package
// dependencies before any Goravel application is compiled or started.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	os.Exit(mainExit())
}

func mainExit() int {
	workbench, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "workbench: determine workbench directory:", err)
		return 1
	}
	goBinary, err := currentGoBinary()
	if err != nil {
		fmt.Fprintln(os.Stderr, "workbench:", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	app := application{
		workbench: workbench, goBinary: goBinary, environment: os.Environ(),
		stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr, execute: executeCommand,
	}
	return app.run(ctx, os.Args[1:])
}
