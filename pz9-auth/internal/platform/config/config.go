package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBDSN      string
	BcryptCost int
	Addr       string
}

func Load() Config {
	cost := 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 4 && n <= 31 {
			cost = n
		}
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return Config{
		DBDSN:      os.Getenv("DB_DSN"),
		BcryptCost: cost,
		Addr:       addr,
	}
}
