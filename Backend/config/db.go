package config

import (
	"context"
	"net"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDB() *pgxpool.Pool {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = (&url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
			Host:   net.JoinHostPort(os.Getenv("DB_HOST"), os.Getenv("DB_PORT")),
			Path:   os.Getenv("DB_NAME"),
		}).String()
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic("Failed to parse DB config: " + err.Error())
	}
	config.MaxConns = 10
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic("Failed to connect to DB: " + err.Error())
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		panic("Failed to connect to DB: " + err.Error())
	}
	return pool
}
