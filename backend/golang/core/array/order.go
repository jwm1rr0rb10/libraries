package array

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"sort"

	"github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"
)

// Sort returns a new sorted slice using the provided less function.
func Sort[T any](s []T, less func(a, b T) bool) []T {
	result := slices.Clone(s)
	sort.Slice(result, func(i, j int) bool {
		return less(result[i], result[j])
	})
	return result
}

// Reverse returns a new slice with elements in reversed order.
func Reverse[T any](s []T) []T {
	result := slices.Clone(s)
	slices.Reverse(result)
	return result
}

// MinMax returns the minimum and maximum values in the slice.
func MinMax[T cmp.Ordered](s []T) (min, max T, err error) {
	if len(s) == 0 {
		return min, max, errors.New("array: cannot find min/max of empty slice")
	}
	min, max = s[0], s[0]
	for _, v := range s[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max, nil
}

// Shuffle returns a new slice with elements randomly reordered.
func Shuffle[T any](s []T) []T {
	result := slices.Clone(s)
	rand.Shuffle(len(result), func(i, j int) {
		result[i], result[j] = result[j], result[i]
	})
	return result
}

// Rotate returns a new slice cyclically rotated by k positions.
func Rotate[T any](s []T, k int) []T {
	if len(s) == 0 {
		return []T{}
	}
	n := len(s)
	k = ((k % n) + n) % n
	if k == 0 {
		return slices.Clone(s)
	}
	result := make([]T, n)
	copy(result, s[k:])
	copy(result[n-k:], s[:k])
	return result
}
