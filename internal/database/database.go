package database

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func NewDB(context context.Context) (*DB, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	pool, err := pgxpool.New(context, databaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context); err != nil {
		return nil, err
	}

	log.Println("Successfully connected to the database")
	return &DB{Pool: pool}, nil
}
