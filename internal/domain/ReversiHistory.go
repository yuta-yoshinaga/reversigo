package domain

// ReversiHistory is one move of a game.
type ReversiHistory struct {
	Point *ReversiPoint // the square of the move
	Color int           // the color that moved
}

// NewReversiHistory returns an entry without a move.
func NewReversiHistory() *ReversiHistory {
	r := new(ReversiHistory)
	r.Point = NewReversiPoint()
	r.Reset()
	return r
}

// GetPoint returns the square of the move.
func (r ReversiHistory) GetPoint() *ReversiPoint {
	return r.Point
}

// SetPoint sets the square of the move.
func (r *ReversiHistory) SetPoint(point *ReversiPoint) {
	r.Point = point
}

// GetColor returns the color that moved.
func (r ReversiHistory) GetColor() int {
	return r.Color
}

// SetColor sets the color that moved.
func (r *ReversiHistory) SetColor(color int) {
	r.Color = color
}

// Reset sets the square and the color to -1, which means that there is no
// move.
func (r *ReversiHistory) Reset() {
	r.Point.SetX(-1)
	r.Point.SetY(-1)
	r.Color = -1
}
