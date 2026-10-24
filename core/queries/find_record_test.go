package queries

import (
	"errors"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/database/orm"

	packagemodels "github.com/gorazana/package-skeleton/core/models"
)

type query struct {
	orm.Query
	conditions []any
	err        error
}

func (q *query) Where(column any, args ...any) orm.Query {
	q.conditions = append(q.conditions, column)
	q.conditions = append(q.conditions, args...)
	return q
}

func (q *query) FirstOrFail(dest any) error {
	if q.err != nil {
		return q.err
	}
	dest.(*packagemodels.SkeletonRecord).Name = "Ada"
	return nil
}

func TestFindRecordReadsByIdWithinTheCallerQuery(t *testing.T) {
	q := &query{}
	record, err := NewFindRecord(q).Execute(0)
	if err != nil || record == nil || record.Name != "Ada" {
		t.Fatalf("%#v %v", record, err)
	}
	if len(q.conditions) != 2 || q.conditions[0] != "id" || q.conditions[1] != uint(0) {
		t.Fatalf("id was not passed unchanged: %#v", q.conditions)
	}
}

func TestFindRecordReportsMissingQueryAndORMErrors(t *testing.T) {
	if record, err := NewFindRecord(nil).Execute(1); record != nil || err == nil || !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("nil query: %#v %v", record, err)
	}
	cause := errors.New("record not found")
	if record, err := NewFindRecord(&query{err: cause}).Execute(1); record != nil || !errors.Is(err, cause) {
		t.Fatalf("missing record: %#v %v", record, err)
	}
}
