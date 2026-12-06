package aoc_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/busser/adventofcode/aoc"
	"github.com/google/go-cmp/cmp"
)

func collect[T any](t *testing.T, s aoc.Seq[T]) []T {
	t.Helper()

	items, err := s.Collect()
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}
	return items
}

func TestLines(t *testing.T) {
	t.Run("returns each line without its newline", func(t *testing.T) {
		got := collect(t, aoc.Lines("ab\n\ncd\n"))

		if diff := cmp.Diff([]string{"ab", "", "cd"}, got); diff != "" {
			t.Errorf("lines mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns the last line when it has no newline", func(t *testing.T) {
		got := collect(t, aoc.Lines("ab\ncd"))

		if diff := cmp.Diff([]string{"ab", "cd"}, got); diff != "" {
			t.Errorf("lines mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("keeps spaces at the ends of a line", func(t *testing.T) {
		got := collect(t, aoc.Lines("  1 \n"))

		if diff := cmp.Diff([]string{"  1 "}, got); diff != "" {
			t.Errorf("lines mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns no lines for an empty input", func(t *testing.T) {
		got := collect(t, aoc.Lines(""))

		if len(got) != 0 {
			t.Errorf("got %q, want no lines", got)
		}
	})
}

func TestSections(t *testing.T) {
	t.Run("returns the parts that blank lines separate", func(t *testing.T) {
		got := collect(t, aoc.Sections("a\nb\n\nc\n"))

		if diff := cmp.Diff([]string{"a\nb", "c"}, got); diff != "" {
			t.Errorf("sections mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns no sections for an empty input", func(t *testing.T) {
		got := collect(t, aoc.Sections("\n"))

		if len(got) != 0 {
			t.Errorf("got %q, want no sections", got)
		}
	})
}

func TestSplit(t *testing.T) {
	t.Run("returns the parts that the separator separates", func(t *testing.T) {
		got := collect(t, aoc.Split("1,2,3", ","))

		if diff := cmp.Diff([]string{"1", "2", "3"}, got); diff != "" {
			t.Errorf("parts mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("ignores the final newline", func(t *testing.T) {
		got := collect(t, aoc.Split("1,2,3\n", ","))

		if diff := cmp.Diff([]string{"1", "2", "3"}, got); diff != "" {
			t.Errorf("parts mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestFields(t *testing.T) {
	t.Run("returns the parts that whitespace separates", func(t *testing.T) {
		got := collect(t, aoc.Fields("  7   6\t4\n"))

		if diff := cmp.Diff([]string{"7", "6", "4"}, got); diff != "" {
			t.Errorf("fields mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestSeq(t *testing.T) {
	add := func(a, b int) int { return a + b }

	t.Run("maps each item to a value of another type", func(t *testing.T) {
		length := func(s string) int { return len(s) }

		got := collect(t, aoc.Lines("ab\ncde\n\n").Map(length))

		if diff := cmp.Diff([]int{2, 3, 0}, got); diff != "" {
			t.Errorf("items mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("maps each item with a step that can fail", func(t *testing.T) {
		got := collect(t, aoc.Lines("3\n4\n5\n").TryMap(strconv.Atoi))

		if diff := cmp.Diff([]int{3, 4, 5}, got); diff != "" {
			t.Errorf("items mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns the error of a failed step with the position of the item", func(t *testing.T) {
		errOdd := errors.New("odd number")
		rejectOdd := func(n int) (int, error) {
			if n%2 == 1 {
				return 0, errOdd
			}
			return n, nil
		}

		_, err := aoc.Lines("2\n4\n5\n6\n").TryMap(strconv.Atoi).TryMap(rejectOdd).Collect()

		if !errors.Is(err, errOdd) {
			t.Fatalf("got error %v, want it to wrap %v", err, errOdd)
		}
		if want := "line 3: odd number"; err.Error() != want {
			t.Errorf("got error %q, want %q", err, want)
		}
	})

	t.Run("does not call later steps after a step fails", func(t *testing.T) {
		var seen []int
		record := func(n int) int {
			seen = append(seen, n)
			return n
		}

		_, err := aoc.Lines("1\nx\n3\n").TryMap(strconv.Atoi).Map(record).Collect()

		if err == nil {
			t.Fatal("Collect succeeded, want an error")
		}
		if diff := cmp.Diff([]int{1}, seen); diff != "" {
			t.Errorf("items seen after the failed step mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("names the position in each level of nested sequences", func(t *testing.T) {
		parseSection := func(s string) ([]int, error) {
			return aoc.Lines(s).TryMap(strconv.Atoi).Collect()
		}

		_, err := aoc.Sections("1\n2\n\n3\nx\n").TryMap(parseSection).Collect()

		if err == nil {
			t.Fatal("Collect succeeded, want an error")
		}
		want := `section 2: line 2: strconv.Atoi: parsing "x": invalid syntax`
		if err.Error() != want {
			t.Errorf("got error %q, want %q", err, want)
		}
	})

	t.Run("folds the items into one value, from the initial value", func(t *testing.T) {
		got, err := aoc.Lines("1\n2\n4\n").TryMap(strconv.Atoi).Fold(10, add)
		if err != nil {
			t.Fatalf("Fold failed: %v", err)
		}

		if got != 17 {
			t.Errorf("got %d, want 17", got)
		}
	})

	t.Run("returns the error of a failed step from Fold, as from Collect", func(t *testing.T) {
		_, err := aoc.Lines("1\nx\n").TryMap(strconv.Atoi).Fold(0, add)

		want := `line 2: strconv.Atoi: parsing "x": invalid syntax`
		if err == nil || err.Error() != want {
			t.Errorf("got error %v, want %q", err, want)
		}
	})

	t.Run("takes the first items", func(t *testing.T) {
		got := collect(t, aoc.Lines("a\nb\nc\n").Take(2))

		if diff := cmp.Diff([]string{"a", "b"}, got); diff != "" {
			t.Errorf("items mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("fails when it must take more items than the sequence has", func(t *testing.T) {
		_, err := aoc.Lines("a\nb\n").Take(3).Collect()

		if want := "got 2 lines, want 3"; err == nil || err.Error() != want {
			t.Errorf("got error %v, want %q", err, want)
		}
	})

	t.Run("returns the error of a failed step among the items to take", func(t *testing.T) {
		_, err := aoc.Lines("1\nx\n3\n").TryMap(strconv.Atoi).Take(2).Collect()

		want := `line 2: strconv.Atoi: parsing "x": invalid syntax`
		if err == nil || err.Error() != want {
			t.Errorf("got error %v, want %q", err, want)
		}
	})
}
