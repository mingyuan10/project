package repository

import (
	"gorm.io/gorm"

	"project/internal/model"
)

// UserRepository is an interface for user repository
type UserRepository interface {
	GetByID(id uint) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	Create(user *model.User) error
	Update(user *model.User) error
	Delete(id uint) error
	List(offset, limit int) ([]model.User, error)
}

// userRepository is the implementation of UserRepository
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository with dependency injection
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// GetByID gets a user by ID
func (r *userRepository) GetByID(id uint) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByEmail gets a user by email
func (r *userRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Create creates a new user
func (r *userRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// Update updates a user
func (r *userRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// Delete deletes a user by ID (soft delete)
func (r *userRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

// List gets a list of users with pagination
func (r *userRepository) List(offset, limit int) ([]model.User, error) {
	var users []model.User
	if err := r.db.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// ItemRepository is an interface for item repository
type ItemRepository interface {
	GetByID(id uint) (*model.Item, error)
	Create(item *model.Item) error
	Update(item *model.Item) error
	Delete(id uint) error
	List(offset, limit int) ([]model.Item, error)
}

// itemRepository is the implementation of ItemRepository
type itemRepository struct {
	db *gorm.DB
}

// NewItemRepository creates a new ItemRepository with dependency injection
func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

// GetByID gets an item by ID
func (r *itemRepository) GetByID(id uint) (*model.Item, error) {
	var item model.Item
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// Create creates a new item
func (r *itemRepository) Create(item *model.Item) error {
	return r.db.Create(item).Error
}

// Update updates an item
func (r *itemRepository) Update(item *model.Item) error {
	return r.db.Save(item).Error
}

// Delete deletes an item by ID (soft delete)
func (r *itemRepository) Delete(id uint) error {
	return r.db.Delete(&model.Item{}, id).Error
}

// List gets a list of items with pagination
func (r *itemRepository) List(offset, limit int) ([]model.Item, error) {
	var items []model.Item
	if err := r.db.Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
