package aoc

import (
	"fmt"
	"iter"
	"strings"
)

// Seq is a sequence of parsed items. A failed step stops the sequence, and
// [Seq.Collect], [Seq.Sum], or [Seq.Count] returns the error. Make a Seq with [Lines], [Sections], [Split], or
// [Fields].
type Seq[T any] struct {
	// unit names one item of the source text in errors, for example "line".
	unit  string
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

// Map returns the sequence of f applied to each item of s. If f fails, the
// sequence stops there.
func (s Seq[T]) Map[U any](f func(T) (U, error)) Seq[U] {
	return Seq[U]{
		unit: s.unit,
		items: func(yield func(U, error) bool) {
			for item, err := range s.items {
				if err != nil {
					var zero U
					yield(zero, err)
					return
				}

				mapped, err := f(item)
				if !yield(mapped, err) || err != nil {
					return
				}
			}
		},
	}
}

// Collect returns the items of s. If a step failed, Collect returns its error,
// with the position of the item that failed, for example "line 12: ...".
func (s Seq[T]) Collect() ([]T, error) {
	var items []T
	err := s.each(func(item T) {
		items = append(items, item)
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// Sum returns the sum of f applied to each item of s. If a step failed, Sum
// returns its error, as Collect does.
func (s Seq[T]) Sum(f func(T) int) (int, error) {
	sum := 0
	err := s.each(func(item T) {
		sum += f(item)
	})
	if err != nil {
		return 0, err
	}
	return sum, nil
}

// Count returns the number of items of s for which f returns true. If a step
// failed, Count returns its error, as Collect does.
func (s Seq[T]) Count(f func(T) bool) (int, error) {
	count := 0
	err := s.each(func(item T) {
		if f(item) {
			count++
		}
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s Seq[T]) each(visit func(T)) error {
	position := 0
	for item, err := range s.items {
		position++
		if err != nil {
			return fmt.Errorf("%s %d: %w", s.unit, position, err)
		}
		visit(item)
	}
	return nil
}
