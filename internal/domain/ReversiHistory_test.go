package domain

import "testing"

// TestReversiHistory checks an entry before and after the first move.
func TestReversiHistory(t *testing.T) {
	r := NewReversi(8, 8)
	check := func(count, color, y, x int) {
		t.Helper()
		entry := r.GetHistory(0)
		if r.GetHistoryCnt() != count || entry.GetColor() != color || entry.GetPoint().GetY() != y || entry.GetPoint().GetX() != x {
			t.Errorf("%d moves, the first of color %d at %d,%d; want %d, %d, %d,%d", r.GetHistoryCnt(),
				entry.GetColor(), entry.GetPoint().GetY(), entry.GetPoint().GetX(), count, color, y, x)
		}
	}
	check(0, -1, -1, -1)
	r.SetMasuSts(REVERSI_STS_BLACK, 2, 4)
	check(1, REVERSI_STS_BLACK, 2, 4)
}
