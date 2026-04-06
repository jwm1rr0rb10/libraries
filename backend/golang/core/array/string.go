package array

import (
	"fmt"
	"strings"
)

// Join concatenates slice elements into a string with a separator.
func Join[T any](s []T, sep string) string {
	if len(s) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s) * 8)

	for i, v := range s {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(fmt.Sprintf("%v", v))
	}
	return b.String()
}

// JoinString concatenates elements by calling their String() method.
func JoinString[T fmt.Stringer](s []T, sep string) string {
	if len(s) == 0 {
		return ""
	}
	strs := make([]string, len(s))
	for i, v := range s {
		strs[i] = v.String()
	}
	return strings.Join(strs, sep)
}
