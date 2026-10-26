package actions

import (
	"errors"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/database/orm"

	packagemodels "github.com/gorazana/package-skeleton/core/models"
)

// Real SQLite persistence runs in store_sqlite_test.go and the workbench;
// this fake pins the action's normalization and error contract.
type query struct {
	orm.Query
	created []any
	err     error
}

func (q *query) Create(value any) error {
	q.created = append(q.created, value)
	return q.err
}

func TestCreateRecordTrimsAndInserts(t *testing.T) {
	q := &query{}
	record, err := NewCreateRecord(q).Execute("  Ada  ")
	if err != nil || record == nil || record.Name != "Ada" {
		t.Fatalf("record %#v %v", record, err)
	}
	if len(q.created) != 1 || q.created[0].(*packagemodels.SkeletonRecord) != record {
		t.Fatalf("insert received %#v", q.created)
	}
}

func TestCreateRecordRejectsInvalidInputBeforeWriting(t *testing.T) {
	q := &query{}
	for _, name := range []string{"", "   \t"} {
		if record, err := NewCreateRecord(q).Execute(name); err == nil || record != nil || !strings.Contains(err.Error(), "must not be empty") {
			t.Fatalf("%q: %#v %v", name, record, err)
		}
	}
	if len(q.created) != 0 {
		t.Fatal("blank name reached the database")
	}
	if record, err := NewCreateRecord(nil).Execute("Ada"); err == nil || record != nil || !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("nil query: %#v %v", record, err)
	}
}

func TestCreateRecordWrapsORMErrors(t *testing.T) {
	cause := errors.New("unique constraint")
	record, err := NewCreateRecord(&query{err: cause}).Execute("Ada")
	if record != nil || !errors.Is(err, cause) || !strings.HasPrefix(err.Error(), "create ") {
		t.Fatalf("%#v %v", record, err)
	}
}
