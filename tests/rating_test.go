package tests

import (
	"context"
	"testing"

	"FoodGrid/internal/service"
	"FoodGrid/internal/store"

	"github.com/stretchr/testify/require"
)

func TestRating_AddAndCalculateAverage(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()
	defer CleanupTestDB(t, db)

	ctx := context.Background()
	donorRepo := store.NewPostgresDonorStore(db)
	ratingRepo := store.NewPostgresRatingStore(db)
	donorService := service.NewDonorService(donorRepo)
	ratingService := service.NewRatingService(ratingRepo)

	// Create donor
	donor, err := donorService.RegisterDonor(ctx, "donor-rating-1", "Rated Restaurant", "789 Rating St")
	require.NoError(t, err)

	// Add ratings
	err = ratingService.AddRating(ctx, donor.ID, 5)
	require.NoError(t, err)

	err = ratingService.AddRating(ctx, donor.ID, 4)
	require.NoError(t, err)

	err = ratingService.AddRating(ctx, donor.ID, 5)
	require.NoError(t, err)

	// Check average
	avgRating, err := ratingService.GetAverageRating(ctx, donor.ID)
	require.NoError(t, err)
	require.InDelta(t, 4.666, avgRating, 0.01)
}

func TestRating_GetTopDonors(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()
	defer CleanupTestDB(t, db)

	ctx := context.Background()
	donorRepo := store.NewPostgresDonorStore(db)
	ratingRepo := store.NewPostgresRatingStore(db)
	donorService := service.NewDonorService(donorRepo)
	ratingService := service.NewRatingService(ratingRepo)

	// Create donors
	donor1, _ := donorService.RegisterDonor(ctx, "donor-top-1", "Top Restaurant 1", "111 Top St")
	donor2, _ := donorService.RegisterDonor(ctx, "donor-top-2", "Top Restaurant 2", "222 Top St")

	// Add ratings
	ratingService.AddRating(ctx, donor1.ID, 5)
	ratingService.AddRating(ctx, donor1.ID, 5)
	ratingService.AddRating(ctx, donor2.ID, 4)

	// Get top donors
	topDonors, err := ratingService.GetTopDonors(ctx, 10)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(topDonors), 2)
	require.Equal(t, donor1.ID, topDonors[0].DonorID)
}
