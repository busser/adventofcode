package aoc_test

import (
	"testing"

	"github.com/busser/adventofcode/aoc"
	"github.com/google/go-cmp/cmp"
)

func TestParseGrid(t *testing.T) {
	t.Run("reads one row per line and one cell per byte", func(t *testing.T) {
		g, err := aoc.ParseGrid("ab\ncd\nef\n")
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		if g.Width() != 2 || g.Height() != 3 {
			t.Errorf("got width %d and height %d, want 2 and 3", g.Width(), g.Height())
		}
		if got := g.At(aoc.Vec{X: 1, Y: 2}); got != 'f' {
			t.Errorf("cell at column 1 of row 2: got %q, want %q", got, 'f')
		}
	})

	t.Run("fails when the lines do not have the same length", func(t *testing.T) {
		_, err := aoc.ParseGrid("ab\ncde\n")

		if err == nil {
			t.Error("ParseGrid succeeded, want an error")
		}
	})
}

func TestGrid(t *testing.T) {
	t.Run("returns the zero value for a position outside the grid", func(t *testing.T) {
		g, err := aoc.ParseGrid("ab\ncd\n")
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		outside := []aoc.Vec{{X: -1, Y: 0}, {X: 2, Y: 0}, {X: 0, Y: -1}, {X: 0, Y: 2}}
		for _, p := range outside {
			if g.Contains(p) {
				t.Errorf("Contains(%+v) = true, want false", p)
			}
			if got := g.At(p); got != 0 {
				t.Errorf("At(%+v) = %q, want the zero value", p, got)
			}
		}
	})

	t.Run("returns the value that was set", func(t *testing.T) {
		g := aoc.NewGrid[int](3, 2)
		p := aoc.Vec{X: 2, Y: 1}

		g.Set(p, 42)

		if got := g.At(p); got != 42 {
			t.Errorf("got %d, want 42", got)
		}
	})

	t.Run("panics on a set outside the grid", func(t *testing.T) {
		g := aoc.NewGrid[int](3, 2)

		defer func() {
			if recover() == nil {
				t.Error("Set did not panic")
			}
		}()
		g.Set(aoc.Vec{X: 3, Y: 0}, 42)
	})

	t.Run("iterates over the cells row by row", func(t *testing.T) {
		g, err := aoc.ParseGrid("ab\ncd\n")
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		type cell struct {
			Position aoc.Vec
			Value    byte
		}
		var got []cell
		for p, v := range g.All() {
			got = append(got, cell{p, v})
		}

		want := []cell{
			{aoc.Vec{X: 0, Y: 0}, 'a'},
			{aoc.Vec{X: 1, Y: 0}, 'b'},
			{aoc.Vec{X: 0, Y: 1}, 'c'},
			{aoc.Vec{X: 1, Y: 1}, 'd'},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("cells mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("maps each cell to a value of another type at the same position", func(t *testing.T) {
		digits, err := aoc.ParseGrid("12\n34\n")
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		heights := digits.Map(func(b byte) int { return int(b - '0') })

		if got := heights.At(aoc.Vec{X: 0, Y: 1}); got != 3 {
			t.Errorf("got %d, want 3", got)
		}
	})

	t.Run("shares its cells with a copy but not with a clone", func(t *testing.T) {
		g := aoc.NewGrid[int](2, 2)
		p := aoc.Vec{X: 1, Y: 1}
		copied, cloned := g, g.Clone()

		g.Set(p, 7)

		if got := copied.At(p); got != 7 {
			t.Errorf("copy: got %d, want 7", got)
		}
		if got := cloned.At(p); got != 0 {
			t.Errorf("clone: got %d, want 0", got)
		}
	})

	t.Run("prints a grid of bytes as the text it was parsed from", func(t *testing.T) {
		text := "#.\n.^\n"
		g, err := aoc.ParseGrid(text)
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		if got := g.String(); got != text {
			t.Errorf("got %q, want %q", got, text)
		}
	})
}

func TestFindInGrid(t *testing.T) {
	t.Run("returns the position of the cell that holds the value", func(t *testing.T) {
		g, err := aoc.ParseGrid("...\n..S\n")
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		got, ok := aoc.FindInGrid(g, 'S')

		if want := (aoc.Vec{X: 2, Y: 1}); !ok || got != want {
			t.Errorf("got %+v, %t, want %+v, true", got, ok, want)
		}
	})

	t.Run("reports when no cell holds the value", func(t *testing.T) {
		g, err := aoc.ParseGrid("...\n...\n")
		if err != nil {
			t.Fatalf("ParseGrid failed: %v", err)
		}

		_, ok := aoc.FindInGrid(g, 'S')

		if ok {
			t.Error("got ok = true, want false")
		}
	})
}
