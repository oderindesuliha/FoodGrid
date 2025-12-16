package service

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"context"
	"errors"
)

var ErrDonorAlreadyExists = errors.New("donor already exists")

type DonorService interface {
	RegisterDonor(ctx context.Context, id, name, location string) (*domain.Donor, error)
	GetDonor(ctx context.Context, id string) (*domain.Donor, error)
	ListDonors(ctx context.Context, limit, offset int) ([]*domain.Donor, error)
}

type donorService struct {
	repo repository.DonorRepository
}

func NewDonorService(repo repository.DonorRepository) DonorService {
	return &donorService{
		repo: repo,
	}
}

func (s *donorService) RegisterDonor(ctx context.Context, id, name, location string) (*domain.Donor, error) {
	donor, err := domain.NewDonor(id, name, location)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err == nil && existing != nil {
		return nil, ErrDonorAlreadyExists
	}
	if err != nil && !errors.Is(err, repository.ErrDonorNotFound) {
		return nil, err
	}

	if err := s.repo.Create(ctx, donor); err != nil {
		return nil, err
	}

	return donor, nil
}

func (s *donorService) GetDonor(ctx context.Context, id string) (*domain.Donor, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *donorService) ListDonors(ctx context.Context, limit, offset int) ([]*domain.Donor, error) {
	return s.repo.List(ctx, limit, offset)
}
