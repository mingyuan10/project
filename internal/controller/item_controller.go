package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"project/internal/model"
	"project/internal/response"
	"project/internal/service"
)

type ItemController struct {
	itemService *service.ItemService
}

func NewItemController(itemService *service.ItemService) *ItemController {
	return &ItemController{
		itemService: itemService,
	}
}

func (h *ItemController) Get(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid item ID")
	}

	item, err := h.itemService.GetItem(ctx, uint(id))
	if err != nil {
		return response.NotFound(c, "Item not found")
	}

	return response.Success(c, item)
}

func (h *ItemController) Create(c fiber.Ctx) error {
	ctx := c.Context()

	type CreateItemReq struct {
		Name   string `json:"name"`
		UserID uint   `json:"user_id"`
	}

	var req CreateItemReq
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	item := &model.Item{
		Name:   req.Name,
		UserID: req.UserID,
	}

	if err := h.itemService.CreateItem(ctx, item); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.SuccessWithMsg(c, item, "Item created successfully")
}

func (h *ItemController) Update(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid item ID")
	}

	type UpdateItemReq struct {
		Name   string `json:"name"`
		UserID uint   `json:"user_id"`
	}

	var req UpdateItemReq
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	item := &model.Item{
		ID:     uint(id),
		Name:   req.Name,
		UserID: req.UserID,
	}

	if err := h.itemService.UpdateItem(ctx, item); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.SuccessWithMsg(c, item, "Item updated successfully")
}

func (h *ItemController) Delete(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid item ID")
	}

	if err := h.itemService.DeleteItem(ctx, uint(id)); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.SuccessWithMsg(c, nil, "Item deleted successfully")
}

func (h *ItemController) List(c fiber.Ctx) error {
	ctx := c.Context()

	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	items, err := h.itemService.ListItems(ctx, offset, limit)
	if err != nil {
		return response.ServerError(c, "Failed to get items")
	}

	return response.Success(c, items)
}
