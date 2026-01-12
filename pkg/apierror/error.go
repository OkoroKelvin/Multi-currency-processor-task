package apierror

import (
	"encoding/json"
	"net/http"
)

type Error struct {
	Code       string            `json:"code"`
	Message    string            `json:"message"`
	Details    map[string]string `json:"details,omitempty"`
	StatusCode int               `json:"-"`
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) ToJSON() []byte {
	data, _ := json.Marshal(e)
	return data
}

const (
	CodeBadRequest          = "BAD_REQUEST"
	CodeUnauthorized        = "UNAUTHORIZED"
	CodeForbidden           = "FORBIDDEN"
	CodeNotFound            = "NOT_FOUND"
	CodeConflict            = "CONFLICT"
	CodeUnprocessableEntity = "UNPROCESSABLE_ENTITY"
	CodeInternalError       = "INTERNAL_ERROR"
	CodeInsufficientFunds   = "INSUFFICIENT_FUNDS"
	CodeInvalidCurrency     = "INVALID_CURRENCY"
	CodeAccountNotActive    = "ACCOUNT_NOT_ACTIVE"
	CodeIdempotencyConflict = "IDEMPOTENCY_CONFLICT"
	CodeRateLimited         = "RATE_LIMITED"
)

func BadRequest(message string) *Error {
	return &Error{
		Code:       CodeBadRequest,
		Message:    message,
		StatusCode: http.StatusBadRequest,
	}
}

func BadRequestWithDetails(message string, details map[string]string) *Error {
	return &Error{
		Code:       CodeBadRequest,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusBadRequest,
	}
}

func NotFound(message string) *Error {
	return &Error{
		Code:       CodeNotFound,
		Message:    message,
		StatusCode: http.StatusNotFound,
	}
}

func Conflict(message string) *Error {
	return &Error{
		Code:       CodeConflict,
		Message:    message,
		StatusCode: http.StatusConflict,
	}
}

func UnprocessableEntity(message string) *Error {
	return &Error{
		Code:       CodeUnprocessableEntity,
		Message:    message,
		StatusCode: http.StatusUnprocessableEntity,
	}
}

func InternalError(message string) *Error {
	return &Error{
		Code:       CodeInternalError,
		Message:    message,
		StatusCode: http.StatusInternalServerError,
	}
}

func InsufficientFunds(message string) *Error {
	return &Error{
		Code:       CodeInsufficientFunds,
		Message:    message,
		StatusCode: http.StatusUnprocessableEntity,
	}
}

func InvalidCurrency(message string) *Error {
	return &Error{
		Code:       CodeInvalidCurrency,
		Message:    message,
		StatusCode: http.StatusBadRequest,
	}
}

func AccountNotActive(message string) *Error {
	return &Error{
		Code:       CodeAccountNotActive,
		Message:    message,
		StatusCode: http.StatusUnprocessableEntity,
	}
}

func IdempotencyConflict(message string) *Error {
	return &Error{
		Code:       CodeIdempotencyConflict,
		Message:    message,
		StatusCode: http.StatusConflict,
	}
}

func FromError(err error) *Error {
	if apiErr, ok := err.(*Error); ok {
		return apiErr
	}
	return InternalError(err.Error())
}
