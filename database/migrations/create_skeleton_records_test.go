package migrations

import (
	"errors"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/foundation"
)

// Real SQLite up/down/rollback runs in the workbench consumer. This fake checks
// the declared schema and that errors from the host schema are returned.
type fakeSchema struct {
	schema.Schema
	table    string
	columns  []string
	dropped  string
	err      error
	callback bool
}

func (s *fakeSchema) Create(table string, callback func(schema.Blueprint)) error {
	s.table = table
	callback(&blueprint{schema: s})
	s.callback = true
	return s.err
}

func (s *fakeSchema) DropIfExists(table string) error {
	s.dropped = table
	return s.err
}

type blueprint struct {
	schema.Blueprint
	schema *fakeSchema
}

func (b *blueprint) ID(column ...string) driver.ColumnDefinition {
	b.schema.columns = append(b.schema.columns, "id")
	return nil
}
func (b *blueprint) String(column string, length ...int) driver.ColumnDefinition {
	b.schema.columns = append(b.schema.columns, column)
	return nil
}
func (b *blueprint) Timestamps(...int) { b.schema.columns = append(b.schema.columns, "timestamps") }

func withSchema(t *testing.T, s *fakeSchema) {
	t.Helper()
	previous := foundation.App
	app := &foundation.Application{Container: foundation.NewContainer()}
	app.Instance("goravel.schema", s)
	foundation.App = app
	t.Cleanup(func() { foundation.App = previous })
}

func TestMigrationCreatesAndDropsItsOwnTable(t *testing.T) {
	s := &fakeSchema{}
	withSchema(t, s)
	migration := &CreateSkeletonRecords{}
	if err := migration.Up(); err != nil {
		t.Fatal(err)
	}
	if s.table != "skeleton_records" || strings.Join(s.columns, ",") != "id,name,timestamps" {
		t.Fatalf("schema %q %v", s.table, s.columns)
	}
	if err := migration.Down(); err != nil || s.dropped != "skeleton_records" {
		t.Fatalf("down %q %v", s.dropped, err)
	}
	if !strings.HasSuffix(migration.Signature(), "_create_skeleton_records_table") {
		t.Fatalf("signature %q", migration.Signature())
	}
}

func TestMigrationReturnsSchemaErrors(t *testing.T) {
	cause := errors.New("database locked")
	withSchema(t, &fakeSchema{err: cause})
	if err := (&CreateSkeletonRecords{}).Up(); !errors.Is(err, cause) {
		t.Fatalf("up %v", err)
	}
	if err := (&CreateSkeletonRecords{}).Down(); !errors.Is(err, cause) {
		t.Fatalf("down %v", err)
	}
}
