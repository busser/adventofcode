// Package aoc provides helpers for solutions to Advent of Code puzzles.
//
// A solution is a function that takes the puzzle input and returns the answer:
//
//	func PartOne(input string) (int, error)
//
// A parser is a function with the shape func(string) (T, error). [Seq.TryMap]
// takes a parser, and [Ints] and strconv.Atoi are parsers, so they compose:
//
//	rows, err := aoc.Lines(input).TryMap(aoc.Ints).Collect()
package aoc
