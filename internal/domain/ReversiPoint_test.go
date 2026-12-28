package domain

import "testing"

func TestReversiPoint(t *testing.T) {
	point := NewReversiPoint()
	if point.GetY() != 0 || point.GetX() != 0 {
		t.Errorf("new point is %d,%d, want 0,0", point.GetY(), point.GetX())
	}
	point.SetY(1)
	point.SetX(2)
	if point.GetY() != 1 || point.GetX() != 2 {
		t.Errorf("point is %d,%d, want 1,2", point.GetY(), point.GetX())
	}
}
