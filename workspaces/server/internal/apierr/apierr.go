package apierr

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type Code string

const (
	CodeBadRequest  Code = "bad_request"
	CodeUnauthorized Code = "unauthorized"
	CodeForbidden   Code = "forbidden"
	CodeNotFound    Code = "not_found"
	CodeConflict    Code = "conflict"
	CodeRateLimited Code = "rate_limited"
	CodeValidation  Code = "validation_error"
	CodeInternal    Code = "internal_error"
)

type Error struct {
	HTTPStatus int    `json:"-"`
	Code       Code   `json:"code"`
	Message    string `json:"message"`
	Internal   error  `json:"-"`
}

func (e *Error) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Internal)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Internal }

func BadRequest(msg string) *Error {
	return &Error{HTTPStatus: http.StatusBadRequest, Code: CodeBadRequest, Message: msg}
}

func Unauthorized(msg string) *Error {
	return &Error{HTTPStatus: http.StatusUnauthorized, Code: CodeUnauthorized, Message: msg}
}

func Forbidden(msg string) *Error {
	return &Error{HTTPStatus: http.StatusForbidden, Code: CodeForbidden, Message: msg}
}

func NotFound(msg string) *Error {
	return &Error{HTTPStatus: http.StatusNotFound, Code: CodeNotFound, Message: msg}
}

func Conflict(msg string) *Error {
	return &Error{HTTPStatus: http.StatusConflict, Code: CodeConflict, Message: msg}
}

func RateLimited() *Error {
	return &Error{HTTPStatus: http.StatusTooManyRequests, Code: CodeRateLimited, Message: "too many requests"}
}

func Validation(msg string) *Error {
	return &Error{HTTPStatus: http.StatusUnprocessableEntity, Code: CodeValidation, Message: msg}
}

func Internal(internal error) *Error {
	return &Error{HTTPStatus: http.StatusInternalServerError, Code: CodeInternal, Message: "internal server error", Internal: internal}
}

func Respond(c *fiber.Ctx, err error) error {
	apiErr, ok := err.(*Error)
	if !ok {
		apiErr = Internal(err)
	}
	if apiErr.Internal != nil {
		log.Printf("ERROR [%s %s]: %v", c.Method(), c.Path(), apiErr.Internal)
	}
	return c.Status(apiErr.HTTPStatus).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    apiErr.Code,
			"message": apiErr.Message,
		},
	})
}
