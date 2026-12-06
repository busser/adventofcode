package aoc

import (
	"fmt"
	"strconv"
)

// Ints returns the integers in s, in order. Any other text separates them.
// A dash is a minus sign if it comes directly before a digit and not directly
// after one, so "x=-5" holds -5 and "1-3" holds 1 and 3.
//
// Ints returns an error if an integer does not fit in an int.
func Ints(s string) ([]int, error) {
	var ints []int

	for i := 0; i < len(s); {
		if !isDigit(s[i]) {
			i++
			continue
		}

		start := i
		if i >= 1 && s[i-1] == '-' && (i < 2 || !isDigit(s[i-2])) {
			start = i - 1
		}
		for i < len(s) && isDigit(s[i]) {
			i++
		}

		n, err := strconv.Atoi(s[start:i])
		if err != nil {
			return nil, err
		}
		ints = append(ints, n)
	}

	return ints, nil
}

// ScanInts stores the integers in s into dst, in order. It finds integers as
// [Ints] does. It returns an error if s does not hold exactly len(dst)
// integers.
func ScanInts(s string, dst ...*int) error {
	ints, err := Ints(s)
	if err != nil {
		return err
	}
	if len(ints) != len(dst) {
		return fmt.Errorf("expected %d integers, found %d in %q", len(dst), len(ints), s)
	}

	for i, n := range ints {
		*dst[i] = n
	}

	return nil
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
