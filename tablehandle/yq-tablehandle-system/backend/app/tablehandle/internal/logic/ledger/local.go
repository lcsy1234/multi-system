package ledger

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/manifest/migration"
)

func OpenLocal(path string) (*sql.DB, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, ".local/share/tablehandle/report-ledger.sqlite")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	tx, err := db.Begin()
	if err != nil {
		db.Close()
		return nil, err
	}
	defer tx.Rollback()
	for _, file := range []string{
		"20261202180000_report_template.sql", "20261202180100_report_run.sql",
		"20261202193500_auto_release.sql", "20261202193501_auto_schedule.sql", "20261202193502_auto_job.sql",
		"20261202193503_auto_input.sql",
		"20261202193504_auto_item.sql",
		"20261202193505_auto_review.sql",
		"20261202193506_auto_recalc.sql",
		"20261202193507_auto_item_tag.sql",
	} {
		var raw []byte
		raw, err = migration.FS.ReadFile(file)
		if err != nil {
			break
		}
		ddl := strings.Split(string(raw), "COMMENT ON COLUMN")[0]
		ddl = strings.NewReplacer("CREATE TABLE ", "CREATE TABLE IF NOT EXISTS ", "CREATE INDEX ", "CREATE INDEX IF NOT EXISTS ", "BIGSERIAL PRIMARY KEY", "INTEGER PRIMARY KEY", "JSONB", "TEXT").Replace(ddl)
		if strings.Contains(file, "_auto_") {
			ddl = strings.ReplaceAll(ddl, "TIMESTAMPTZ", "TIMESTAMP")
		}
		if _, err = tx.Exec(ddl); err != nil {
			break
		}
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
