package config

import (
	"os"
)

type Config struct {
	Port  string
	DBDSN string
}

func env(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func Load() Config {
	return Config{
		Port:  env("PORT", "8080"),
		DBDSN: env("DB_DSN", "postgres://appuser:secret@localhost:5432/appdb?sslmode=disable"),
	}
}
