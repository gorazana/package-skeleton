package commands

import (
	"context"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/console"
	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/urfave/cli/v3"
)

type publishContext struct {
	console.Context
	base   context.Context
	flags  map[string]bool
	values map[string]string
	output strings.Builder
}

// Explicit forwarding resolves the embedded context-interface ambiguity.
func (c *publishContext) Err() error                  { return c.base.Err() }
func (c *publishContext) Option(name string) string   { return c.values[name] }
func (c *publishContext) OptionBool(name string) bool { return c.flags[name] }
func (c *publishContext) Instance() *cli.Command {
	return &cli.Command{Reader: strings.NewReader(""), Writer: &c.output}
}
func TestPublishRejectsConflictingModesBeforeHostAccess(t *testing.T) {
	for _, flags := range []map[string]bool{
		{"interactive": true, "json": true},
		{"interactive": true, "yes": true},
		{"force": true, "update": true},
		{"recover": true, "dry-run": true}} {
		c := &publishContext{base: context.Background(), flags: flags}
		if err := NewPublish("demo:publish", installation.Host{}, nil, false).Handle(c); err == nil {
			t.Fatalf("accepted invalid flags %v", flags)
		}
	}
}
func TestPublicationTagsAreExplicitAndMigrationIsOptIn(t *testing.T) {
	tags, err := publicationTags("all", false)
	hasAny := metadata.PublishConfig || metadata.PublishProvider || metadata.PublishStubs
	if hasAny && err != nil {
		t.Fatal(err)
	}
	if !hasAny && err == nil {
		t.Fatal("all accepted when the author disabled every applicable publication group")
	}
	for _, tag := range tags {
		if tag == "migrations" {
			t.Fatal("all enabled migrations implicitly")
		}
	}
	if _, err := publicationTags("../unknown", false); err == nil {
		t.Fatal("unknown tag accepted")
	}
	tags, err = publicationTags("migrations", false)
	if err != nil || len(tags) != 1 || tags[0] != "migrations" {
		t.Fatalf("explicit migrations: %v %v", tags, err)
	}
}
