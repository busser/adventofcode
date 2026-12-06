package aoc

import "cmp"

// The functions in this file are arguments for the steps of a [Seq] or a
// [Dict].

// Self returns v. Use it as the key of [Seq.GroupBy] to group equal items.
func Self[T any](v T) T {
	return v
}

// Len returns the length of s.
func Len[T any](s []T) int {
	return len(s)
}

// Descending compares a and b as [cmp.Compare] does, with the result reversed.
// A sort with Descending puts the largest value first.
func Descending[T cmp.Ordered](a, b T) int {
	return cmp.Compare(b, a)
}
