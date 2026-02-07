package psql

import "fmt"

// ErrCommit wraps a transaction commit error with context.
func ErrCommit(err error) error {
	return fmt.Errorf("commit transaction: %w", err)
}

// ErrRollback wraps a transaction rollback error with context.
func ErrRollback(err error) error {
	return fmt.Errorf("rollback transaction: %w", err)
}

// ErrCreateTx wraps a transaction creation error with context.
func ErrCreateTx(err error) error {
	return fmt.Errorf("create transaction: %w", err)
}

// ErrCreateQuery wraps an SQL query creation error with context.
func ErrCreateQuery(err error) error {
	return fmt.Errorf("build SQL query: %w", err)
}

// ErrScan wraps a row scanning error with context.
func ErrScan(err error) error {
	return fmt.Errorf("scan row: %w", err)
}

// ErrDoQuery wraps a query execution error with context.
func ErrDoQuery(err error) error {
	return fmt.Errorf("execute query: %w", err)
}

// ErrTimeout wraps database operation timeout errors.
func ErrTimeout(err error) error {
	return fmt.Errorf("db operation timeout: %w", err)
}

// ErrOverload wraps database overload errors.
func ErrOverload(err error) error {
	return fmt.Errorf("db overload: %w", err)
}
