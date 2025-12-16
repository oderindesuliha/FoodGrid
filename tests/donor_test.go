package tests

import (
	"context"
	"testing"
	"time"

	"FoodGrid/internal/service"
	"FoodGrid/internal/store"

	"github.com/stretchr/testify/require"
)

func TestDonorRegistration_Successful(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()
	defer CleanupTestDB(t, db)

	ctx := context.Background()
	donorRepo := store.NewPostgresDonorStore(db)
	donorService := service.NewDonorService(donorRepo)

	donor, err := donorService.RegisterDonor(ctx, "donor-test-1", "Test Restaurant", "123 Test St")
	require.NoError(t, err)
	require.NotNil(t, donor)
	require.Equal(t, "donor-test-1", donor.ID)
	require.Equal(t, "Test Restaurant", donor.Name)
}

func TestFoodItem_AddAndRetrieve(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()
	defer CleanupTestDB(t, db)

	ctx := context.Background()
	donorRepo := store.NewPostgresDonorStore(db)
	foodRepo := store.NewPostgresFoodItemStore(db)
	donorService := service.NewDonorService(donorRepo)
	foodService := service.NewFoodItemService(foodRepo)

	// Create donor first
	donor, err := donorService.RegisterDonor(ctx, "donor-test-2", "Food Place", "456 Food St")
	require.NoError(t, err)

	// Add food item
	expiresAt := time.Now().Add(24 * time.Hour)
	foodItem, err := foodService.AddFoodItem(ctx, "food-test-1", donor.ID, "Pasta", 10, expiresAt)
	require.NoError(t, err)
	require.NotNil(t, foodItem)
	require.Equal(t, "food-test-1", foodItem.ID)
	require.Equal(t, donor.ID, foodItem.DonorID)
	require.Equal(t, "Pasta", foodItem.Name)
	require.Equal(t, 10, foodItem.Quantity)
}
