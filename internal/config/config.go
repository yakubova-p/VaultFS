package config

import "os"

type Config struct {
	Addr      string
	Database  string
	UploadDir string
}

func Load() Config {
	return Config{
		Addr:      env("ADDR", ":8080"),
		Database:  env("DATABASE_URL", "postgres://vaultfs:vaultfs@localhost:5432/vaultfs?sslmode=disable"),
		UploadDir: env("UPLOAD_DIR", "uploads"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
