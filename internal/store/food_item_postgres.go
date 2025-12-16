package store

import (
	"context"
	"database/sql"

	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
)

type postgresFoodItemStore struct {
	db *sql.DB
}

func NewPostgresFoodItemStore(db *sql.DB) repository.FoodItemRepository {
	return &postgresFoodItemStore{db: db}
}

func (s *postgresFoodItemStore) Create(ctx context.Context, item *domain.FoodItemSimple) error {
	query := `INSERT INTO food_items (id, donor_id, name, quantity, expires_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := s.db.ExecContext(ctx, query, item.ID, item.DonorID, item.Name, item.Quantity, item.ExpiresAt)
	return err
}

func (s *postgresFoodItemStore) FindByID(ctx context.Context, id string) (*domain.FoodItemSimple, error) {
	query := `SELECT id, donor_id, name, quantity, expires_at FROM food_items WHERE id = $1`
	var item domain.FoodItemSimple
	err := s.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.DonorID, &item.Name, &item.Quantity, &item.ExpiresAt)
	if err == sql.ErrNoRows {
		return nil, repository.ErrFoodItemNotFound
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *postgresFoodItemStore) FindByDonorID(ctx context.Context, donorID string) ([]*domain.FoodItemSimple, error) {
	query := `SELECT id, donor_id, name, quantity, expires_at FROM food_items WHERE donor_id = $1`
	rows, err := s.db.QueryContext(ctx, query, donorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*domain.FoodItemSimple
	for rows.Next() {
		var item domain.FoodItemSimple
		if err := rows.Scan(&item.ID, &item.DonorID, &item.Name, &item.Quantity, &item.ExpiresAt); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, rows.Err()
}

func (s *postgresFoodItemStore) List(ctx context.Context, limit, offset int) ([]*domain.FoodItemSimple, error) {
	query := `SELECT id, donor_id, name, quantity, expires_at FROM food_items ORDER BY id LIMIT $1 OFFSET $2`
	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*domain.FoodItemSimple
	for rows.Next() {
		var item domain.FoodItemSimple
		if err := rows.Scan(&item.ID, &item.DonorID, &item.Name, &item.Quantity, &item.ExpiresAt); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, rows.Err()
}

func (s *postgresFoodItemStore) Update(ctx context.Context, item *domain.FoodItemSimple) error {
	query := `UPDATE food_items SET donor_id = $1, name = $2, quantity = $3, expires_at = $4 WHERE id = $5`
	_, err := s.db.ExecContext(ctx, query, item.DonorID, item.Name, item.Quantity, item.ExpiresAt, item.ID)
	return err
}

func (s *postgresFoodItemStore) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM food_items WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
