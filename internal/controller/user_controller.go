package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"project/internal/dto"
	"project/internal/model"
	"project/internal/response"
	"project/internal/service"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

func (h *UserController) Get(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	user, err := h.userService.GetUser(ctx, uint(id))
	if err != nil {
		return response.NotFound(c, "User not found")
	}

	return response.Success(c, user)
}

func (h *UserController) Create(c fiber.Ctx) error {
	ctx := c.Context()

	var req dto.CreateUserReq
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	user := &model.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.userService.CreateUser(ctx, user); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.SuccessWithMsg(c, user, "User created successfully")
}

func (h *UserController) List(c fiber.Ctx) error {
	ctx := c.Context()

	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	users, err := h.userService.ListUsers(ctx, offset, limit)
	if err != nil {
		return response.ServerError(c, "Failed to get users")
	}

	return response.Success(c, users)
}

func (h *UserController) Update(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req dto.UpdateUserReq
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	user := &model.User{
		ID:    uint(id),
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.userService.UpdateUser(ctx, user); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.SuccessWithMsg(c, user, "User updated successfully")
}

func (h *UserController) Delete(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	if err := h.userService.DeleteUser(ctx, uint(id)); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.SuccessWithMsg(c, nil, "User deleted successfully")
}
