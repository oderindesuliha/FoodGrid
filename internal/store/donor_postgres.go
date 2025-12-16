package store

import (
	"context"
	"database/sql"

	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
)

type postgresDonorStore struct {
	db *sql.DB
}

func NewPostgresDonorStore(db *sql.DB) repository.DonorRepository {
	return &postgresDonorStore{db: db}
}

func (s *postgresDonorStore) Create(ctx context.Context, donor *domain.Donor) error {
	query := `INSERT INTO donors (id, name, location) VALUES ($1, $2, $3)`
	_, err := s.db.ExecContext(ctx, query, donor.ID, donor.Name, donor.Location)
	return err
}

func (s *postgresDonorStore) FindByID(ctx context.Context, id string) (*domain.Donor, error) {
	query := `SELECT id, name, location FROM donors WHERE id = $1`
	var donor domain.Donor
	err := s.db.QueryRowContext(ctx, query, id).Scan(&donor.ID, &donor.Name, &donor.Location)
	if err == sql.ErrNoRows {
		return nil, repository.ErrDonorNotFound
	}
	if err != nil {
		return nil, err
	}
	return &donor, nil
}

func (s *postgresDonorStore) List(ctx context.Context, limit, offset int) ([]*domain.Donor, error) {
	query := `SELECT id, name, location FROM donors ORDER BY id LIMIT $1 OFFSET $2`
	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var donors []*domain.Donor
	for rows.Next() {
		var donor domain.Donor
		if err := rows.Scan(&donor.ID, &donor.Name, &donor.Location); err != nil {
			return nil, err
		}
		donors = append(donors, &donor)
	}
	return donors, rows.Err()
}

func (s *postgresDonorStore) Update(ctx context.Context, donor *domain.Donor) error {
	query := `UPDATE donors SET name = $1, location = $2 WHERE id = $3`
	_, err := s.db.ExecContext(ctx, query, donor.Name, donor.Location, donor.ID)
	return err
}

func (s *postgresDonorStore) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM donors WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
