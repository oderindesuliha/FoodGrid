package util

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const (
	MinPasswordCost = bcrypt.MinCost
	DefaultCost     = bcrypt.DefaultCost
	MaxPasswordCost = bcrypt.MaxCost
)

var (
	ErrPasswordHashingFailed = errors.New("failed to hash password")
	ErrPasswordMismatch      = errors.New("password does not match")
)

// HashPassword generates a bcrypt hash from a plain text password
func HashPassword(plainPassword string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), DefaultCost)
	if err != nil {
		return "", ErrPasswordHashingFailed
	}
	return string(hashedBytes), nil
}

// CheckPassword compares a plain text password with a hashed password
func CheckPassword(hashedPassword, plainPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	if err != nil {
		return ErrPasswordMismatch
	}
	return nil
}

// IsPasswordValid checks if a password meets the minimum requirements
func IsPasswordValid(password string, minLength int) bool {
	return len(password) >= minLength
}
