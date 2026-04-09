package response

import (
	"github.com/gofiber/fiber/v3"
)

// Response 统一响应结构
type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

// 常用响应码
const (
	CodeSuccess      = 200
	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeNotFound     = 404
	CodeServerError  = 500
)

// 常用响应消息
const (
	MsgSuccess      = "success"
	MsgBadRequest   = "bad request"
	MsgUnauthorized = "unauthorized"
	MsgForbidden    = "forbidden"
	MsgNotFound     = "not found"
	MsgServerError  = "internal server error"
)

// Success 成功响应
func Success(c fiber.Ctx, data interface{}) error {
	return c.JSON(Response{
		Code: CodeSuccess,
		Data: data,
		Msg:  MsgSuccess,
	})
}

// SuccessWithMsg 成功响应（自定义消息）
func SuccessWithMsg(c fiber.Ctx, data interface{}, msg string) error {
	return c.JSON(Response{
		Code: CodeSuccess,
		Data: data,
		Msg:  msg,
	})
}

// Error 错误响应
func Error(c fiber.Ctx, code int, msg string) error {
	return c.Status(code).JSON(Response{
		Code: code,
		Data: nil,
		Msg:  msg,
	})
}

// BadRequest 400 错误响应
func BadRequest(c fiber.Ctx, msg string) error {
	if msg == "" {
		msg = MsgBadRequest
	}
	return c.Status(fiber.StatusBadRequest).JSON(Response{
		Code: CodeBadRequest,
		Data: nil,
		Msg:  msg,
	})
}

// Unauthorized 401 错误响应
func Unauthorized(c fiber.Ctx, msg string) error {
	if msg == "" {
		msg = MsgUnauthorized
	}
	return c.Status(fiber.StatusUnauthorized).JSON(Response{
		Code: CodeUnauthorized,
		Data: nil,
		Msg:  msg,
	})
}

// Forbidden 403 错误响应
func Forbidden(c fiber.Ctx, msg string) error {
	if msg == "" {
		msg = MsgForbidden
	}
	return c.Status(fiber.StatusForbidden).JSON(Response{
		Code: CodeForbidden,
		Data: nil,
		Msg:  msg,
	})
}

// NotFound 404 错误响应
func NotFound(c fiber.Ctx, msg string) error {
	if msg == "" {
		msg = MsgNotFound
	}
	return c.Status(fiber.StatusNotFound).JSON(Response{
		Code: CodeNotFound,
		Data: nil,
		Msg:  msg,
	})
}

// ServerError 500 错误响应
func ServerError(c fiber.Ctx, msg string) error {
	if msg == "" {
		msg = MsgServerError
	}
	return c.Status(fiber.StatusInternalServerError).JSON(Response{
		Code: CodeServerError,
		Data: nil,
		Msg:  msg,
	})
}

// CustomError 自定义错误响应
func CustomError(c fiber.Ctx, httpStatus, code int, msg string) error {
	return c.Status(httpStatus).JSON(Response{
		Code: code,
		Data: nil,
		Msg:  msg,
	})
}

// List 列表响应（带分页）
func List(c fiber.Ctx, data interface{}, total int64, page, pageSize int) error {
	return c.JSON(Response{
		Code: CodeSuccess,
		Data: fiber.Map{
			"list":      data,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
		Msg: MsgSuccess,
	})
}
