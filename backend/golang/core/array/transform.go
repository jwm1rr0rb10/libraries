package array

// Map applies the transform function to each element and returns a new slice.
func Map[T, U any](s []T, transform func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = transform(v)
	}
	return result
}

// Filter returns a new slice containing only the elements that satisfy the predicate.
func Filter[T any](s []T, keep func(T) bool) []T {
	result := make([]T, 0, len(s))
	for _, v := range s {
		if keep(v) {
			result = append(result, v)
		}
	}
	return result
}

// Uniq removes duplicate elements while preserving the original order.
func Uniq[T comparable](s []T) []T {
	seen := make(map[T]struct{}, len(s))
	result := make([]T, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// Compact removes all zero values from the slice.
func Compact[T comparable](s []T) []T {
	result := make([]T, 0, len(s))
	var zero T
	for _, v := range s {
		if v != zero {
			result = append(result, v)
		}
	}
	return result
}

// CompactBy returns a new slice with all elements removed where the predicate returns true.
func CompactBy[T any](s []T, remove func(T) bool) []T {
	result := make([]T, 0, len(s))
	for _, v := range s {
		if !remove(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce applies the reducer function cumulatively to the slice.
func Reduce[T, U any](s []T, reducer func(U, T) U, initial U) U {
	result := initial
	for _, v := range s {
		result = reducer(result, v)
	}
	return result
}
