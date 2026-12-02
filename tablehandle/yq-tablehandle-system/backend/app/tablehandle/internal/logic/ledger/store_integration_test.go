//go:build integration

package ledger

import (
	"database/sql"
	_ "github.com/lib/pq"
	"os"
	"testing"
)

func TestPostgresArchive(t *testing.T) {
	dsn := os.Getenv("TABLEHANDLE_TEST_LEDGER_DSN")
	if dsn == "" {
		t.Skip("requires a fresh dedicated migrated test database")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	checkArchive(t, Store{db})
}

func TestPostgresAutomationSchedule(t *testing.T) {
	dsn := os.Getenv("TABLEHANDLE_TEST_LEDGER_DSN")
	if dsn == "" {
		t.Skip("requires a fresh dedicated migrated test database")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := Store{db}
	checkScheduleLifecycle(t, store, func() Store { return store })
}
