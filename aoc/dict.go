package aoc

import "slices"

// Dict is a set of keys with one value each. A Dict made from a failed [Seq]
// keeps its error, and the Seq that [Dict.KeysSortedBy] returns fails with it.
// Make a Dict with [Seq.GroupBy].
type Dict[K comparable, V any] struct {
	// keys holds each key once, in the order in which the Seq first gave them.
	keys   []K
	values map[K]V
	err    error
}

// MapValues returns d with f applied to each value.
func (d Dict[K, V]) MapValues[W any](f func(V) W) Dict[K, W] {
	if d.err != nil {
		return Dict[K, W]{err: d.err}
	}

	values := make(map[K]W, len(d.values))
	for k, v := range d.values {
		values[k] = f(v)
	}
	return Dict[K, W]{keys: d.keys, values: values}
}

// KeysSortedBy returns the keys of d, in the order that compare gives their
// values. Keys with equal values keep the order in which the Seq first gave
// them.
func (d Dict[K, V]) KeysSortedBy(compare func(a, b V) int) Seq[K] {
	return Seq[K]{
		unit: "key",
		items: func(yield func(K, error) bool) {
			if d.err != nil {
				var zero K
				yield(zero, d.err)
				return
			}

			keys := slices.Clone(d.keys)
			slices.SortStableFunc(keys, func(a, b K) int {
				return compare(d.values[a], d.values[b])
			})
			for _, k := range keys {
				if !yield(k, nil) {
					return
				}
			}
		},
	}
}
