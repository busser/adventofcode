package aoc

// Vec is a 2D integer vector. It is a position or a displacement. Y points
// down, so that the first row of a [Grid] is Y = 0.
type Vec struct{ X, Y int }

// The four directions, as displacements of one cell.
var (
	Up    = Vec{0, -1}
	Down  = Vec{0, 1}
	Left  = Vec{-1, 0}
	Right = Vec{1, 0}
)

// Directions4 holds the four directions, clockwise from Up.
var Directions4 = []Vec{Up, Right, Down, Left}

// Directions8 holds the four directions and the four diagonals, clockwise from
// Up.
var Directions8 = []Vec{Up, {1, -1}, Right, {1, 1}, Down, {-1, 1}, Left, {-1, -1}}

// Add returns v + w.
func (v Vec) Add(w Vec) Vec {
	return Vec{v.X + w.X, v.Y + w.Y}
}

// Sub returns v - w.
func (v Vec) Sub(w Vec) Vec {
	return Vec{v.X - w.X, v.Y - w.Y}
}

// Scale returns v multiplied by n.
func (v Vec) Scale(n int) Vec {
	return Vec{v.X * n, v.Y * n}
}

// RotateRight returns v after a quarter turn clockwise, as seen with Y
// pointing down: Up becomes Right.
func (v Vec) RotateRight() Vec {
	return Vec{-v.Y, v.X}
}

// RotateLeft returns v after a quarter turn counterclockwise, as seen with Y
// pointing down: Up becomes Left.
func (v Vec) RotateLeft() Vec {
	return Vec{v.Y, -v.X}
}

// Manhattan returns the Manhattan length of v, which is |X| + |Y|. The
// Manhattan distance between a and b is a.Sub(b).Manhattan().
func (v Vec) Manhattan() int {
	return Abs(v.X) + Abs(v.Y)
}
