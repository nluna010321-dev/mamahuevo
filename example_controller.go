package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Conectar(user, pass, connStr, schema string) *pgxpool.Pool {
	dsn := fmt.Sprintf("postgres://%s:%s@%s", user, pass, connStr)

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("Error parseando la configuración de conexión: %v", err)
	}

	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.MaxConns = 10
	cfg.MinConns = 5
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatalf("Error conectando a PostgreSQL: %v", err)
	}

	return pool
}
