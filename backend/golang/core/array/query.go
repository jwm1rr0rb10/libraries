package array

import "slices"

// Contains checks if an element is present in a slice.
// Works with any comparable type.
func Contains[T comparable](s []T, e T) bool {
	return slices.Contains(s, e)
}

// IndexOf returns the first index of a value in a slice, or -1 if not found.
func IndexOf[T comparable](s []T, value T) int {
	return slices.Index(s, value)
}

// Find returns the first element that satisfies the predicate and true.
// If no element is found, returns the zero value and false.
func Find[T any](s []T, match func(T) bool) (T, bool) {
	for _, v := range s {
		if match(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// AreIdentical reports whether two slices contain exactly the same elements
// with identical counts (multiset equality).
func AreIdentical[T comparable](x, y []T) bool {
	if len(x) != len(y) {
		return false
	}
	counts := make(map[T]int, len(x))
	for _, v := range x {
		counts[v]++
	}
	for _, v := range y {
		if counts[v] == 0 {
			return false
		}
		counts[v]--
	}
	return true
}

// DistinctCount returns a map of unique elements to their frequencies.
func DistinctCount[T comparable](s []T) map[T]int {
	counts := make(map[T]int, len(s))
	for _, v := range s {
		counts[v]++
	}
	return counts
}

// Every reports whether all elements satisfy the predicate.
func Every[T any](s []T, test func(T) bool) bool {
	for _, v := range s {
		if !test(v) {
			return false
		}
	}
	return true
}

// Some reports whether at least one element satisfies the predicate.
func Some[T any](s []T, test func(T) bool) bool {
	for _, v := range s {
		if test(v) {
			return true
		}
	}
	return false
}
