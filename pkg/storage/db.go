package storage

import (
	"context"
	"log"

	"github.com/ReniPY/wether-service/config"

	"github.com/jackc/pgx/v5"
)

func NewDB(cfg config.DatabaseConfig) *pgx.Conn {
	conn, err := pgx.Connect(context.Background(), cfg.DSN)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	log.Println("📦 Connected to Postgres")
	return conn
}
