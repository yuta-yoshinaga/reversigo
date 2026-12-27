package domain

// ReversiPoint is a square of the board.
type ReversiPoint struct {
	X int // the column, counted from 0
	Y int // the row, counted from 0
}

// NewReversiPoint returns the square in row 0 and column 0.
func NewReversiPoint() *ReversiPoint {
	r := new(ReversiPoint)
	r.X = 0
	r.Y = 0
	return r
}

// GetX returns the column, counted from 0.
func (r ReversiPoint) GetX() int {
	return r.X
}

// SetX sets the column, counted from 0.
func (r *ReversiPoint) SetX(x int) {
	r.X = x
}

// GetY returns the row, counted from 0.
func (r ReversiPoint) GetY() int {
	return r.Y
}

// SetY sets the row, counted from 0.
func (r *ReversiPoint) SetY(y int) {
	r.Y = y
}
