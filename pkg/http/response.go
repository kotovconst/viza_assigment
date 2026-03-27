package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type ResponseBuilder struct {
	ctx *gin.Context
}

func NewResponseBuilder(c *gin.Context) *ResponseBuilder {
	return &ResponseBuilder{ctx: c}
}
func (r *ResponseBuilder) Success(data interface{}) {
	r.ctx.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

func (r *ResponseBuilder) Created(data interface{}) {
	r.ctx.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    data,
	})
}

func (r *ResponseBuilder) BadRequest(code, message string) {
	r.ctx.JSON(http.StatusBadRequest, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

func (r *ResponseBuilder) NotFound(code, message string) {
	r.ctx.JSON(http.StatusNotFound, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

func (r *ResponseBuilder) Conflict(code, message string) {
	r.ctx.JSON(http.StatusConflict, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

func (r *ResponseBuilder) InternalServerError(code, message string) {
	r.ctx.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

func (r *ResponseBuilder) Error(statusCode int, code, message string) {
	r.ctx.JSON(statusCode, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

func SendSuccess(c *gin.Context, data interface{}) {
	NewResponseBuilder(c).Success(data)
}

func SendCreated(c *gin.Context, data interface{}) {
	NewResponseBuilder(c).Created(data)
}

func SendError(c *gin.Context, statusCode int, code, message string) {
	NewResponseBuilder(c).Error(statusCode, code, message)
}
func SendBadRequest(c *gin.Context, code, message string) {
	NewResponseBuilder(c).BadRequest(code, message)
}

func SendNotFound(c *gin.Context, code, message string) {
	NewResponseBuilder(c).NotFound(code, message)
}
func SendConflict(c *gin.Context, code, message string) {
	NewResponseBuilder(c).Conflict(code, message)
}

func SendInternalServerError(c *gin.Context, code, message string) {
	NewResponseBuilder(c).InternalServerError(code, message)
}
