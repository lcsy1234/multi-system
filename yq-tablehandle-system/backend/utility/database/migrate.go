package database

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"io/fs"
	"path/filepath"

	// goose's "postgres" driver is database/sql + lib/pq.
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

// Migration actions understood by Migrate.
const (
	MigrationUp      = "up"
	MigrationUpOne   = "up-one"
	MigrationDown    = "down"
	MigrationDownTo  = "down-to"
	MigrationStatus  = "status"
	MigrationCreate  = "create"
	MigrationVersion = "version"
)

// Migrate runs a goose action against PostgreSQL. Migration SQL files come
// from source, which each application embeds itself, except for "create",
// which writes a new template file to diskDir (embed.FS is read-only).
//
// version is required for "down-to" and createName for "create".
func Migrate(
	ctx context.Context,
	node config.DBNode,
	source fs.FS,
	action string,
	version int64,
	createName string,
	diskDir string,
) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	goose.SetLogger(goose.NopLogger())

	db, err := sql.Open("postgres", node.DSN())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	// Create only touches the filesystem; the embedded FS is irrelevant there.
	if action == MigrationCreate {
		if createName == "" {
			return fmt.Errorf("create requires -name")
		}
		if diskDir == "" {
			diskDir = "./manifest/migration"
		}
		absDir, err := filepath.Abs(diskDir)
		if err != nil {
			return fmt.Errorf("resolve migration directory: %w", err)
		}
		if err := goose.Create(db, absDir, createName, "sql"); err != nil {
			return fmt.Errorf("create migration: %w", err)
		}
		glog.Errorf(ctx, "created migration %q in %s\n", createName, absDir)
		return nil
	}

	if source == nil {
		return fmt.Errorf("migration source is required")
	}
	goose.SetBaseFS(source)
	defer goose.SetBaseFS(nil)

	switch action {
	case MigrationUp:
		return goose.UpContext(ctx, db, ".")
	case MigrationUpOne:
		return goose.UpByOneContext(ctx, db, ".")
	case MigrationDown:
		return goose.DownContext(ctx, db, ".")
	case MigrationDownTo:
		if version <= 0 {
			return fmt.Errorf("down-to requires -version")
		}
		return goose.DownToContext(ctx, db, ".", version)
	case MigrationStatus:
		return goose.StatusContext(ctx, db, ".")
	case MigrationVersion:
		current, err := goose.GetDBVersionContext(ctx, db)
		if err != nil {
			return fmt.Errorf("read migration version: %w", err)
		}
		glog.Errorf(ctx, "current migration version: %d\n", current)
		return nil
	default:
		return fmt.Errorf("unknown migration action %q (want up, up-one, down, down-to, status, version or create)", action)
	}
}

// Up applies every pending migration from source. The caller owns the embedded
// FS, so utility/database never imports the application.
func Up(ctx context.Context, manager *config.Manager, source fs.FS) error {
	return Migrate(
		ctx,
		manager.Current().Database.Default,
		source,
		MigrationUp,
		0,
		"",
		"",
	)
}
