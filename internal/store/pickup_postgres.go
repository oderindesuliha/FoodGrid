package store

import (
	"context"
	"database/sql"

	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
)

type postgresPickupStore struct {
	db *sql.DB
}

func NewPostgresPickupStore(db *sql.DB) repository.PickupRepository {
	return &postgresPickupStore{db: db}
}

func (s *postgresPickupStore) Create(ctx context.Context, pickup *domain.Pickup) error {
	query := `INSERT INTO pickups (id, food_item_id, scheduled_at) VALUES ($1, $2, $3)`
	_, err := s.db.ExecContext(ctx, query, pickup.ID, pickup.FoodItemID, pickup.ScheduledAt)
	return err
}

func (s *postgresPickupStore) FindByID(ctx context.Context, id string) (*domain.Pickup, error) {
	query := `SELECT id, food_item_id, scheduled_at FROM pickups WHERE id = $1`
	var pickup domain.Pickup
	err := s.db.QueryRowContext(ctx, query, id).Scan(&pickup.ID, &pickup.FoodItemID, &pickup.ScheduledAt)
	if err == sql.ErrNoRows {
		return nil, repository.ErrPickupNotFound
	}
	if err != nil {
		return nil, err
	}
	return &pickup, nil
}

func (s *postgresPickupStore) FindByFoodItemID(ctx context.Context, foodItemID string) ([]*domain.Pickup, error) {
	query := `SELECT id, food_item_id, scheduled_at FROM pickups WHERE food_item_id = $1`
	rows, err := s.db.QueryContext(ctx, query, foodItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pickups []*domain.Pickup
	for rows.Next() {
		var pickup domain.Pickup
		if err := rows.Scan(&pickup.ID, &pickup.FoodItemID, &pickup.ScheduledAt); err != nil {
			return nil, err
		}
		pickups = append(pickups, &pickup)
	}
	return pickups, rows.Err()
}

func (s *postgresPickupStore) List(ctx context.Context, limit, offset int) ([]*domain.Pickup, error) {
	query := `SELECT id, food_item_id, scheduled_at FROM pickups ORDER BY id LIMIT $1 OFFSET $2`
	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pickups []*domain.Pickup
	for rows.Next() {
		var pickup domain.Pickup
		if err := rows.Scan(&pickup.ID, &pickup.FoodItemID, &pickup.ScheduledAt); err != nil {
			return nil, err
		}
		pickups = append(pickups, &pickup)
	}
	return pickups, rows.Err()
}

func (s *postgresPickupStore) Update(ctx context.Context, pickup *domain.Pickup) error {
	query := `UPDATE pickups SET food_item_id = $1, scheduled_at = $2 WHERE id = $3`
	_, err := s.db.ExecContext(ctx, query, pickup.FoodItemID, pickup.ScheduledAt, pickup.ID)
	return err
}

func (s *postgresPickupStore) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM pickups WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
