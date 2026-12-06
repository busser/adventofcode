package aoc_test

import (
	"strconv"
	"testing"

	"github.com/busser/adventofcode/aoc"
	"github.com/google/go-cmp/cmp"
)

func TestDict(t *testing.T) {
	firstLetter := func(s string) byte { return s[0] }
	ascending := func(a, b int) int { return a - b }

	t.Run("groups the items that have the same key, in their order in the sequence", func(t *testing.T) {
		groups := make(map[byte][]string)
		record := func(words []string) int {
			groups[firstLetter(words[0])] = words
			return len(words)
		}

		collect(t, aoc.Fields("bee ant bat cow ape bug").
			GroupBy(firstLetter).
			MapValues(record).
			KeysSortedBy(ascending))

		want := map[byte][]string{
			'a': {"ant", "ape"},
			'b': {"bee", "bat", "bug"},
			'c': {"cow"},
		}
		if diff := cmp.Diff(want, groups); diff != "" {
			t.Errorf("groups mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("sorts the keys by their values", func(t *testing.T) {
		got := collect(t, aoc.Fields("7 3 7 5 3 7").
			GroupBy(aoc.Self).
			MapValues(aoc.Len).
			KeysSortedBy(aoc.Descending))

		if diff := cmp.Diff([]string{"7", "3", "5"}, got); diff != "" {
			t.Errorf("keys mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("keeps keys with equal values in the order of their first items", func(t *testing.T) {
		got := collect(t, aoc.Fields("cow ant bee ape").
			GroupBy(firstLetter).
			MapValues(aoc.Len).
			KeysSortedBy(ascending))

		if diff := cmp.Diff([]byte{'c', 'b', 'a'}, got); diff != "" {
			t.Errorf("keys mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns the error of a step that failed before the grouping", func(t *testing.T) {
		_, err := aoc.Lines("1\nx\n").
			TryMap(strconv.Atoi).
			GroupBy(aoc.Self).
			MapValues(aoc.Len).
			KeysSortedBy(ascending).
			Collect()

		want := `line 2: strconv.Atoi: parsing "x": invalid syntax`
		if err == nil || err.Error() != want {
			t.Errorf("got error %v, want %q", err, want)
		}
	})
}
