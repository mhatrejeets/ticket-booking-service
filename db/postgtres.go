package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect() (*pgxpool.Pool, error) {
	connStr := "postgres://postgres:MITU22BTCS0357@localhost:5432/postgres"

	db, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(context.Background()); err != nil {
		return nil, err
	}

	return db, nil
}