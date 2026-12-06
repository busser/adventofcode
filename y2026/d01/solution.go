package d01

import (
	"cmp"
	"strconv"

	"github.com/busser/adventofcode/aoc"
)

// PartOne solves the first problem of day 1 of Advent of Code 2026.
func PartOne(input string) (int, error) {
	return aoc.Lines(input).
		TryMap(strconv.Atoi).
		GroupBy(aoc.Self).
		MapValues(aoc.Len).
		KeysSortedBy(func(a, b int) int { return cmp.Compare(b, a) }).
		Take(3).
		Fold(1, func(product, n int) int { return product * n })
}

// PartTwo solves the second problem of day 1 of Advent of Code 2026.
func PartTwo(input string) (int, error) {
	return aoc.Lines(input).
		TryMap(strconv.Atoi).
		GroupBy(aoc.Self).
		MapValues(aoc.Len).
		KeysSortedBy(func(a, b int) int { return cmp.Compare(a, b) }).
		Take(3).
		Fold(1, func(product, n int) int { return product * n })
}
