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
	setup := packages.Setup(os.Args)
	actions := 0
	for _, arg := range os.Args[1:] {
		if arg == "--force" || arg == "-f" || strings.HasPrefix(arg, "--force=") {
			fail(fmt.Errorf("--force is not supported by package setup: setup preserves published files and must report all wiring errors; use vendor:publish --force only when intentionally replacing a published file"))
		}
		if arg == "install" || arg == "uninstall" {
			actions++
		}
	}
	if actions != 1 {
		fail(fmt.Errorf("specify exactly one action: install or uninstall (normally through Goravel package:install or package:uninstall)"))
	}
	host, err := installation.New(setup.Paths(), filepath.Join("stubs", metadata.Name))
	if err != nil {
		fail(err)
	}
	setup.Install(modify.Call(func(_ []contractsmodify.Option) error {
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
	})).Uninstall(modify.Call(func(_ []contractsmodify.Option) error {
		return host.Uninstall()
	})).Execute()
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "%s setup: %v\n", metadata.Name, err)
	os.Exit(1)
}
