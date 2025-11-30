package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB DatabaseConfig
}

type DatabaseConfig struct {
	DSN string
}

func New() *Config {
	// Локально читаем .env
	_ = godotenv.Load()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("❗ DB_DSN not set in environment")
	}

	return &Config{
		DB: DatabaseConfig{
			DSN: dsn,
		},
	}
}
