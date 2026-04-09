package jwt

import (
	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
)

var ErrBadToken = errors.New("malformed token")
