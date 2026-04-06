package array

import "reflect"

// Flatten flattens a slice of slices into a single flat slice (one level only).
func Flatten[T any](s [][]T) []T {
	if len(s) == 0 {
		return []T{}
	}

	totalLen := 0
	for _, sub := range s {
		totalLen += len(sub)
	}

	result := make([]T, 0, totalLen)
	for _, sub := range s {
		result = append(result, sub...)
	}
	return result
}

// FlattenDeep recursively flattens a nested slice of any depth into a single flat slice.
func FlattenDeep(input any) []any {
	if input == nil {
		return []any{}
	}
	result := make([]any, 0, 32)
	flattenDeepRecursive(reflect.ValueOf(input), &result)
	return result
}

func flattenDeepRecursive(v reflect.Value, result *[]any) {
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		for i := 0; i < v.Len(); i++ {
			flattenDeepRecursive(v.Index(i), result)
		}
	} else {
		*result = append(*result, v.Interface())
	}
}
