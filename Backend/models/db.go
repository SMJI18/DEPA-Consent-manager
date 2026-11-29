package models

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var dbPool *pgxpool.Pool

// InitDB stores the shared pgx pool so model helpers can talk to Postgres.
func InitDB(pool *pgxpool.Pool) {
	dbPool = pool
}

func getDB() (*pgxpool.Pool, error) {
	if dbPool == nil {
		return nil, errors.New("database not initialized")
	}
	return dbPool, nil
}

func CheckDatabase(ctx context.Context) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	return db.Ping(ctx)
}
