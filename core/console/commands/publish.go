package commands

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
	"github.com/goravel/framework/support/file"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// Publish uses Goravel's vendor:publish command, then synchronizes Go source
// registrations. It verifies output because native publishing may print an error
// and return nil. It never runs migrations or removes application resources.
// Publication changes application files and is not atomic across all resources;
// run it as an exclusive setup operation and review the resulting source changes.
type Publish struct {
	signature      string
	host           installation.Host
	artisan        console.Artisan
	withMigrations bool
}

// NewPublish constructs the provider's publication command without validating
// the host or publishing files. The host describes the target application's
// paths, and artisan must support the native vendor:publish command.
//
// withMigrations includes migrations in the "all" tag and in registration
// synchronization. The explicit "migrations" tag remains available when false.
// The host type is internal to the package; applications normally obtain this
// command through the service provider instead of constructing it directly.
func NewPublish(signature string, host installation.Host, artisan console.Artisan, withMigrations bool) *Publish {
	return &Publish{signature: signature, host: host, artisan: artisan, withMigrations: withMigrations}
}

// Signature returns the command name supplied to NewPublish.
func (c *Publish) Signature() string { return c.signature }

// Description supplies the publication command's Artisan help text.
func (*Publish) Description() string {
	return "Publish package resources and wire application overrides using Goravel"
}

// Extend declares --tag, which defaults to "config", and --force, which defaults
// to false. Supported tags are config, provider, stubs, migrations, and all;
// Handle also accepts a package-prefixed tag such as "skeleton-config".
func (*Publish) Extend() command.Extend {
	return command.Extend{Flags: []command.Flag{
		&command.StringFlag{Name: "tag", Value: "config", Usage: "config, provider, stubs, migrations, or all"},
		&command.BoolFlag{Name: "force", Usage: "Explicitly overwrite existing published files"},
		&command.BoolFlag{Name: "dry-run", Usage: "Inspect native publish targets without writing anything"},
	}}
}

// Handle validates publication paths, publishes the selected resources, verifies
// their contents, and synchronizes the application's Go registrations. Existing
// published files are preserved unless --force is supplied. Symlinks in target
// paths and non-regular target files are rejected before native publication.
//
// Invalid tags, unavailable Artisan, unsafe paths, publication failures, content
// mismatches, and registration failures return errors. An error may follow
// successful writes, so callers should inspect the application before retrying.
// Published Go configuration, providers, and migrations require an application
// rebuild; Handle does not execute migrations.
func (c *Publish) Handle(ctx console.Context) error {
	tags, err := publicationTags(ctx.Option("tag"), c.withMigrations)
	if err != nil { return err }
	for _, tag := range tags {
		if !metadata.CanPublish(tag) { return fmt.Errorf("publication group %s was not enabled by the package author",tag) }
	}
	if c.artisan == nil {
		return fmt.Errorf("Goravel Artisan is unavailable")
	}
	if err := c.host.Validate(); err != nil {
		return err
	}
	for _, tag := range tags {
		if tag == "migrations" {
			if err := c.host.ValidateMigrations(); err != nil {
				return err
			}
		}
	}
	groups := c.host.Groups()
	expected := map[string][]byte{}
	preserved := map[string][]byte{}
	for _, tag := range tags {
		for source, target := range groups[tag] {
			if err := checkPublishTarget(target); err != nil {
				return err
			}
			content, err := file.GetPackageContent(metadata.Module, source)
			if err != nil {
				return fmt.Errorf("read publishable resource %s: %w", source, err)
			}
			expected[target] = []byte(content)
			if !ctx.OptionBool("force") {
				current, err := os.ReadFile(target)
				if err == nil {
					preserved[target] = current
				} else if !os.IsNotExist(err) {
					return err
				}
			}
		}
	}
	if ctx.OptionBool("dry-run") {
		var targets []string
		for target := range expected {
			status := "create"
			if _, err := os.Stat(target); err == nil {
				status = "preserve"
				if ctx.OptionBool("force") { status = "overwrite (explicit --force)" }
			}
			targets = append(targets, status+": "+target)
		}
		sort.Strings(targets)
		ctx.Success("Publication preview; no resources or registrations changed:\n" + strings.Join(targets, "\n"))
		return nil
	}
	for _, tag := range tags {
		args := []string{"goravel", "artisan", "vendor:publish", "--package", metadata.Module, "--tag", metadata.Name + "-" + tag}
		if ctx.OptionBool("force") {
			args = append(args, "--force")
		}
		if err := c.artisan.Run(args, false); err != nil {
			return fmt.Errorf("publish %s: %w", tag, err)
		}
	}
	for target, want := range expected {
		if before, ok := preserved[target]; ok {
			want = before
		}
		got, err := os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("publication did not produce %s: %w", target, err)
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("publication verification failed for %s", target)
		}
	}
	if err := c.host.Sync(c.withMigrations); err != nil {
		return fmt.Errorf("resources published; Go registration needs repair: %w", err)
	}
	ctx.Success("Resources published and registrations synchronized. Rebuild the application to load Go configuration, providers or migrations. No migrations were executed.")
	return nil
}

func publicationTags(tag string, withMigrations bool) ([]string, error) {
	tag = strings.TrimPrefix(tag, metadata.Name+"-")
	if tag == "" {
		tag = "config"
	}
	if tag == "all" {
		tags := []string{"config", "provider", "stubs"}
		if withMigrations { tags = append(tags, "migrations") }
		available := make([]string,0,len(tags))
		for _,tag := range tags { if metadata.CanPublish(tag) { available=append(available,tag) } }
		if len(available)==0 {return nil,fmt.Errorf("no publishable resource groups enabled for this package")}
		return available,nil
	}
	switch tag {
	case "config", "provider", "stubs", "migrations":
		return []string{tag}, nil
	default:
		return nil, fmt.Errorf("unknown resource tag %q; choose config, provider, stubs, migrations or all", tag)
	}
}

// Reject symlinks and non-files before passing paths to the native publisher,
// which follows filesystem links. Deliberately configured absolute paths work.
func checkPublishTarget(target string) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	var paths []string
	for p := abs; ; p = filepath.Dir(p) {
		paths = append(paths, p)
		if filepath.Dir(p) == p {
			break
		}
	}
	sort.Slice(paths, func(i, j int) bool { return len(paths[i]) < len(paths[j]) })
	for _, p := range paths {
		info, err := os.Lstat(p)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect publication path %s: %w", p, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink in publication path %s", p)
		}
		if p == abs && !info.Mode().IsRegular() {
			return fmt.Errorf("publication target %s must be a regular file", p)
		}
		if p != abs && !info.IsDir() {
			return fmt.Errorf("publication parent %s must be a directory", p)
		}
	}
	return nil
}
