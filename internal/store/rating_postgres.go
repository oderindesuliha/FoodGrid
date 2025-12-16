package store

import (
	"context"
	"database/sql"

	"FoodGrid/internal/repository"
)

type postgresRatingStore struct {
	db *sql.DB
}

func NewPostgresRatingStore(db *sql.DB) repository.RatingRepository {
	return &postgresRatingStore{db: db}
}

func (s *postgresRatingStore) AddRating(ctx context.Context, donorID string, rating int) error {
	if rating < 1 || rating > 5 {
		return repository.ErrInvalidRating
	}
	query := `INSERT INTO ratings (donor_id, rating) VALUES ($1, $2)`
	_, err := s.db.ExecContext(ctx, query, donorID, rating)
	return err
}

func (s *postgresRatingStore) GetAverageRating(ctx context.Context, donorID string) (float64, error) {
	query := `SELECT COALESCE(AVG(rating), 0) FROM ratings WHERE donor_id = $1`
	var avg float64
	err := s.db.QueryRowContext(ctx, query, donorID).Scan(&avg)
	return avg, err
}

func (s *postgresRatingStore) GetTopDonors(ctx context.Context, limit int) ([]repository.DonorRating, error) {
	query := `
		SELECT donor_id, AVG(rating) as avg_rating, COUNT(*) as total_ratings
		FROM ratings
		GROUP BY donor_id
		ORDER BY avg_rating DESC, total_ratings DESC
		LIMIT $1
	`
	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ratings []repository.DonorRating
	for rows.Next() {
		var r repository.DonorRating
		if err := rows.Scan(&r.DonorID, &r.AverageRating, &r.TotalRatings); err != nil {
			return nil, err
		}
		ratings = append(ratings, r)
	}
	return ratings, rows.Err()
}
