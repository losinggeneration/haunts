package algorithm

import "slices"

// Choose filters *s in place, keeping, in order, the elements for which keep
// returns true.
func Choose[T any](s *[]T, keep func(T) bool) {
	*s = slices.DeleteFunc(*s, func(v T) bool { return !keep(v) })
}

// Map sets *out to f applied to each element of in, reusing *out's storage.
func Map[T, U any](in []T, out *[]U, f func(T) U) {
	*out = (*out)[:0]
	for _, v := range in {
		*out = append(*out, f(v))
	}
}
