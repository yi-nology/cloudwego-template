// Package errors 业务错误：统一到 oekit/pkg/errors 的 BizError 载体。
// handler 层用 mw.Fail(ctx, c, err) 出口；勿再引入第二套 BizError 实现。
package errors

import (
	ektErrors "github.com/oekit/pkg/errors"
)

// 业务码与 HTTP 对齐的命名工厂（与 oekit BizError 同源）。
// 自定义业务码用 NewBiz / WrapBiz（HTTPCode=0，由 StatusMapper 推导）。

const (
	CodeSuccess            = 0
	CodeBadRequest         = 400
	CodeUnauthorized       = 401
	CodeForbidden          = 403
	CodeNotFound           = 404
	CodeConflict           = 409
	CodeInternalError      = 500
	CodeServiceUnavailable = 503
	CodeTooManyRequests    = 429
)

// BadRequest / Unauthorized / Forbidden / NotFound / Conflict / InternalError
// 与历史调用点同名，返回 *ektErrors.BizError。
func BadRequest(message string) *ektErrors.BizError {
	if message == "" {
		message = "bad request"
	}
	return ektErrors.NewBadRequestError(message)
}

func Unauthorized(message string) *ektErrors.BizError {
	if message == "" {
		message = "unauthorized"
	}
	return ektErrors.NewUnauthorizedError(message)
}

func Forbidden(message string) *ektErrors.BizError {
	if message == "" {
		message = "forbidden"
	}
	return ektErrors.NewForbiddenError(message)
}

func NotFound(message string) *ektErrors.BizError {
	if message == "" {
		message = "not found"
	}
	return ektErrors.NewNotFoundError(message)
}

func Conflict(message string) *ektErrors.BizError {
	if message == "" {
		message = "conflict"
	}
	return ektErrors.NewConflictError(message)
}

func InternalError(message string) *ektErrors.BizError {
	if message == "" {
		message = "internal server error"
	}
	return ektErrors.NewBizError(CodeInternalError, message)
}

// New 创建自定义业务码错误（HTTPCode=0，走 StatusMapper）。
func New(code int, message string) *ektErrors.BizError {
	return ektErrors.NewBizError(code, message)
}

// Wrap 包装底层错误。
func Wrap(code int, message string, cause error) *ektErrors.BizError {
	return ektErrors.WrapBizError(code, message, cause)
}

// IsBizError 判断是否业务错误。
func IsBizError(err error) bool {
	_, ok := ektErrors.AsBizError(err)
	return ok
}

// GetErrorCode 取业务码；非 BizError 返回 500。
func GetErrorCode(err error) int {
	if biz, ok := ektErrors.AsBizError(err); ok {
		return biz.BizCode
	}
	return CodeInternalError
}

// GetMessage 兼容旧调用点的文案查询（简单表）。
func GetMessage(code int) string {
	switch code {
	case CodeSuccess:
		return "success"
	case CodeBadRequest:
		return "bad request"
	case CodeUnauthorized:
		return "unauthorized"
	case CodeForbidden:
		return "forbidden"
	case CodeNotFound:
		return "not found"
	case CodeConflict:
		return "conflict"
	case CodeInternalError:
		return "internal server error"
	case CodeServiceUnavailable:
		return "service unavailable"
	case CodeTooManyRequests:
		return "too many requests"
	default:
		return "unknown error"
	}
}
