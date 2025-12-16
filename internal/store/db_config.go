package store

import (
	"errors"
	"fmt"
	"os"
)

type DatabaseConfig struct {
	DSN string
}

func LoadDatabaseConfig() (*DatabaseConfig, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	if host == "" {
		return nil, errors.New("DB_HOST is required")
	}
	if port == "" {
		return nil, errors.New("DB_PORT is required")
	}
	if user == "" {
		return nil, errors.New("DB_USER is required")
	}
	if password == "" {
		return nil, errors.New("DB_PASSWORD is required")
	}
	if name == "" {
		return nil, errors.New("DB_NAME is required")
	}
	if sslmode == "" {
		return nil, errors.New("DB_SSLMODE is required")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		user, password, host, port, name, sslmode)

	return &DatabaseConfig{
		DSN: dsn,
	}, nil
}
