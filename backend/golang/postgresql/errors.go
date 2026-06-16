package psql

import (
	"fmt"

	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
)

var (
	ErrNilConfig     = errors.New("postgresql config is nil")
	ErrEmptyDSN      = errors.New("postgresql dsn is empty")
	ErrInvalidConfig = errors.New("postgresql config is invalid")
)

func ErrCommit(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("commit transaction: %w", err)
}

func ErrRollback(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("rollback transaction: %w", err)
}

func ErrCreateTx(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("create transaction: %w", err)
}

func ErrCreateQuery(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("build SQL query: %w", err)
}

func ErrScan(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("scan row: %w", err)
}

func ErrDoQuery(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("execute query: %w", err)
}

func ErrTimeout(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("db operation timeout: %w", err)
}

func ErrOverload(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("db overload: %w", err)
}
