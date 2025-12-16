package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: No .env file found")
	}

	db, err := connectDatabase()
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	log.Println("✅ Connected to database")

	// Run all migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("✅ All migrations completed successfully!")
}

func connectDatabase() (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "food_grid"),
		getEnv("DB_SSLMODE", "disable"),
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func runMigrations(db *sql.DB) error {
	log.Println("Running migration 001: Create users table...")
	if err := createUsersTable(db); err != nil {
		return fmt.Errorf("migration 001 failed: %w", err)
	}

	log.Println("Running migration 002: Create donors, food_items, pickups, ratings tables...")
	if err := createFoodGridTables(db); err != nil {
		return fmt.Errorf("migration 002 failed: %w", err)
	}

	return nil
}

func createUsersTable(db *sql.DB) error {
	migration := `
	DO $$ BEGIN
		CREATE TYPE user_type AS ENUM ('donor', 'receiver', 'admin');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		name VARCHAR(255) NOT NULL,
		phone VARCHAR(20) NOT NULL,
		location_latitude DECIMAL(10, 8) DEFAULT 0,
		location_longitude DECIMAL(11, 8) DEFAULT 0,
		location_address TEXT NOT NULL,
		verified BOOLEAN DEFAULT FALSE,
		rating DECIMAL(3, 2) DEFAULT 0.0,
		type user_type NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_type ON users(type);
	`

	_, err := db.Exec(migration)
	return err
}

func createFoodGridTables(db *sql.DB) error {
	migration := `
	CREATE TABLE IF NOT EXISTS donors (
		id VARCHAR(255) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		location VARCHAR(500) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS food_items (
		id VARCHAR(255) PRIMARY KEY,
		donor_id VARCHAR(255) NOT NULL REFERENCES donors(id) ON DELETE CASCADE,
		name VARCHAR(255) NOT NULL,
		quantity INT NOT NULL CHECK (quantity > 0),
		expires_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS pickups (
		id VARCHAR(255) PRIMARY KEY,
		food_item_id VARCHAR(255) NOT NULL REFERENCES food_items(id) ON DELETE CASCADE,
		scheduled_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ratings (
		id SERIAL PRIMARY KEY,
		donor_id VARCHAR(255) NOT NULL REFERENCES donors(id) ON DELETE CASCADE,
		rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_food_items_donor_id ON food_items(donor_id);
	CREATE INDEX IF NOT EXISTS idx_pickups_food_item_id ON pickups(food_item_id);
	CREATE INDEX IF NOT EXISTS idx_ratings_donor_id ON ratings(donor_id);
	`

	_, err := db.Exec(migration)
	return err
}
