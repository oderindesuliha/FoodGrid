package repository

import (
	"FoodGrid/internal/domain"
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type UserRepository interface {
	RegisterUser(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, userID uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)
	FindByType(ctx context.Context, userType domain.UserType, limit, offset int) ([]*domain.User, error)
}

type postgresUserRepository struct {
	database *sql.DB
}

func NewUserRepository(database *sql.DB) UserRepository {
	return &postgresUserRepository{
		database: database,
	}
}

func (r *postgresUserRepository) RegisterUser(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (email, password, name, phone, location_address, type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, location_latitude, location_longitude, created_at, updated_at
	`
	return r.database.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.Password,
		user.Name,
		user.Phone,
		user.Location.Address,
		user.UserType.String(),
	).Scan(&user.ID, &user.Location.Latitude, &user.Location.Longitude, &user.CreatedAt, &user.UpdatedAt)
}

func (r *postgresUserRepository) FindByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, email, password, name, phone, location_latitude, location_longitude, 
		       location_address, verified, rating, type, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	user := &domain.User{}
	var userTypeStr string

	err := r.database.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.Phone,
		&user.Location.Latitude,
		&user.Location.Longitude,
		&user.Location.Address,
		&user.Verified,
		&user.Rating,
		&userTypeStr,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.UserType, err = domain.ParseUserType(userTypeStr)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *postgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, email, password, name, phone, location_latitude, location_longitude, 
		       location_address, verified, rating, type, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	user := &domain.User{}
	var userTypeStr string

	err := r.database.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.Phone,
		&user.Location.Latitude,
		&user.Location.Longitude,
		&user.Location.Address,
		&user.Verified,
		&user.Rating,
		&userTypeStr,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.UserType, err = domain.ParseUserType(userTypeStr)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *postgresUserRepository) Update(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users
		SET email = $1, password = $2, name = $3, phone = $4, 
		    location_latitude = $5, location_longitude = $6, location_address = $7,
		    verified = $8, rating = $9, type = $10, updated_at = CURRENT_TIMESTAMP
		WHERE id = $11
	`
	_, err := r.database.ExecContext(
		ctx,
		query,
		user.Email,
		user.Password,
		user.Name,
		user.Phone,
		user.Location.Latitude,
		user.Location.Longitude,
		user.Location.Address,
		user.Verified,
		user.Rating,
		user.UserType.String(),
		user.ID,
	)
	return err
}

func (r *postgresUserRepository) Delete(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.database.ExecContext(ctx, query, userID)
	return err
}

func (r *postgresUserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	query := `
		SELECT id, email, password, name, phone, location_latitude, location_longitude, 
		       location_address, verified, rating, type, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.database.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		user := &domain.User{}
		var userTypeStr string

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Password,
			&user.Name,
			&user.Phone,
			&user.Location.Latitude,
			&user.Location.Longitude,
			&user.Location.Address,
			&user.Verified,
			&user.Rating,
			&userTypeStr,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		user.UserType, err = domain.ParseUserType(userTypeStr)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *postgresUserRepository) FindByType(ctx context.Context, userType domain.UserType, limit, offset int) ([]*domain.User, error) {
	query := `
		SELECT id, email, password, name, phone, location_latitude, location_longitude, 
		       location_address, verified, rating, type, created_at, updated_at
		FROM users
		WHERE type = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.database.QueryContext(ctx, query, userType.String(), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		user := &domain.User{}
		var userTypeStr string

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Password,
			&user.Name,
			&user.Phone,
			&user.Location.Latitude,
			&user.Location.Longitude,
			&user.Location.Address,
			&user.Verified,
			&user.Rating,
			&userTypeStr,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		user.UserType, err = domain.ParseUserType(userTypeStr)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}
