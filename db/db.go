package db

import (
	"context"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

var DB sqlx.DB

type Database struct {
	db *sqlx.DB
}

func NewDatabase(dsn string) (*Database, error) {
	//postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	return &Database{db: db}, nil
}
func (d *Database) Ping() error {
	return d.db.Ping()
}
func (d *Database) Close() error {
	return d.db.Close()
}
func (d *Database) GetDB() *sqlx.DB {
	return d.db
}
func ExecTx(ctx context.Context, fn func(*sqlx.Tx) error) error {

	tx, err := DB.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	if err := fn(tx); err != nil {
		if err := tx.Rollback(); err != nil {
			return fmt.Errorf("could not rollback transaction: %w", err)
		}
		return fmt.Errorf("could not execute transaction: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("could not commit transaction: %w", err)
	}
	return nil
}
