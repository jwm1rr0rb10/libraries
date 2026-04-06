package psql

import "fmt"

// ErrCommit wraps a transaction commit error with additional context.
func ErrCommit(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("commit transaction: %w", err)
}

// ErrRollback wraps a transaction rollback error with additional context.
func ErrRollback(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("rollback transaction: %w", err)
}

// ErrCreateTx wraps a transaction creation error with additional context.
func ErrCreateTx(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("create transaction: %w", err)
}

// ErrCreateQuery wraps an SQL query creation/build error with additional context.
func ErrCreateQuery(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("build SQL query: %w", err)
}

// ErrScan wraps a row scanning error with additional context.
func ErrScan(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("scan row: %w", err)
}

// ErrDoQuery wraps a query execution error with additional context.
func ErrDoQuery(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("execute query: %w", err)
}

// ErrTimeout wraps database operation timeout errors.
func ErrTimeout(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("db operation timeout: %w", err)
}

// ErrOverload wraps database overload errors (e.g. too many connections).
func ErrOverload(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("db overload: %w", err)
}
