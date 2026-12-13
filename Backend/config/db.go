package config

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CheckRuntimeRole(ctx context.Context, pool *pgxpool.Pool) error {
	var restricted bool
	err := pool.QueryRow(ctx, `SELECT NOT (rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls)
		AND NOT has_schema_privilege(current_user,'public','CREATE')
		AND NOT has_database_privilege(current_user,current_database(),'CREATE')
		AND NOT has_table_privilege(current_user,'public.audit_logs','UPDATE,DELETE,TRUNCATE')
		AND has_table_privilege(current_user,'public.audit_logs','INSERT')
		AND has_table_privilege(current_user,'public.audit_logs','SELECT')
		FROM pg_roles WHERE rolname=current_user`).Scan(&restricted)
	if err != nil || !restricted {
		return errors.New("production requires a restricted runtime database role and an initialized audit table")
	}
	return nil
}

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
		panic("Invalid database configuration")
	}
	config.MaxConns = 10
	config.ConnConfig.RuntimeParams["timezone"] = "UTC"
	config.ConnConfig.RuntimeParams["statement_timeout"] = "12000"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic("Could not connect to the configured database")
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		panic("Could not connect to the configured database")
	}
	return pool
}
