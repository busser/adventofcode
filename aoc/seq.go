package aoc

import (
	"fmt"
	"iter"
	"strings"
)

// Seq is a sequence of items, built as a pipeline of steps. A failed step
// stops the sequence, and [Seq.Collect] or [Seq.Fold] returns the error. Make a
// Seq with [Lines], [Sections], [Split], or [Fields].
type Seq[T any] struct {
	// unit names one item in errors, for example "line".
	unit string
	// items yields at most one error, as its last pair.
	items iter.Seq2[T, error]
}

// Lines returns the lines of s. It ignores the final newline.
func Lines(s string) Seq[string] {
	return newSeq("line", func(yield func(string) bool) {
		for line := range strings.Lines(s) {
			if !yield(strings.TrimSuffix(line, "\n")) {
				return
			}
		}
	})
}

// Sections returns the parts of s that blank lines separate. It ignores
// newlines at the end of s.
func Sections(s string) Seq[string] {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return newSeq("section", func(func(string) bool) {})
	}
	return newSeq("section", strings.SplitSeq(s, "\n\n"))
}

// Split returns the parts of s that sep separates. It ignores the final
// newline.
func Split(s, sep string) Seq[string] {
	return newSeq("item", strings.SplitSeq(strings.TrimSuffix(s, "\n"), sep))
}

// Fields returns the parts of s that whitespace separates.
func Fields(s string) Seq[string] {
	return newSeq("field", strings.FieldsSeq(s))
}

func newSeq(unit string, items iter.Seq[string]) Seq[string] {
	return Seq[string]{
		unit: unit,
		items: func(yield func(string, error) bool) {
			for item := range items {
				if !yield(item, nil) {
					return
				}
			}
		},
	}
}

// Map returns the sequence of f applied to each item of s.
func (s Seq[T]) Map[U any](f func(T) U) Seq[U] {
	return s.TryMap(func(item T) (U, error) {
		return f(item), nil
	})
}

// TryMap returns the sequence of f applied to each item of s. If f fails, the
// sequence stops there. Its error has the position of the item that failed, for
// example "line 12: ...".
func (s Seq[T]) TryMap[U any](f func(T) (U, error)) Seq[U] {
	return Seq[U]{
		unit: s.unit,
		items: func(yield func(U, error) bool) {
			position := 0
			for item, err := range s.items {
				position++
				if err != nil {
					var zero U
					yield(zero, err)
					return
				}

				mapped, err := f(item)
				if err != nil {
					var zero U
					yield(zero, fmt.Errorf("%s %d: %w", s.unit, position, err))
					return
				}
				if !yield(mapped, nil) {
					return
				}
			}
		},
	}
}

// Take returns the first n items of s. If s has fewer than n items, the
// sequence fails after the last one. Take does not run the steps of s on the
// items after the first n.
func (s Seq[T]) Take(n int) Seq[T] {
	return Seq[T]{
		unit: s.unit,
		items: func(yield func(T, error) bool) {
			if n <= 0 {
				return
			}

			taken := 0
			for item, err := range s.items {
				if err != nil {
					yield(item, err)
					return
				}
				taken++
				if !yield(item, nil) || taken == n {
					return
				}
			}

			var zero T
			yield(zero, fmt.Errorf("got %d %ss, want %d", taken, s.unit, n))
		},
	}
}

// GroupBy returns the items of s, grouped by the key that f gives each one.
// The items of a group keep their order in s.
func (s Seq[T]) GroupBy[K comparable](key func(T) K) Dict[K, []T] {
	groups := Dict[K, []T]{values: make(map[K][]T)}
	for item, err := range s.items {
		if err != nil {
			return Dict[K, []T]{err: err}
		}

		k := key(item)
		if _, seen := groups.values[k]; !seen {
			groups.keys = append(groups.keys, k)
		}
		groups.values[k] = append(groups.values[k], item)
	}
	return groups
}

// Collect returns the items of s. If a step failed, Collect returns its error.
func (s Seq[T]) Collect() ([]T, error) {
	var items []T
	for item, err := range s.items {
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// Fold returns the value that results from f applied to each item of s in
// turn. The first call of f gets initial, and each later call gets the result
// of the call before it. If a step failed, Fold returns its error.
func (s Seq[T]) Fold[A any](initial A, f func(A, T) A) (A, error) {
	accumulated := initial
	for item, err := range s.items {
		if err != nil {
			var zero A
			return zero, err
		}
		accumulated = f(accumulated, item)
	}
	return accumulated, nil
}
