// Package array provides utilities for manipulating and inspecting slices,
// with a focus on data processing and transformation.
//
// All functions (except those explicitly noted) do NOT modify the original slice.
package array

// Pair represents a pair of values of different types.
type Pair[T, U any] struct {
	First  T
	Second U
}
