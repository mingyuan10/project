package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"project/internal/model"
	"project/internal/service"
	"project/pkg/response"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(db),
	}
}

// HandleGetUser 处理获取用户请求
func (h *UserHandler) HandleGetUser(c fiber.Ctx) error {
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

// HandleCreateUser 处理创建用户请求
func (h *UserHandler) HandleCreateUser(c fiber.Ctx) error {
	ctx := c.Context()

	type CreateUserRequest struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	var req CreateUserRequest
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

// HandleListUsers 处理获取用户列表请求
func (h *UserHandler) HandleListUsers(c fiber.Ctx) error {
	ctx := c.Context()

	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	users, err := h.userService.ListUsers(ctx, offset, limit)
	if err != nil {
		return response.ServerError(c, "Failed to get users")
	}

	return response.Success(c, users)
}

// HandleUpdateUser 处理更新用户请求
func (h *UserHandler) HandleUpdateUser(c fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	type UpdateUserRequest struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	var req UpdateUserRequest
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

// HandleDeleteUser 处理删除用户请求
func (h *UserHandler) HandleDeleteUser(c fiber.Ctx) error {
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
