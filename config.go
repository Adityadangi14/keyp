package keyp

import "os"

type Config struct {
	DB DB
}

type DB struct {
	DSN string
}

func LoadConfig() (*Config, error) {

	config := Config{
		DB: DB{
			DSN: os.Getenv("POSTGRES_URL"),
		},
	}

	return &config, nil
}
