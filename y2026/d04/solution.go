package d04

import (
	"bytes"
	"errors"
	"strings"

	"github.com/busser/adventofcode/aoc"
)

// PartOne solves the first problem of day 4 of Advent of Code 2026.
func PartOne(input string) (int, error) {
	return aoc.Lines(input).
		TryMap(parseBarcode).
		TryMap(barcode.findInstructions).
		Map(printInstructions.length).
		Fold(0, add)
}

// PartTwo solves the second problem of day 4 of Advent of Code 2026.
func PartTwo(input string) (int, error) {
	barcode, err := parseBarcode(strings.ReplaceAll(input, "\n", ""))
	if err != nil {
		return 0, err
	}

	instructions, err := barcode.findInstructions()
	if err != nil {
		return 0, err
	}

	return instructions.length(), nil
}

type barcode string

func parseBarcode(s string) (barcode, error) {
	// TODO: validation
	return barcode(s), nil
}

func (b barcode) findInstructions() (printInstructions, error) {
	for length := 1; length <= len(b); length++ {
		instructions, works := b.findInstructionsWithLength(length)
		if works {
			return instructions, nil
		}
	}

	return printInstructions{}, errors.New("no working instructions found")
}

func (b barcode) findInstructionsWithLength(length int) (printInstructions, bool) {
	instructions := blankInstructions(length)

	for position, color := range []byte(b) {
		works := instructions.addConstraint(position%length, color)
		if !works {
			return printInstructions{}, false
		}
	}

	return instructions, true
}

type printInstructions []byte

func blankInstructions(length int) printInstructions {
	return printInstructions(bytes.Repeat([]byte{'?'}, length))
}

func (p printInstructions) addConstraint(position int, color byte) bool {
	if color == '?' {
		return true
	}
	if p[position] != '?' && p[position] != color {
		return false
	}
	p[position] = color
	return true
}

func (p printInstructions) length() int {
	return len(p)
}

func add(a, b int) int {
	return a + b
}
