package services

import (
	"context"
	"time"

	repository "gymbo_t/internal/db"
)

type WorkoutService interface {
	CreateWorkout(ctx context.Context, authorID, userID int64, date time.Time, notes string) (*repository.Workout, error)
	GetUserWorkouts(ctx context.Context, userID int64) ([]repository.Workout, error)
	GetFutureUserWorkouts(ctx context.Context, userID int64) ([]repository.Workout, error)
	GetPeriodUserWorkouts(ctx context.Context, start time.Time, end time.Time, userID int64) ([]repository.Workout, error)
	GetTodayUserWorkouts(ctx context.Context, userID int64) ([]repository.Workout, error)
	UpdateUserWorkout(ctx context.Context, userID int64, date time.Time, notes string) (repository.Workout, error)
	DeleteUserWorkout(ctx context.Context, userID int64, date time.Time) error
}

type workoutService struct {
	repo *repository.Repository
}

func NewWorkoutService(repo *repository.Repository) WorkoutService {
	return &workoutService{repo: repo}
}

func (s *workoutService) CreateWorkout(ctx context.Context, authorID, userID int64, date time.Time,
	notes string) (*repository.Workout, error) {
	return s.repo.CreateWorkout(ctx, authorID, userID, date, notes)
}

func (s *workoutService) GetUserWorkouts(ctx context.Context, userID int64) ([]repository.Workout, error) {
	return s.repo.GetWorkoutsByUser(ctx, userID)
}

func (s *workoutService) GetFutureUserWorkouts(ctx context.Context, userID int64) ([]repository.Workout, error) {
	return s.repo.GetFutureWorkoutsByUser(ctx, userID)
}

func (s *workoutService) GetPeriodUserWorkouts(ctx context.Context, start time.Time, end time.Time,
	userID int64) ([]repository.Workout, error) {
	return s.repo.GetPeriodWorkoutsByUser(ctx, start, end, userID)
}

func (s *workoutService) GetTodayUserWorkouts(ctx context.Context, userID int64) ([]repository.Workout, error) {
	return s.repo.GetTodayWorkoutsByUser(ctx, userID)
}

func (s *workoutService) UpdateUserWorkout(ctx context.Context, userID int64, date time.Time, notes string) (repository.Workout, error) {
	return s.repo.UpdateWorkoutByDate(ctx, date, userID, notes)
}

func (s *workoutService) DeleteUserWorkout(ctx context.Context, userID int64, date time.Time) error {
	return s.repo.DeleteWorkoutByDate(ctx, date, userID)
}
