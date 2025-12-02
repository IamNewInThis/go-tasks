package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_DSN string
}

func Load() *Config {
	// Cargar variables de entorno desde el archivo .env
	_ = godotenv.Load()

	cfg := &Config{
		DB_DSN: os.Getenv("DB_DSN"),
	}

	if cfg.DB_DSN == "" {
		log.Fatal("Falta la variable DB_DSN")
	}

	return cfg
}
