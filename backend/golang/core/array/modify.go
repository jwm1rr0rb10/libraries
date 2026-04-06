package array

import (
	"slices"

	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"
)

// RemoveByValue removes the first occurrence of a value from a slice.
func RemoveByValue[T comparable](s []T, value T) []T {
	for i, v := range s {
		if v == value {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}

// RemoveByIndex removes an element at the specified index.
func RemoveByIndex[T any](s []T, index int) ([]T, error) {
	if index < 0 || index >= len(s) {
		return nil, errors.New("array: index out of bounds")
	}
	return slices.Delete(slices.Clone(s), index, index+1), nil
}

// Take returns the first n elements of the slice.
func Take[T any](s []T, n int) ([]T, error) {
	if n < 0 {
		return nil, errors.New("array: take count must be non-negative")
	}
	if n >= len(s) {
		return slices.Clone(s), nil
	}
	return slices.Clone(s[:n]), nil
}

// Drop returns a new slice with the first n elements removed.
func Drop[T any](s []T, n int) []T {
	if n <= 0 {
		return slices.Clone(s)
	}
	if n >= len(s) {
		return []T{}
	}
	return slices.Clone(s[n:])
}

// DropRight returns a new slice with the last n elements removed.
func DropRight[T any](s []T, n int) []T {
	if n <= 0 {
		return slices.Clone(s)
	}
	if n >= len(s) {
		return []T{}
	}
	return slices.Clone(s[:len(s)-n])
}

// DropWhile removes elements from the beginning while the predicate returns true.
func DropWhile[T any](s []T, drop func(T) bool) []T {
	for i, v := range s {
		if !drop(v) {
			return slices.Clone(s[i:])
		}
	}
	return []T{}
}

// TakeWhile returns elements from the start of the slice while the predicate returns true.
func TakeWhile[T any](s []T, keep func(T) bool) []T {
	for i, v := range s {
		if !keep(v) {
			return slices.Clone(s[:i])
		}
	}
	return slices.Clone(s)
}

// Fill returns a new slice where elements in range [start, end) are replaced with value.
func Fill[T any](s []T, value T, start, end int) []T {
	if len(s) == 0 {
		return []T{}
	}
	result := slices.Clone(s)

	if start < 0 {
		start = 0
	}
	if end > len(result) || end < start {
		end = len(result)
	}

	for i := start; i < end; i++ {
		result[i] = value
	}
	return result
}
