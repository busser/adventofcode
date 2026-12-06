package aoc_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/busser/adventofcode/aoc"
)

// testdata/numbers.txt holds the lines "3", "4" and "5".

func sumOfLines(input string) (int, error) {
	numbers, err := aoc.Lines(input).TryMap(strconv.Atoi).Collect()
	if err != nil {
		return 0, err
	}

	sum := 0
	for _, n := range numbers {
		sum += n
	}
	return sum, nil
}

func ExampleRun() {
	aoc.Run(sumOfLines, "testdata/numbers.txt")
	// Output: 12
}

func ExampleRun_solveFails() {
	alwaysFails := func(input string) (string, error) {
		return "", errors.New("no beacon found")
	}

	aoc.Run(alwaysFails, "testdata/numbers.txt")
	// Output: error: no beacon found
}

func TestBench(t *testing.T) {
	t.Run("gives the content of the input file to the solution", func(t *testing.T) {
		var got string
		recordInput := func(input string) (int, error) {
			got = input
			return 0, nil
		}

		testing.Benchmark(aoc.Bench(recordInput, "testdata/numbers.txt"))

		if want := "3\n4\n5\n"; got != want {
			t.Errorf("solution got input %q, want %q", got, want)
		}
	})
}
