package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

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
	ct, err := d.db.Exec(*d.ctx, "")
}
