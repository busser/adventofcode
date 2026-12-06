package aoc_test

import (
	"testing"

	"github.com/busser/adventofcode/aoc"
	"github.com/google/go-cmp/cmp"
)

func TestVec(t *testing.T) {
	t.Run("adds, subtracts and scales each coordinate", func(t *testing.T) {
		v, w := aoc.Vec{X: 1, Y: 2}, aoc.Vec{X: 10, Y: 20}

		if got, want := v.Add(w), (aoc.Vec{X: 11, Y: 22}); got != want {
			t.Errorf("Add: got %+v, want %+v", got, want)
		}
		if got, want := v.Sub(w), (aoc.Vec{X: -9, Y: -18}); got != want {
			t.Errorf("Sub: got %+v, want %+v", got, want)
		}
		if got, want := v.Scale(3), (aoc.Vec{X: 3, Y: 6}); got != want {
			t.Errorf("Scale: got %+v, want %+v", got, want)
		}
	})

	t.Run("moves down a grid when Down is added", func(t *testing.T) {
		firstRow := aoc.Vec{X: 4, Y: 0}

		if got, want := firstRow.Add(aoc.Down), (aoc.Vec{X: 4, Y: 1}); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("rotates right through Up, Right, Down, Left", func(t *testing.T) {
		got := []aoc.Vec{aoc.Up}
		for range 4 {
			got = append(got, got[len(got)-1].RotateRight())
		}

		want := []aoc.Vec{aoc.Up, aoc.Right, aoc.Down, aoc.Left, aoc.Up}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("rotations mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("rotates left through Up, Left, Down, Right", func(t *testing.T) {
		got := []aoc.Vec{aoc.Up}
		for range 4 {
			got = append(got, got[len(got)-1].RotateLeft())
		}

		want := []aoc.Vec{aoc.Up, aoc.Left, aoc.Down, aoc.Right, aoc.Up}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("rotations mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("measures its Manhattan length", func(t *testing.T) {
		if got := (aoc.Vec{X: -3, Y: 4}).Manhattan(); got != 7 {
			t.Errorf("got %d, want 7", got)
		}
	})

	t.Run("lists the four directions clockwise from Up", func(t *testing.T) {
		want := []aoc.Vec{aoc.Up, aoc.Right, aoc.Down, aoc.Left}
		if diff := cmp.Diff(want, aoc.Directions4); diff != "" {
			t.Errorf("Directions4 mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("lists the eight directions clockwise from Up", func(t *testing.T) {
		want := []aoc.Vec{
			{X: 0, Y: -1}, {X: 1, Y: -1}, {X: 1, Y: 0}, {X: 1, Y: 1},
			{X: 0, Y: 1}, {X: -1, Y: 1}, {X: -1, Y: 0}, {X: -1, Y: -1},
		}
		if diff := cmp.Diff(want, aoc.Directions8); diff != "" {
			t.Errorf("Directions8 mismatch (-want +got):\n%s", diff)
		}
	})
}
