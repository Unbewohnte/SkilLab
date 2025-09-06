package domain

import "errors"

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewErrorResponse(code int, message string) ErrorResponse {
	return ErrorResponse{
		Code:    code,
		Message: message,
	}
}

var (
	ErrInvalidVerificationToken = errors.New("invalid verification token")
	ErrVerificationTokenExpired = errors.New("verification token has expired")
	ErrUserAlreadyVerified      = errors.New("user is already verified")
	ErrUserNotVerified          = errors.New("user is not verified")
	ErrUserAlreadyExists        = errors.New("user already exists")
)
