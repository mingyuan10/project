package service

import (
	"context"
	"errors"

	"project/internal/model"
	"project/internal/repository"
)

type ItemService struct {
	repo *repository.ItemRepository
}

func NewItemService(repo *repository.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) GetItem(ctx context.Context, id uint) (*model.Item, error) {
	if id == 0 {
		return nil, errors.New("invalid item ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ItemService) CreateItem(ctx context.Context, item *model.Item) error {
	if item.Name == "" {
		return errors.New("name is required")
	}
	return s.repo.Create(ctx, item)
}

func (s *ItemService) UpdateItem(ctx context.Context, item *model.Item) error {
	if item.ID == 0 {
		return errors.New("invalid item ID")
	}
	return s.repo.Update(ctx, item)
}

func (s *ItemService) DeleteItem(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("invalid item ID")
	}
	return s.repo.Delete(ctx, id)
}

func (s *ItemService) ListItems(ctx context.Context, offset, limit int) ([]model.Item, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.List(ctx, offset, limit)
}
