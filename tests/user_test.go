package tests

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"FoodGrid/internal/service"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserRegistration_Successful(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	ctx := context.Background()

	newUser := &domain.User{
		Name:  "Adeboye Ojo",
		Email: "ojo_test@gmail.com",
		Phone: "08123456789",
		Location: domain.Location{
			Address: "No 1, Adeola Street, Yaba, Lagos",
		},
		Password: "Adeojo@123",
		UserType: domain.UserTypeDonor,
	}

	err := userService.Register(ctx, newUser)
	require.NoError(t, err)
	require.NotEqual(t, "", newUser.ID)

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", newUser.Email)
}

func TestUserLogin_Successful(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	ctx := context.Background()

	// Register user first
	newUser := &domain.User{
		Name:     "Test User",
		Email:    "login_test@gmail.com",
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "Test@123",
		UserType: domain.UserTypeDonor,
	}

	err := userService.Register(ctx, newUser)
	require.NoError(t, err)

	// Test login
	user, err := userService.Login(ctx, "login_test@gmail.com", "Test@123")
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Equal(t, "login_test@gmail.com", user.Email)

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", newUser.Email)
}

func TestUserLogin_InvalidCredentials(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	ctx := context.Background()

	// Test login with non-existent user
	user, err := userService.Login(ctx, "nonexistent@gmail.com", "WrongPass@123")
	require.Error(t, err)
	require.Nil(t, user)
	require.Equal(t, service.ErrInvalidCredentials, err)
}
