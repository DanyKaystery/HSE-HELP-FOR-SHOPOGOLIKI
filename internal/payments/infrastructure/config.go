package infrastructure

import "os"

type Config struct {
	PostgresDSN string
}

func LoadConfig() Config {
	if dsn := os.Getenv("POSTGRES_DSN"); dsn != "" {
		return Config{PostgresDSN: dsn}
	}
	return Config{PostgresDSN: "postgres://user:pass@localhost:5434/payments?sslmode=disable"}
}
