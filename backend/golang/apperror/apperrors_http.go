package apperror

import "errors"

// httperror is the interface used by FromError.
type httperror interface {
	HTTPError() *AppError
}

// FromError extracts *AppError from any error (direct or wrapped).
func FromError(err error) (*AppError, bool) {
	if err == nil {
		return nil, false
	}

	if gs, ok := err.(httperror); ok {
		if httpErr := gs.HTTPError(); httpErr != nil {
			return httpErr, true
		}
	}

	var gs httperror
	if errors.As(err, &gs) {
		if httpErr := gs.HTTPError(); httpErr != nil {
			return httpErr, true
		}
	}

	return nil, false
}

// HTTPError returns a copy of the AppError (implements httperror interface).
func (e *AppError) HTTPError() *AppError {
	if e == nil {
		return nil
	}

	return newAppError(
		e.Type,
		e.SystemCode,
		WithCode(e.Code),
		WithMessage(e.Message),
		WithDomain(e.Domain),
		WithErr(e.Err),
		WithFields(e.Fields),
		WithTraceID(e.TraceID),
	)
}

// HTTPStatus returns the HTTP status code for this error.
func (e *AppError) HTTPStatus() int {
	return e.Type.HTTPStatus()
}
