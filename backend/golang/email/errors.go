package email

import "errors"

var (
	ErrEmptySubject   = errors.New("email: subject is required")
	ErrEmptyFrom      = errors.New("email: from address is required")
	ErrNoRecipients   = errors.New("email: at least one recipient is required")
	ErrEmptyBody      = errors.New("email: html or text body is required")
	ErrInvalidAddress = errors.New("email: invalid email address")
)
