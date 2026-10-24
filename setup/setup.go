// The setup command is invoked by Goravel's package:install and package:uninstall.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	contractsmodify "github.com/goravel/framework/contracts/packages/modify"
	"github.com/goravel/framework/packages"
	"github.com/goravel/framework/packages/modify"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

func main() {
	if err := run(os.Args); err != nil {
		fail(err)
	}
}

// run validates the native setup arguments before resolving any application
// path. Goravel's Execute reports modifier errors and exits non-zero itself.
func run(args []string) error {
	if err := validateArguments(args[1:]); err != nil {
		return err
	}
	setup := packages.Setup(args)
	host, err := installation.New(setup.Paths(), filepath.Join("stubs", metadata.Name))
	if err != nil {
		return err
	}
	setup.Install(modify.Call(func(_ []contractsmodify.Option) error {
		return install(host)
	})).Uninstall(modify.Call(func(_ []contractsmodify.Option) error {
		return host.Uninstall()
	})).Execute()
	return nil
}

func validateArguments(args []string) error {
	actions := 0
	for _, arg := range args {
		if arg == "--force" || arg == "-f" || strings.HasPrefix(arg, "--force=") {
			return fmt.Errorf("--force is not supported by package setup: setup preserves published files and must report all wiring errors; use vendor:publish --force only when intentionally replacing a published file")
		}
		if arg == "install" || arg == "uninstall" {
			actions++
		}
	}
	if actions != 1 {
		return fmt.Errorf("specify exactly one action: install or uninstall (normally through Goravel package:install or package:uninstall)")
	}
	return nil
}

// install wires the package; application-owned delivery first transfers the
// complete source into a host-owned local module, exactly once.
func install(host installation.Host) error {
	if metadata.Delivery == "application-owned" {
		plan, err := host.PrepareAdoption(installation.AdoptionOptions{})
		if err != nil {
			return err
		}
		if plan.AlreadyOwned {
			return host.Sync(metadata.WithMigrations)
		}
		return plan.Apply(context.Background())
	}
	return host.Sync(metadata.WithMigrations)
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "%s setup: %v\n", metadata.Name, err)
	os.Exit(1)
}
