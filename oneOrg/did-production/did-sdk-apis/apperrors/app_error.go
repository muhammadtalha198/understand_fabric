package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

type ErrorType string
type ErrorFrom string

const (
	ErrorTypeChaincode  ErrorType = "chaincodeError"
	ErrorTypeSDK        ErrorType = "sdkError"
	ErrorTypeEndpoint   ErrorType = "endpointError"
	ErrorTypeValidation ErrorType = "validationError"
	ErrorTypeUnknown    ErrorType = "unknownError"
)

const (
	ErrorFromChaincode ErrorFrom = "chaincode"
	ErrorFromSDK       ErrorFrom = "sdk"
	ErrorFromEndpoint  ErrorFrom = "endpoint"
	ErrorFromService   ErrorFrom = "service"
	ErrorFromUnknown   ErrorFrom = "unknown"
)

type AppError struct {
	Type    ErrorType
	From    ErrorFrom
	Status  int
	Message string
	Cause   error
}

// inferFromByType provides a default error source when callers use New/Wrap
// without explicitly specifying From. This keeps legacy call sites working
// while preserving a predictable Type->From mapping.
func inferFromByType(errorType ErrorType) ErrorFrom {
	switch errorType {
	case ErrorTypeChaincode:
		return ErrorFromChaincode
	case ErrorTypeSDK:
		return ErrorFromSDK
	case ErrorTypeEndpoint:
		return ErrorFromEndpoint
	case ErrorTypeValidation:
		return ErrorFromEndpoint
	default:
		return ErrorFromUnknown
	}
}

// Error implements the error interface for AppError.
// It prefers the explicit Message, then falls back to Cause.Error(),
// and finally returns a safe generic string for nil/empty cases.
func (e *AppError) Error() string {
	if e == nil {
		return "unknown error"
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return "unknown error"
}

// Unwrap returns the underlying Cause to support errors.Is / errors.As.
// This allows callers to inspect the original wrapped error chain.
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// New creates an AppError with inferred From based on ErrorType.
// Use this for fresh errors when there is no underlying cause to wrap.
func New(errorType ErrorType, status int, message string) *AppError {
	return NewFrom(errorType, inferFromByType(errorType), status, message)
}

// NewFrom creates an AppError with an explicit source (From).
// If status is 0 it defaults to 500, and if from is empty it is inferred.
func NewFrom(errorType ErrorType, from ErrorFrom, status int, message string) *AppError {
	if status == 0 {
		status = http.StatusInternalServerError
	}
	if from == "" {
		from = inferFromByType(errorType)
	}
	return &AppError{
		Type:    errorType,
		From:    from,
		Status:  status,
		Message: message,
	}
}

// Wrap creates an AppError around an existing cause with inferred From.
// If message is empty, it uses cause.Error() for a useful default message.
func Wrap(errorType ErrorType, status int, message string, cause error) *AppError {
	return WrapFrom(errorType, inferFromByType(errorType), status, message, cause)
}

// WrapFrom creates an AppError around an existing cause with explicit From.
// It preserves the underlying cause for debugging while exposing typed metadata.
func WrapFrom(errorType ErrorType, from ErrorFrom, status int, message string, cause error) *AppError {
	if status == 0 {
		status = http.StatusInternalServerError
	}
	if from == "" {
		from = inferFromByType(errorType)
	}
	if message == "" && cause != nil {
		message = cause.Error()
	}
	return &AppError{
		Type:    errorType,
		From:    from,
		Status:  status,
		Message: message,
		Cause:   cause,
	}
}

// As attempts to extract an AppError from any error chain.
// It returns (appError, true) when found, otherwise (nil, false).
func As(err error) (*AppError, bool) {
	if err == nil {
		return nil, false
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

// DefaultFrom normalizes any error into AppError.
// Existing AppError instances are returned unchanged; all others become
// a generic sdkError/500 with from=unknown and the original error as Cause.
func DefaultFrom(err error) *AppError {
	if appErr, ok := As(err); ok {
		return appErr
	}
	return &AppError{
		Type:    ErrorTypeUnknown,
		From:    ErrorFromUnknown,
		Status:  http.StatusInternalServerError,
		Message: fmt.Sprintf("%v", err),
		Cause:   err,
	}
}
