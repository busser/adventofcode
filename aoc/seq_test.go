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
	t.Run("maps each item to a value of another type", func(t *testing.T) {
		got, err := aoc.Lines("3\n4\n5\n").Map(strconv.Atoi).Collect()
		if err != nil {
			t.Fatalf("Collect failed: %v", err)
		}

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

		_, err := aoc.Lines("2\n4\n5\n6\n").Map(strconv.Atoi).Map(rejectOdd).Collect()

		if !errors.Is(err, errOdd) {
			t.Fatalf("got error %v, want it to wrap %v", err, errOdd)
		}
		if want := "line 3: odd number"; err.Error() != want {
			t.Errorf("got error %q, want %q", err, want)
		}
	})

	t.Run("does not call later steps after a step fails", func(t *testing.T) {
		var seen []int
		record := func(n int) (int, error) {
			seen = append(seen, n)
			return n, nil
		}

		_, err := aoc.Lines("1\nx\n3\n").Map(strconv.Atoi).Map(record).Collect()

		if err == nil {
			t.Fatal("Collect succeeded, want an error")
		}
		if diff := cmp.Diff([]int{1}, seen); diff != "" {
			t.Errorf("items seen after the failed step mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("names the position in each level of nested sequences", func(t *testing.T) {
		parseSection := func(s string) ([]int, error) {
			return aoc.Lines(s).Map(strconv.Atoi).Collect()
		}

		_, err := aoc.Sections("1\n2\n\n3\nx\n").Map(parseSection).Collect()

		if err == nil {
			t.Fatal("Collect succeeded, want an error")
		}
		want := `section 2: line 2: strconv.Atoi: parsing "x": invalid syntax`
		if err.Error() != want {
			t.Errorf("got error %q, want %q", err, want)
		}
	})

	t.Run("sums a value computed from each item", func(t *testing.T) {
		length := func(s string) int { return len(s) }

		got, err := aoc.Lines("ab\ncde\n\n").Sum(length)
		if err != nil {
			t.Fatalf("Sum failed: %v", err)
		}

		if got != 5 {
			t.Errorf("got %d, want 5", got)
		}
	})

	t.Run("counts the items that match a condition", func(t *testing.T) {
		isEven := func(n int) bool { return n%2 == 0 }

		got, err := aoc.Lines("1\n2\n4\n").Map(strconv.Atoi).Count(isEven)
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if got != 2 {
			t.Errorf("got %d, want 2", got)
		}
	})

	t.Run("returns the error of a failed step from Sum and Count, as from Collect", func(t *testing.T) {
		numbers := aoc.Lines("1\nx\n").Map(strconv.Atoi)
		want := `line 2: strconv.Atoi: parsing "x": invalid syntax`

		_, err := numbers.Sum(func(n int) int { return n })
		if err == nil || err.Error() != want {
			t.Errorf("Sum: got error %v, want %q", err, want)
		}

		_, err = numbers.Count(func(n int) bool { return true })
		if err == nil || err.Error() != want {
			t.Errorf("Count: got error %v, want %q", err, want)
		}
	})
}
