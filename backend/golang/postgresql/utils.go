package psql

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgerrcode"
)

var stringBuilderPool = sync.Pool{
	New: func() interface{} {
		return &strings.Builder{}
	},
}

// PrettySQL optimizes query formatting for highload scenarios by collapsing
// whitespace and removing newlines/tabs. Useful for logging and debugging.
func PrettySQL(q string) string {
	b := stringBuilderPool.Get().(*strings.Builder)
	defer func() {
		b.Reset()
		stringBuilderPool.Put(b)
	}()

	lastSpace := false
	for _, r := range q {
		if r == '\n' || r == '\t' {
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
			continue
		}
		if r == ' ' {
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	return b.String()
}

// IsErrUniqueViolation checks if the error is a PostgreSQL unique violation error.
func IsErrUniqueViolation(err error) (*PgError, bool) {
	if pgErr, ok := errors.AsType[*PgError](err); ok && pgErr.Code == pgerrcode.UniqueViolation {
		return pgErr, true
	}
	return nil, false
}

// ParsePgError extracts and formats details from a PostgreSQL error if possible.
// Returns the original error unchanged if it's not a *PgError.
func ParsePgError(err error) error {
	var pgErr *PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	return fmt.Errorf(
		"postgres error: code=%s message=%q detail=%q where=%q",
		pgErr.Code,
		pgErr.Message,
		pgErr.Detail,
		pgErr.Where,
	)
}
