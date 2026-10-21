package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func (a application) serveWatch(ctx context.Context) error {
	for _, name := range []string{".air.toml", "tools/go.mod", "tools/go.sum"} {
		if _, err := readRegularFile(filepath.Join(a.workbench, filepath.FromSlash(name))); err != nil {
			return fmt.Errorf("prepare live reload: %w; restore workbench/%s or use serve --no-watch", err, name)
		}
	}
	directory, err := os.MkdirTemp("", "goravel-workbench-air-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	binary := filepath.Join(directory, "air")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	// The tool has its own pinned module so Air cannot change the package's or
	// application's runtime dependencies. Go's build cache makes later starts fast.
	a.message("Preparing Air live reload...", "36")
	tool := a
	tool.environment = append(append([]string(nil), a.environment...), "GOWORK=off")
	if err := tool.runCommand(ctx, a.goBinary, filepath.Join(a.workbench, "tools"), false,
		"build", "-mod=readonly", "-o", binary, "github.com/air-verse/air"); err != nil {
		return err
	}
	// Air invokes the Go compiler through PATH. Match the toolchain which is
	// already running this helper, including one selected by GOTOOLCHAIN.
	a.environment = watchEnvironment(a.environment, a.goBinary)
	a.message("Watching package and workbench files. Save changes, then refresh your browser. Press Ctrl+C to stop.", "1;36")
	return a.runCommand(ctx, binary, a.workbench, false, "-c", ".air.toml")
}

func watchEnvironment(environment []string, goBinary string) []string {
	result := make([]string, 0, len(environment)+1)
	path := ""
	for _, entry := range environment {
		key, value, _ := strings.Cut(entry, "=")
		if key == "PATH" || (runtime.GOOS == "windows" && strings.EqualFold(key, "PATH")) {
			path = value
			continue
		}
		// Air's global working-directory override must not move this application
		// away from its .env, resources, and database in workbench/.
		if key != "air_wd" {
			result = append(result, entry)
		}
	}
	path = filepath.Dir(goBinary) + string(os.PathListSeparator) + path
	return append(result, "PATH="+path)
}
