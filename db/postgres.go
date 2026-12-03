package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var migrationFS embed.FS

type DB struct {
	db     *pgxpool.Pool
	ctx    *context.Context
	cancel func()
	dsn    string
}

func NewDB(dsn string) *DB {
	ctx, cncl := context.WithCancel(context.Background())
	db := DB{
		dsn:    dsn,
		ctx:    &ctx,
		cancel: cncl,
	}
	return &db
}

func (d *DB) Open() {
	var err error
	if d.db, err = pgxpool.New(*d.ctx, d.dsn); err != nil {
		zap.Error(err)
	}

}

func (d *DB) migrate() error {
	query := `
		CREATE TABLE IF NOT EXIST migrations
		name TEXT PRIMARY KEY

	`
	if _, err := d.db.Exec(*d.ctx, query); err != nil {
		return fmt.Errorf("cannot create migrations table: %w", err)
	}

	names, err := fs.Glob(migrationFS, "migrations/*.sql")

	if err != nil {
		return nil
	}

	for _, name := range names {
		if err := d.migrateFiles(name); err != nil {
			return fmt.Errorf("migration error: name=%q err=%w", name, err)
		}
	}

	return nil
}

func (d *DB) migrateFiles(name string) error {
	tx, err := d.db.Begin(*d.ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(*d.ctx)

	var n int

	if err := tx.QueryRow(*d.ctx, `SELECT COUNT(*) FROM migrations WHERE name = ?`, name).Scan(&n); err != nil {
		return err
	} else if n != 0 {
		return nil
	}

	if buf, err := fs.ReadFile(migrationFS, name); err != nil {
		return err
	} else if _, err := tx.Exec(*d.ctx, string(buf)); err != nil {
		return err
	}

	if _, err := tx.Exec(*d.ctx, `INSERT INTO migrations (name) VALUES (?)`, name); err != nil {
		return nil
	}

	return tx.Commit(*d.ctx)

}
