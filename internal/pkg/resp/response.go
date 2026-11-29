// Package resp 统一 JSON 响应信封（模板自管）。
// 中间件栈已 DisableResponseWrap：本包是响应体唯一构造点。
// 错误路径优先 mw.Fail；需要自定义 code/message 时用本包。
package resp

import (
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	ektErrors "github.com/oekit/pkg/errors"
	apperrors "{{.module_name}}/internal/pkg/errors"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageData struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func Success(c *app.RequestContext, data interface{}) {
	c.JSON(consts.StatusOK, Response{
		Code:    apperrors.CodeSuccess,
		Message: apperrors.GetMessage(apperrors.CodeSuccess),
		Data:    data,
	})
}

func SuccessWithMessage(c *app.RequestContext, message string, data interface{}) {
	c.JSON(consts.StatusOK, Response{
		Code:    apperrors.CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// failBiz 输出 BizError：HTTP 状态取 HTTPCode（0 则按 BizCode 常识回退）。
func failBiz(c *app.RequestContext, err *ektErrors.BizError) {
	status := err.HTTPCode
	if status == 0 {
		status = httpFromBiz(err.BizCode)
	}
	c.JSON(status, Response{
		Code:    err.BizCode,
		Message: err.Message,
	})
}

func httpFromBiz(code int) int {
	switch {
	case code >= 400 && code < 600:
		return code
	case code == apperrors.CodeUnauthorized:
		return consts.StatusUnauthorized
	case code == apperrors.CodeNotFound:
		return consts.StatusNotFound
	case code == apperrors.CodeBadRequest:
		return consts.StatusBadRequest
	default:
		return consts.StatusInternalServerError
	}
}

func Error(c *app.RequestContext, code int) {
	failBiz(c, apperrors.New(code, apperrors.GetMessage(code)))
}

func ErrorWithMessage(c *app.RequestContext, code int, message string) {
	failBiz(c, apperrors.New(code, message))
}

func ErrorWithData(c *app.RequestContext, code int, message string, data interface{}) {
	status := httpFromBiz(code)
	if code == apperrors.CodeUnauthorized {
		status = consts.StatusUnauthorized
	}
	c.JSON(status, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func Page(c *app.RequestContext, list interface{}, total int64, page, pageSize int) {
	Success(c, PageData{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func BadRequest(c *app.RequestContext, message string) {
	failBiz(c, apperrors.BadRequest(message))
}

func Unauthorized(c *app.RequestContext, message string) {
	failBiz(c, apperrors.Unauthorized(message))
}

func NotFound(c *app.RequestContext, message string) {
	failBiz(c, apperrors.NotFound(message))
}

func InternalError(c *app.RequestContext, message string) {
	failBiz(c, apperrors.InternalError(message))
}
