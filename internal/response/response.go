package response

import (
	"github.com/gofiber/fiber/v3"
)

type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

const (
	CodeSuccess      = 200
	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeNotFound     = 404
	CodeServerError  = 500
)

const (
	MsgSuccess      = "success"
	MsgBadRequest   = "bad request"
	MsgUnauthorized = "unauthorized"
	MsgForbidden    = "forbidden"
	MsgNotFound     = "not found"
	MsgServerError  = "internal server error"
)

func Success(c fiber.Ctx, data interface{}) error {
	return c.JSON(Response{
		Code: CodeSuccess,
		Data: data,
		Msg:  MsgSuccess,
	})
}

func SuccessWithMsg(c fiber.Ctx, data interface{}, msg string) error {
	return c.JSON(Response{
		Code: CodeSuccess,
		Data: data,
		Msg:  msg,
	})
}

func Error(c fiber.Ctx, code int, msg string) error {
	return c.Status(code).JSON(Response{
		Code: code,
		Data: nil,
		Msg:  msg,
	})
}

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

func CustomError(c fiber.Ctx, httpStatus, code int, msg string) error {
	return c.Status(httpStatus).JSON(Response{
		Code: code,
		Data: nil,
		Msg:  msg,
	})
}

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
