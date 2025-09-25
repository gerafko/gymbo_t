package services

import (
	"context"
	"time"

	repository "gymbo_t/internal/db"
)

type MealService interface {
	CreateMealPlan(ctx context.Context, userID int64, date time.Time, description string) (*repository.MealPlan, error)
	GetMealPlansByUser(ctx context.Context, userID int64) ([]repository.MealPlan, error)
	DeleteMealPlan(ctx context.Context, date time.Time, userID int64) error
	GetFutureUserMealPlans(ctx context.Context, userID int64) ([]repository.MealPlan, error)
	GetPeriodUserMealPlans(ctx context.Context, start time.Time, end time.Time, userID int64) ([]repository.MealPlan, error)
	GetTodayUserMealPlans(ctx context.Context, userID int64) ([]repository.MealPlan, error)
	UpdateUserMealPlans(ctx context.Context, userID int64, date time.Time, description string) (repository.MealPlan, error)
}

type mealService struct {
	repo *repository.Repository
}

func NewMealService(repo *repository.Repository) MealService {
	return &mealService{repo: repo}
}

func (s *mealService) CreateMealPlan(ctx context.Context, userID int64, date time.Time, description string) (*repository.MealPlan, error) {
	return s.repo.CreateMealPlan(ctx, userID, date, description)
}

func (s *mealService) GetMealPlansByUser(ctx context.Context, userID int64) ([]repository.MealPlan, error) {
	return s.repo.GetMealPlansByUser(ctx, userID)
}

func (s *mealService) DeleteMealPlan(ctx context.Context, date time.Time, userID int64) error {
	return s.repo.DeleteMealPlan(ctx, date, userID)
}

func (s *mealService) GetFutureUserMealPlans(ctx context.Context, userID int64) ([]repository.MealPlan, error) {
	return s.repo.GetFutureMealPlansByUser(ctx, userID)
}

func (s *mealService) GetPeriodUserMealPlans(ctx context.Context, start time.Time, end time.Time,
	userID int64) ([]repository.MealPlan, error) {
	return s.repo.GetPeriodMealPlansByUser(ctx, start, end, userID)
}

func (s *mealService) GetTodayUserMealPlans(ctx context.Context, userID int64) ([]repository.MealPlan, error) {
	return s.repo.GetTodayMealPlansByUser(ctx, userID)
}

func (s *mealService) UpdateUserMealPlans(ctx context.Context, userID int64, date time.Time,
	description string) (repository.MealPlan, error) {
	return s.repo.UpdateMealPlan(ctx, userID, date, description)
}
