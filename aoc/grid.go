package aoc

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Grid is a dense rectangular grid of cells. A [Vec] gives the position of a
// cell: X is its column and Y is its row, and the top left cell is at {0, 0}.
//
// Like a slice, a copy of a Grid shares its cells with the original. Use
// [Grid.Clone] to get cells of its own.
type Grid[T any] struct {
	cells         []T
	width, height int
}

// NewGrid returns a grid in which each cell holds the zero value of T.
func NewGrid[T any](width, height int) Grid[T] {
	return Grid[T]{
		cells:  make([]T, width*height),
		width:  width,
		height: height,
	}
}

// ParseGrid reads one row per line of input and one cell per byte. It returns
// an error if the lines do not all have the same length.
func ParseGrid(input string) (Grid[byte], error) {
	var g Grid[byte]

	for line := range strings.Lines(input) {
		line = strings.TrimSuffix(line, "\n")
		if g.height == 0 {
			g.width = len(line)
		}
		if len(line) != g.width {
			return Grid[byte]{}, fmt.Errorf("line %d has %d cells, expected %d", g.height+1, len(line), g.width)
		}

		g.cells = append(g.cells, line...)
		g.height++
	}

	return g, nil
}

// Width returns the number of columns.
func (g Grid[T]) Width() int {
	return g.width
}

// Height returns the number of rows.
func (g Grid[T]) Height() int {
	return g.height
}

// Contains reports whether p is the position of a cell.
func (g Grid[T]) Contains(p Vec) bool {
	return p.X >= 0 && p.X < g.width && p.Y >= 0 && p.Y < g.height
}

// At returns the value of the cell at p. If p is outside the grid, At returns
// the zero value of T.
func (g Grid[T]) At(p Vec) T {
	if !g.Contains(p) {
		var zero T
		return zero
	}
	return g.cells[p.Y*g.width+p.X]
}

// Set sets the value of the cell at p. It panics if p is outside the grid.
func (g Grid[T]) Set(p Vec, value T) {
	if !g.Contains(p) {
		panic(fmt.Sprintf("aoc: Set at %+v, outside a grid of width %d and height %d", p, g.width, g.height))
	}
	g.cells[p.Y*g.width+p.X] = value
}

// All returns an iterator over the positions and values of the cells, row by
// row from the top, and left to right in each row.
func (g Grid[T]) All() iter.Seq2[Vec, T] {
	return func(yield func(Vec, T) bool) {
		for i, value := range g.cells {
			if !yield(Vec{i % g.width, i / g.width}, value) {
				return
			}
		}
	}
}

// Map returns a grid of the same size, in which each cell holds f applied to
// the cell of g at the same position.
func (g Grid[T]) Map[U any](f func(T) U) Grid[U] {
	mapped := NewGrid[U](g.width, g.height)
	for i, value := range g.cells {
		mapped.cells[i] = f(value)
	}
	return mapped
}

// Clone returns a copy of g that does not share its cells with g.
func (g Grid[T]) Clone() Grid[T] {
	g.cells = slices.Clone(g.cells)
	return g
}

// String returns one line per row, for debugging. A grid of bytes shows each
// cell as a character. Other grids show the cells separated by spaces.
func (g Grid[T]) String() string {
	var sb strings.Builder

	for y := range g.height {
		row := g.cells[y*g.width : (y+1)*g.width]
		if text, ok := any(row).([]byte); ok {
			sb.Write(text)
		} else {
			for x, value := range row {
				if x > 0 {
					sb.WriteByte(' ')
				}
				fmt.Fprint(&sb, value)
			}
		}
		sb.WriteByte('\n')
	}

	return sb.String()
}

// FindInGrid returns the position of the first cell of g equal to value, in
// the order of [Grid.All]. It reports whether there is such a cell.
func FindInGrid[T comparable](g Grid[T], value T) (Vec, bool) {
	for p, v := range g.All() {
		if v == value {
			return p, true
		}
	}
	return Vec{}, false
}
