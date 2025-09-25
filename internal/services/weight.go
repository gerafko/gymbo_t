package services

import (
	"context"
	"time"

	repository "gymbo_t/internal/db"
)

type WeightService interface {
	CreateWeightLog(ctx context.Context, userID int64, date time.Time, weight float64) (*repository.Weight, error)
	GetWeightsByUser(ctx context.Context, userID int64) ([]repository.Weight, error)
}

type weightService struct {
	repo *repository.Repository
}

func NewWeightService(repo *repository.Repository) WeightService {
	return &weightService{repo: repo}
}

func (s *weightService) CreateWeightLog(ctx context.Context, userID int64, date time.Time, weight float64) (*repository.Weight, error) {
	return s.repo.CreateWeightLog(ctx, userID, date, weight)
}

func (s *weightService) GetWeightsByUser(ctx context.Context, userID int64) ([]repository.Weight, error) {
	return s.repo.GetWeightsByUser(ctx, userID)
}
