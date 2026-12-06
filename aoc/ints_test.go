package aoc_test

import (
	"testing"

	"github.com/busser/adventofcode/aoc"
	"github.com/google/go-cmp/cmp"
)

func TestInts(t *testing.T) {
	testCases := []struct {
		behavior string
		input    string
		want     []int
	}{
		{"finds integers that any other text separates", "1 23,4,   567+8//90", []int{1, 23, 4, 567, 8, 90}},
		{"reads a dash before a number as a minus sign", "x=-5, y=-12", []int{-5, -12}},
		{"reads a dash between two numbers as a separator", "1-3,-4-5", []int{1, 3, -4, 5}},
		{"ignores a dash that is not before a digit", "5 - 3 -", []int{5, 3}},
		{"finds nothing in text without digits", "hello world", nil},
	}

	for _, tc := range testCases {
		t.Run(tc.behavior, func(t *testing.T) {
			got, err := aoc.Ints(tc.input)
			if err != nil {
				t.Fatalf("Ints(%q) failed: %v", tc.input, err)
			}

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Ints(%q) mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}

	t.Run("fails when an integer does not fit in an int", func(t *testing.T) {
		_, err := aoc.Ints("1 99999999999999999999")

		if err == nil {
			t.Error("Ints succeeded, want an error")
		}
	})
}

func TestScanInts(t *testing.T) {
	t.Run("stores the integers in order", func(t *testing.T) {
		var x, y, z int

		err := aoc.ScanInts("162,817,-812", &x, &y, &z)
		if err != nil {
			t.Fatalf("ScanInts failed: %v", err)
		}

		if x != 162 || y != 817 || z != -812 {
			t.Errorf("got %d, %d, %d, want 162, 817, -812", x, y, z)
		}
	})

	t.Run("fails when the text holds too few integers", func(t *testing.T) {
		var x, y, z int

		err := aoc.ScanInts("162,817", &x, &y, &z)

		if err == nil {
			t.Error("ScanInts succeeded, want an error")
		}
	})

	t.Run("fails when the text holds too many integers", func(t *testing.T) {
		var x, y int

		err := aoc.ScanInts("162,817,812", &x, &y)

		if err == nil {
			t.Error("ScanInts succeeded, want an error")
		}
	})
}
