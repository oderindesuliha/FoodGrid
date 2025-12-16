package tests

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func LoadTestConfig() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("Warning: Could not load .env file for tests")
	}
}

func ConnectTestDB(t *testing.T) *sql.DB {
	LoadTestConfig()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping test database: %v", err)
	}

	return db
}

func CleanupTestDB(t *testing.T, db *sql.DB) {
	// Clean up test data in reverse order of dependencies
	tables := []string{"ratings", "pickups", "food_items", "donors", "users"}
	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s", table))
		if err != nil {
			t.Logf("Warning: Failed to clean up %s: %v", table, err)
		}
	}
}
