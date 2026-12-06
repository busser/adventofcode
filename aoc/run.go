package aoc

import (
	"fmt"
	"os"
	"testing"
)

// Run solves the puzzle input in inputFile and prints the answer to standard
// output. If it cannot read the file or solve fails, it prints the error
// instead, so that an example test shows the error as its output.
func Run[T any](solve func(input string) (T, error), inputFile string) {
	input, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(answer)
}

// Bench returns a benchmark of solve on the puzzle input in inputFile.
func Bench[T any](solve func(input string) (T, error), inputFile string) func(*testing.B) {
	return func(b *testing.B) {
		input, err := os.ReadFile(inputFile)
		if err != nil {
			b.Fatalf("could not read input file: %v", err)
		}

		for b.Loop() {
			if _, err := solve(string(input)); err != nil {
				b.Fatalf("could not solve: %v", err)
			}
		}
	}
}
