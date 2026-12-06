package aoc_test

import (
	"testing"

	"github.com/busser/adventofcode/aoc"
)

func TestAbs(t *testing.T) {
	t.Run("returns the value without its sign", func(t *testing.T) {
		for n, want := range map[int]int{-7: 7, 0: 0, 7: 7} {
			if got := aoc.Abs(n); got != want {
				t.Errorf("Abs(%d) = %d, want %d", n, got, want)
			}
		}
	})
}

func TestGCD(t *testing.T) {
	t.Run("returns the greatest common divisor", func(t *testing.T) {
		if got := aoc.GCD(12, 18); got != 6 {
			t.Errorf("GCD(12, 18) = %d, want 6", got)
		}
	})

	t.Run("returns the other number when one number is zero", func(t *testing.T) {
		if got := aoc.GCD(0, 5); got != 5 {
			t.Errorf("GCD(0, 5) = %d, want 5", got)
		}
	})

	t.Run("returns a result that is not negative for negative numbers", func(t *testing.T) {
		if got := aoc.GCD(-12, 18); got != 6 {
			t.Errorf("GCD(-12, 18) = %d, want 6", got)
		}
	})
}

func TestLCM(t *testing.T) {
	t.Run("returns the least common multiple", func(t *testing.T) {
		if got := aoc.LCM(4, 6); got != 12 {
			t.Errorf("LCM(4, 6) = %d, want 12", got)
		}
	})

	t.Run("returns zero when one number is zero", func(t *testing.T) {
		if got := aoc.LCM(0, 6); got != 0 {
			t.Errorf("LCM(0, 6) = %d, want 0", got)
		}
	})
}
