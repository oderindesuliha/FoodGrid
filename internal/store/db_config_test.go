package store

import (
	"os"
	"testing"
)

func TestLoadDatabaseConfig_Success(t *testing.T) {
	// Setup environment variables
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "Password")
	os.Setenv("DB_NAME", "food_grid")
	os.Setenv("DB_SSLMODE", "disable")
	defer cleanupEnv()

	config, err := LoadDatabaseConfig()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedDSN := "postgres://postgres:Password@localhost:5432/food_grid?sslmode=disable"
	if config.DSN != expectedDSN {
		t.Errorf("Expected DSN '%s', got '%s'", expectedDSN, config.DSN)
	}
}

func TestLoadDatabaseConfig_MissingHost(t *testing.T) {
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "Password")
	os.Setenv("DB_NAME", "food_grid")
	os.Setenv("DB_SSLMODE", "disable")
	defer cleanupEnv()

	_, err := LoadDatabaseConfig()
	if err == nil {
		t.Error("Expected error for missing DB_HOST, got nil")
	}
}

func TestLoadDatabaseConfig_MissingPort(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "Password")
	os.Setenv("DB_NAME", "food_grid")
	os.Setenv("DB_SSLMODE", "disable")
	defer cleanupEnv()

	_, err := LoadDatabaseConfig()
	if err == nil {
		t.Error("Expected error for missing DB_PORT, got nil")
	}
}

func TestLoadDatabaseConfig_MissingUser(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_PASSWORD", "Password")
	os.Setenv("DB_NAME", "food_grid")
	os.Setenv("DB_SSLMODE", "disable")
	defer cleanupEnv()

	_, err := LoadDatabaseConfig()
	if err == nil {
		t.Error("Expected error for missing DB_USER, got nil")
	}
}

func TestLoadDatabaseConfig_MissingPassword(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_NAME", "food_grid")
	os.Setenv("DB_SSLMODE", "disable")
	defer cleanupEnv()

	_, err := LoadDatabaseConfig()
	if err == nil {
		t.Error("Expected error for missing DB_PASSWORD, got nil")
	}
}

func TestLoadDatabaseConfig_MissingName(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "Password")
	os.Setenv("DB_SSLMODE", "disable")
	defer cleanupEnv()

	_, err := LoadDatabaseConfig()
	if err == nil {
		t.Error("Expected error for missing DB_NAME, got nil")
	}
}

func TestLoadDatabaseConfig_MissingSSLMode(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "Password")
	os.Setenv("DB_NAME", "food_grid")
	defer cleanupEnv()

	_, err := LoadDatabaseConfig()
	if err == nil {
		t.Error("Expected error for missing DB_SSLMODE, got nil")
	}
}

func cleanupEnv() {
	os.Unsetenv("DB_HOST")
	os.Unsetenv("DB_PORT")
	os.Unsetenv("DB_USER")
	os.Unsetenv("DB_PASSWORD")
	os.Unsetenv("DB_NAME")
	os.Unsetenv("DB_SSLMODE")
}
