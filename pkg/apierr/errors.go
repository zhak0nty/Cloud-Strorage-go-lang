package apierr

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type APIError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func (e *APIError) Error() string { return e.Message }

var (
	ErrUnauthorized    = &APIError{Code: http.StatusUnauthorized, Message: "unauthorized"}
	ErrForbidden       = &APIError{Code: http.StatusForbidden, Message: "forbidden"}
	ErrNotFound        = &APIError{Code: http.StatusNotFound, Message: "resource not found"}
	ErrConflict        = &APIError{Code: http.StatusConflict, Message: "resource already exists"}
	ErrBadRequest      = &APIError{Code: http.StatusBadRequest, Message: "bad request"}
	ErrInternal        = &APIError{Code: http.StatusInternalServerError, Message: "internal server error"}
	ErrStorageQuota    = &APIError{Code: http.StatusForbidden, Message: "storage quota exceeded"}
	ErrTokenExpired    = &APIError{Code: http.StatusUnauthorized, Message: "token expired"}
	ErrTokenInvalid    = &APIError{Code: http.StatusUnauthorized, Message: "token invalid"}
)

func New(code int, message, detail string) *APIError {
	return &APIError{Code: code, Message: message, Detail: detail}
}

func Respond(c *fiber.Ctx, err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return c.Status(apiErr.Code).JSON(apiErr)
	}
	return c.Status(http.StatusInternalServerError).JSON(ErrInternal)
}
