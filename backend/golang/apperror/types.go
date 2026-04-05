package apperror

import (
	"fmt"
	"net/http"
)

// Type classifies the category of error and maps to appropriate gRPC and HTTP status codes.
type Type uint16

// String returns a human-readable name for the error type (useful for logging).
func (t Type) String() string {
	switch t {
	case errInternalSystemCode:
		return "InternalSystem"
	case errBadRequestCode:
		return "BadRequest"
	case errValidationCode:
		return "Validation"
	case errNotFoundCode:
		return "NotFound"
	case errUnauthorizedCode:
		return "Unauthorized"
	case errForbiddenCode:
		return "Forbidden"
	case errConditionFailedCode:
		return "ConditionFailed"
	default:
		return fmt.Sprintf("UnknownType(%d)", t)
	}
}

// HTTPStatus returns the corresponding HTTP status code for this error type.
func (t Type) HTTPStatus() int {
	switch t {
	case errInternalSystemCode:
		return http.StatusInternalServerError
	case errBadRequestCode, errValidationCode:
		return http.StatusBadRequest
	case errNotFoundCode:
		return http.StatusNotFound
	case errUnauthorizedCode:
		return http.StatusUnauthorized
	case errForbiddenCode:
		return http.StatusForbidden
	case errConditionFailedCode:
		return http.StatusPreconditionFailed
	default:
		return http.StatusInternalServerError
	}
}

func (t Type) Uint32() uint32 {
	return uint32(t)
}

const (
	errInternalSystemCode Type = iota
	errBadRequestCode
	errValidationCode
	errNotFoundCode
	errUnauthorizedCode
	errForbiddenCode
	errConditionFailedCode
)
