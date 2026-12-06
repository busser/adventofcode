package d01

import (
	"testing"

	"github.com/busser/adventofcode/aoc"
)

func ExamplePartOne() {
	aoc.Run(PartOne, "testdata/input.txt")
	// Output: 147517440
}

func ExamplePartTwo() {
	aoc.Run(PartTwo, "testdata/input.txt")
	// Output: 333520242
}

func Benchmark(b *testing.B) {
	b.Run("PartOne", aoc.Bench(PartOne, "testdata/input.txt"))
	b.Run("PartTwo", aoc.Bench(PartTwo, "testdata/input.txt"))
}
