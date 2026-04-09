package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"project/internal/model"
	"project/internal/repository"
)

// UserService is an interface for user service
type UserService interface {
	GetUser(ctx context.Context, id uint) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	CreateUser(ctx context.Context, user *model.User) error
	UpdateUser(ctx context.Context, user *model.User) error
	DeleteUser(ctx context.Context, id uint) error
	ListUsers(ctx context.Context, offset, limit int) ([]model.User, error)
}

// userService is the implementation of UserService
type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new UserService with dependency injection
func NewUserService(db *gorm.DB) UserService {
	return &userService{
		repo: repository.NewUserRepository(db),
	}
}

// GetUser gets a user by ID
func (s *userService) GetUser(ctx context.Context, id uint) (*model.User, error) {
	if id == 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.repo.GetByID(id)
}

// GetUserByEmail gets a user by email
func (s *userService) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	return s.repo.GetByEmail(email)
}

// CreateUser creates a new user
func (s *userService) CreateUser(ctx context.Context, user *model.User) error {
	if user.Name == "" {
		return errors.New("name is required")
	}
	if user.Email == "" {
		return errors.New("email is required")
	}
	return s.repo.Create(user)
}

// UpdateUser updates a user
func (s *userService) UpdateUser(ctx context.Context, user *model.User) error {
	if user.ID == 0 {
		return errors.New("invalid user ID")
	}
	return s.repo.Update(user)
}

// DeleteUser deletes a user by ID
func (s *userService) DeleteUser(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("invalid user ID")
	}
	return s.repo.Delete(id)
}

// ListUsers gets a list of users with pagination
func (s *userService) ListUsers(ctx context.Context, offset, limit int) ([]model.User, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.List(offset, limit)
}

// ItemService is an interface for item service
type ItemService interface {
	GetItem(ctx context.Context, id uint) (*model.Item, error)
	CreateItem(ctx context.Context, item *model.Item) error
	UpdateItem(ctx context.Context, item *model.Item) error
	DeleteItem(ctx context.Context, id uint) error
	ListItems(ctx context.Context, offset, limit int) ([]model.Item, error)
}

// itemService is the implementation of ItemService
type itemService struct {
	repo repository.ItemRepository
}

// NewItemService creates a new ItemService with dependency injection
func NewItemService(db *gorm.DB) ItemService {
	return &itemService{
		repo: repository.NewItemRepository(db),
	}
}

// GetItem gets an item by ID
func (s *itemService) GetItem(ctx context.Context, id uint) (*model.Item, error) {
	if id == 0 {
		return nil, errors.New("invalid item ID")
	}
	return s.repo.GetByID(id)
}

// CreateItem creates a new item
func (s *itemService) CreateItem(ctx context.Context, item *model.Item) error {
	if item.Name == "" {
		return errors.New("name is required")
	}
	return s.repo.Create(item)
}

// UpdateItem updates an item
func (s *itemService) UpdateItem(ctx context.Context, item *model.Item) error {
	if item.ID == 0 {
		return errors.New("invalid item ID")
	}
	return s.repo.Update(item)
}

// DeleteItem deletes an item by ID
func (s *itemService) DeleteItem(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("invalid item ID")
	}
	return s.repo.Delete(id)
}

// ListItems gets a list of items with pagination
func (s *itemService) ListItems(ctx context.Context, offset, limit int) ([]model.Item, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.List(offset, limit)
}
