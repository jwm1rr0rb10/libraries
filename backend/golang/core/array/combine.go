package array

// Concat combines multiple slices into one new slice.
func Concat[T any](slices ...[]T) []T {
	totalLen := 0
	for _, s := range slices {
		totalLen += len(s)
	}
	result := make([]T, 0, totalLen)
	for _, s := range slices {
		result = append(result, s...)
	}
	return result
}

// Interleave interleaves elements from multiple slices in round-robin order.
func Interleave[T any](slices ...[]T) []T {
	if len(slices) == 0 {
		return []T{}
	}

	maxLen := 0
	for _, s := range slices {
		if len(s) > maxLen {
			maxLen = len(s)
		}
	}
	if maxLen == 0 {
		return []T{}
	}

	result := make([]T, 0, maxLen*len(slices))
	for i := 0; i < maxLen; i++ {
		for _, s := range slices {
			if i < len(s) {
				result = append(result, s[i])
			}
		}
	}
	return result
}

// Zip combines two slices into a slice of Pairs.
func Zip[T, U any](s1 []T, s2 []U) []Pair[T, U] {
	minLen := min(len(s1), len(s2))
	result := make([]Pair[T, U], minLen)
	for i := 0; i < minLen; i++ {
		result[i] = Pair[T, U]{First: s1[i], Second: s2[i]}
	}
	return result
}

// ZipWith applies the function fn to each pair of elements from s1 and s2.
func ZipWith[T, U, V any](s1 []T, s2 []U, fn func(T, U) V) []V {
	minLen := min(len(s1), len(s2))
	if minLen == 0 {
		return []V{}
	}
	result := make([]V, minLen)
	for i := 0; i < minLen; i++ {
		result[i] = fn(s1[i], s2[i])
	}
	return result
}

// ZipWithIndex pairs each element with its index.
func ZipWithIndex[T any](s []T) []Pair[int, T] {
	if len(s) == 0 {
		return []Pair[int, T]{}
	}
	result := make([]Pair[int, T], len(s))
	for i, v := range s {
		result[i] = Pair[int, T]{First: i, Second: v}
	}
	return result
}

// GroupBy groups elements by the key returned by keyFunc.
func GroupBy[T any, K comparable](s []T, keyFunc func(T) K) map[K][]T {
	result := make(map[K][]T, len(s))
	for _, v := range s {
		key := keyFunc(v)
		result[key] = append(result[key], v)
	}
	return result
}

// Partition splits a slice into two: elements that pass the test and those that fail.
func Partition[T any](s []T, test func(T) bool) (pass, fail []T) {
	pass = make([]T, 0, len(s)/2)
	fail = make([]T, 0, len(s)/2)
	for _, v := range s {
		if test(v) {
			pass = append(pass, v)
		} else {
			fail = append(fail, v)
		}
	}
	return pass, fail
}

// PartitionBy groups consecutive elements that share the same key.
func PartitionBy[T any, K comparable](s []T, keyFunc func(T) K) [][]T {
	if len(s) == 0 {
		return [][]T{}
	}

	result := make([][]T, 0, 8)
	currentGroup := make([]T, 0, 8)
	currentKey := keyFunc(s[0])
	currentGroup = append(currentGroup, s[0])

	for i := 1; i < len(s); i++ {
		key := keyFunc(s[i])
		if key == currentKey {
			currentGroup = append(currentGroup, s[i])
		} else {
			result = append(result, currentGroup)
			currentGroup = []T{s[i]}
			currentKey = key
		}
	}
	result = append(result, currentGroup)
	return result
}
