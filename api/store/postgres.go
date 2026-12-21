package store

import "github.com/jmoiron/sqlx"

type PostgresSQL struct {
	db *sqlx.DB
}

func NewPostgresSQL(db *sqlx.DB) *PostgresSQL {
	return &PostgresSQL{
		db: db,
	}
}
