package d04

import (
	"testing"

	"github.com/busser/adventofcode/aoc"
)

func ExamplePartOne() {
	aoc.Run(PartOne, "testdata/input.txt")
	// Output: 7909
}

func ExamplePartTwo() {
	aoc.Run(PartTwo, "testdata/input.txt")
	// Output: 1989
}

func Benchmark(b *testing.B) {
	b.Run("PartOne", aoc.Bench(PartOne, "testdata/input.txt"))
	b.Run("PartTwo", aoc.Bench(PartTwo, "testdata/input.txt"))
}
