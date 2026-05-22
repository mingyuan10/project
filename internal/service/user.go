package service

import (
	"context"
	"errors"

	"project/internal/model"
	"project/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUser(ctx context.Context, id uint) (*model.User, error) {
	if id == 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	return s.repo.GetByEmail(ctx, email)
}

func (s *UserService) CreateUser(ctx context.Context, user *model.User) error {
	if user.Name == "" {
		return errors.New("name is required")
	}
	if user.Email == "" {
		return errors.New("email is required")
	}
	return s.repo.Create(ctx, user)
}

func (s *UserService) UpdateUser(ctx context.Context, user *model.User) error {
	if user.ID == 0 {
		return errors.New("invalid user ID")
	}
	return s.repo.Update(ctx, user)
}

func (s *UserService) DeleteUser(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("invalid user ID")
	}
	return s.repo.Delete(ctx, id)
}

func (s *UserService) ListUsers(ctx context.Context, offset, limit int) ([]model.User, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.List(ctx, offset, limit)
}
