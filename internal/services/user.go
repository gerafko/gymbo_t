package services

import (
	"context"

	repository "gymbo_t/internal/db"
)

type UserService interface {
	UpsertUser(ctx context.Context, telegramID int64, role *string, name, username string) (*repository.User, error)
	GetByTelegramID(ctx context.Context, telegramID int64) (*repository.User, error)
	GetByUsername(ctx context.Context, username string) (*repository.User, error)
	UpdateRole(ctx context.Context, userID int64, role string) error
	AttachClient(ctx context.Context, trainerID, clientID int64) error
	GetClients(ctx context.Context, trainerID int64) ([]repository.User, error)
	DeleteClient(ctx context.Context, trainerID, clientID int64) error
	GetTrainersByClientId(ctx context.Context, clientID int64) ([]repository.List, error)
}

type userService struct {
	repo *repository.Repository
}

func NewUserService(repo *repository.Repository) UserService {
	return &userService{repo: repo}
}

func (s *userService) UpsertUser(ctx context.Context, telegramID int64, role *string, name, username string) (*repository.User, error) {
	return s.repo.UpsertUser(ctx, telegramID, role, name, username)
}

func (s *userService) GetByTelegramID(ctx context.Context, telegramID int64) (*repository.User, error) {
	return s.repo.GetUserById(ctx, telegramID)
}

func (s *userService) GetByUsername(ctx context.Context, username string) (*repository.User, error) {
	return s.repo.GetUserByUsername(ctx, username)
}

func (s *userService) UpdateRole(ctx context.Context, userID int64, role string) error {
	return s.repo.UpdateUserRole(ctx, userID, role)
}

func (s *userService) AttachClient(ctx context.Context, trainerID, clientID int64) error {
	return s.repo.AttachClientToTrainer(ctx, trainerID, clientID)
}

func (s *userService) GetClients(ctx context.Context, trainerID int64) ([]repository.User, error) {
	return s.repo.GetClientsOfTrainer(ctx, trainerID)
}

func (s *userService) DeleteClient(ctx context.Context, trainerID, clientID int64) error {
	return s.repo.DeleteClientFromTrainer(ctx, trainerID, clientID)
}

func (s *userService) GetTrainersByClientId(ctx context.Context, clientID int64) ([]repository.List, error) {
	return s.repo.GetTrainersByClient(ctx, clientID)
}
