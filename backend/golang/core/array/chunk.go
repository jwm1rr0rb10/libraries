package array

import "github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"

// Chunk splits a slice into chunks of the specified size.
func Chunk[T any](s []T, size int) [][]T {
	if size <= 0 || len(s) == 0 {
		return [][]T{}
	}
	result := make([][]T, 0, (len(s)+size-1)/size)
	for i := 0; i < len(s); i += size {
		end := i + size
		if end > len(s) {
			end = len(s)
		}
		result = append(result, s[i:end])
	}
	return result
}

// Split divides a slice into chunks of the given size (alias to Chunk).
func Split[T any](s []T, size int) ([][]T, error) {
	if size <= 0 {
		return nil, errors.New("array: split size must be positive")
	}
	return Chunk(s, size), nil
}

// Window returns all overlapping sub-slices of the given size (sliding window).
func Window[T any](s []T, size int) [][]T {
	if size <= 0 || len(s) == 0 || size > len(s) {
		return [][]T{}
	}
	result := make([][]T, len(s)-size+1)
	for i := 0; i <= len(s)-size; i++ {
		result[i] = s[i : i+size]
	}
	return result
}
