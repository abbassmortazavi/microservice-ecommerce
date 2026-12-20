package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type Database struct {
	db *sqlx.DB
}

func NewDatabase(dsn string) (*Database, error) {
	//postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable
	db, err := sqlx.Open("postgres", "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable")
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
