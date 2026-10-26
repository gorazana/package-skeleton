package actions_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/contracts/foundation"

	"github.com/gorazana/package-skeleton/core/actions"
	"github.com/gorazana/package-skeleton/core/models"
	"github.com/gorazana/package-skeleton/core/queries"
	"github.com/gorazana/package-skeleton/internal/testapp"
)

// Run starts a separate copy of this test binary for each application boot.
// Queries come from the real framework; the package never chooses a driver.
func TestStoreSQLiteTransactions(t *testing.T) {
	testapp.Run(t, func(t *testing.T, app foundation.Application) {
		createStoreTable(t, app)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		store := app.MakeOrm().WithContext(ctx)
		rollback := errors.New("caller rejected the workflow")
		var rolledBack uint
		err := store.Transaction(func(tx orm.Query) error {
			record, err := actions.NewCreateRecord(tx).Execute("  Rollback  ")
			if err != nil {
				return err
			}
			rolledBack = record.ID
			got, err := queries.NewFindRecord(tx).Execute(record.ID)
			if err != nil {
				return err
			}
			if got.Name != "Rollback" {
				return fmt.Errorf("transaction read %q", got.Name)
			}
			return rollback
		})
		if !errors.Is(err, rollback) {
			t.Fatalf("rollback error = %v", err)
		}
		if record, err := queries.NewFindRecord(store.Query()).Execute(rolledBack); err == nil || record != nil {
			t.Fatalf("rolled back row persisted: %#v, %v", record, err)
		}
		var committed uint
		if err := store.Transaction(func(tx orm.Query) error {
			record, err := actions.NewCreateRecord(tx).Execute("  Commit  ")
			if record != nil {
				committed = record.ID
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		got, err := queries.NewFindRecord(store.Query()).Execute(committed)
		if err != nil || got == nil || got.Name != "Commit" {
			t.Fatalf("committed row = %#v, %v", got, err)
		}
	})
}

func TestStoreSQLiteFailureRollsBackEarlierWrites(t *testing.T) {
	testapp.Run(t, func(t *testing.T, app foundation.Application) {
		createStoreTable(t, app)
		store := app.MakeOrm().WithContext(t.Context())
		_, err := store.Query().Exec(`CREATE TRIGGER reject_record BEFORE INSERT ON skeleton_records WHEN NEW.name = 'reject' BEGIN SELECT RAISE(ABORT, 'injected write failure'); END`)
		if err != nil {
			t.Fatal(err)
		}
		err = store.Transaction(func(tx orm.Query) error {
			if _, err := actions.NewCreateRecord(tx).Execute("before failure"); err != nil {
				return err
			}
			_, err := actions.NewCreateRecord(tx).Execute("reject")
			return err
		})
		if err == nil || !strings.Contains(err.Error(), "injected write failure") || !strings.HasPrefix(err.Error(), "create ") {
			t.Fatalf("insert error was not preserved: %v", err)
		}
		count, err := store.Query().Model(&models.SkeletonRecord{}).Count()
		if err != nil || count != 0 {
			t.Fatalf("failed workflow left %d rows: %v", count, err)
		}
	})
}

func TestStoreSQLiteConcurrentWriters(t *testing.T) {
	testapp.Run(t, func(t *testing.T, app foundation.Application) {
		createStoreTable(t, app)
		const writers = 8
		ready := make(chan struct{})
		results := make(chan error, writers)
		var done sync.WaitGroup
		for i := range writers {
			done.Add(1)
			go func() {
				defer done.Done()
				<-ready
				// Each workflow owns its own context/query; no query builder is shared.
				query := app.MakeOrm().WithContext(t.Context()).Query()
				record, err := actions.NewCreateRecord(query).Execute(fmt.Sprintf("writer %d", i))
				if err == nil {
					got, findErr := queries.NewFindRecord(app.MakeOrm().WithContext(t.Context()).Query()).Execute(record.ID)
					err = findErr
					if err == nil && got.Name != record.Name {
						err = fmt.Errorf("read %q, want %q", got.Name, record.Name)
					}
				}
				results <- err
			}()
		}
		close(ready)
		done.Wait()
		close(results)
		for err := range results {
			if err != nil {
				t.Error(err)
			}
		}
		count, err := app.MakeOrm().Query().Model(&models.SkeletonRecord{}).Count()
		if err != nil || count != writers {
			t.Fatalf("persisted %d writers, want %d: %v", count, writers, err)
		}
	})
}

func createStoreTable(t *testing.T, app foundation.Application) {
	t.Helper()
	// A test-owned schema keeps this example independent of migration publication.
	if err := app.MakeSchema().Create("skeleton_records", func(table schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	}); err != nil {
		t.Fatal(err)
	}
}
