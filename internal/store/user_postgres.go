package store

import (
	"FoodGrid/internal/repository"
	"database/sql"
)

func NewUserRepository(db *sql.DB) repository.UserRepository {
	return repository.NewUserRepository(db)
}
