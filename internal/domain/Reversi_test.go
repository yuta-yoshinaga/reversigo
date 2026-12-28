package domain

import "testing"

func TestNewReversi(t *testing.T) {
	r := NewReversi(8, 8)
	for _, square := range []struct{ y, x, stone int }{
		{3, 3, REVERSI_STS_BLACK}, {3, 4, REVERSI_STS_WHITE}, {4, 3, REVERSI_STS_WHITE}, {4, 4, REVERSI_STS_BLACK}, {0, 0, REVERSI_STS_NONE},
	} {
		if now, old := r.GetMasuSts(square.y, square.x), r.GetMasuStsOld(square.y, square.x); now != square.stone || old != square.stone {
			t.Errorf("square %d,%d has stone %d and had %d, want %d", square.y, square.x, now, old, square.stone)
		}
	}
	for _, color := range []int{REVERSI_STS_BLACK, REVERSI_STS_WHITE} {
		if moves, stones := r.GetPointCnt(color), r.GetBetCnt(color); moves != 4 || stones != 2 {
			t.Errorf("color %d has %d moves and %d stones, want 4 and 2", color, moves, stones)
		}
		if r.GetColorEna(color) != 0 {
			t.Errorf("color %d cannot move", color)
		}
	}
	// Black can turn the white stone at 3,4 from above, and nothing from the corner.
	if ena, count := r.GetMasuStsEna(REVERSI_STS_BLACK, 2, 4), r.GetMasuStsCnt(REVERSI_STS_BLACK, 2, 4); ena != 2 || count != 1 {
		t.Errorf("square 2,4: legal %d, turns %d, want 2 and 1", ena, count)
	}
	if ena, count := r.GetMasuStsEna(REVERSI_STS_BLACK, 0, 0), r.GetMasuStsCnt(REVERSI_STS_BLACK, 0, 0); ena != 0 || count != 0 {
		t.Errorf("square 0,0: legal %d, turns %d, want 0 and 0", ena, count)
	}
	if r.GetGameEndSts() != 0 || r.GetHistoryCnt() != 0 {
		t.Errorf("end %d after %d moves, want 0 and 0", r.GetGameEndSts(), r.GetHistoryCnt())
	}
}

// TestReversiBounds verifies indexed getters reject coordinates outside the board.
func TestReversiBounds(t *testing.T) {
	r := NewReversi(8, 8)
	tests := []struct {
		name        string
		get         func(y, x int) any
		validY      int
		validX      int
		upperY      int
		validWant   any
		invalidWant any
	}{
		{"GetMasuSts", func(y, x int) any { return r.GetMasuSts(y, x) }, 7, 7, 8, REVERSI_STS_NONE, -1},
		{"GetMasuStsOld", func(y, x int) any { return r.GetMasuStsOld(y, x) }, 7, 7, 8, REVERSI_STS_NONE, -1},
		{"GetMasuStsEna", func(y, x int) any { return r.GetMasuStsEna(REVERSI_STS_BLACK, y, x) }, 7, 7, 8, r.MasuStsEnaB[7][7], 0},
		{"GetMasuStsCnt", func(y, x int) any { return r.GetMasuStsCnt(REVERSI_STS_BLACK, y, x) }, 7, 7, 8, r.MasuStsCntB[7][7], -1},
		{"GetPoint", func(y, x int) any { return r.GetPoint(REVERSI_STS_BLACK, y) }, 63, 0, 64, r.MasuPointB[63], (*ReversiPoint)(nil)},
		{"GetHistory", func(y, x int) any { return r.GetHistory(y) }, 63, 0, 64, r.MasuHist[63], (*ReversiHistory)(nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.get(tt.validY, tt.validX); got != tt.validWant {
				t.Errorf("valid last index got=%v want=%v", got, tt.validWant)
			}
			type point struct {
				name string
				y, x int
			}
			invalid := []point{{"upper bound", tt.upperY, 0}, {"negative", -1, 0}}
			if tt.validX != 0 { // GetPoint and GetHistory take a single index.
				invalid = append(invalid, point{"x upper bound", 0, 8}, point{"x negative", 0, -1})
			}
			for _, tc := range invalid {
				if got := tt.get(tc.y, tc.x); got != tt.invalidWant {
					t.Errorf("%s got=%v want=%v", tc.name, got, tt.invalidWant)
				}
			}
		})
	}
}

func TestSetMasuCntBounds(t *testing.T) {
	r := NewReversi(8, 8)
	if got := r.SetMasuCnt(r.MasuCntMax); got != 0 {
		t.Errorf("MasuCntMax got=%d want=0", got)
	}
	if got := r.SetMasuCnt(r.MasuCntMax + 1); got != -1 {
		t.Errorf("MasuCntMax+1 got=%d want=-1", got)
	}
}

// TestSetMasuSts checks a legal move, which turns a stone, and a refused one.
func TestSetMasuSts(t *testing.T) {
	r := NewReversi(8, 8)
	if got := r.SetMasuSts(REVERSI_STS_BLACK, 0, 0); got == 0 || r.GetMasuSts(0, 0) != REVERSI_STS_NONE {
		t.Errorf("illegal move returned %d and left stone %d", got, r.GetMasuSts(0, 0))
	}
	if got := r.SetMasuSts(REVERSI_STS_BLACK, 2, 4); got != 0 {
		t.Errorf("legal move returned %d, want 0", got)
	}
	if r.GetMasuSts(2, 4) != REVERSI_STS_BLACK || r.GetMasuSts(3, 4) != REVERSI_STS_BLACK || r.GetBetCnt(REVERSI_STS_BLACK) != 4 {
		t.Errorf("stones %d and %d, %d black ones, want black, black and 4", r.GetMasuSts(2, 4), r.GetMasuSts(3, 4), r.GetBetCnt(REVERSI_STS_BLACK))
	}
}

// TestSetMasuStsForcibly checks that it places a stone without turning others.
func TestSetMasuStsForcibly(t *testing.T) {
	r := NewReversi(8, 8)
	if got := r.SetMasuStsForcibly(REVERSI_STS_BLACK, 2, 4); got != 0 {
		t.Errorf("returned %d, want 0", got)
	}
	if r.GetMasuSts(2, 4) != REVERSI_STS_BLACK || r.GetMasuSts(3, 4) != REVERSI_STS_WHITE {
		t.Errorf("stones %d and %d, want black and white", r.GetMasuSts(2, 4), r.GetMasuSts(3, 4))
	}
}

// TestEdgeSides compares the kinds of squares with a drawing of the board.
func TestEdgeSides(t *testing.T) {
	r := NewReversi(8, 8)
	for y, row := range []string{
		"01233210",
		"11....11",
		"2.2..2.2",
		"3......3",
		"3......3",
		"2.2..2.2",
		"11....11",
		"01233210",
	} {
		for x, want := range row {
			got := '.'
			for kind, side := range []func(y, x int) int{r.GetEdgeSideZero, r.GetEdgeSideOne, r.GetEdgeSideTwo, r.GetEdgeSideThree} {
				if side(y, x) == 0 {
					got = '0' + rune(kind)
				}
			}
			if got != want {
				t.Errorf("square %d,%d is %c, want %c", y, x, got, want)
			}
		}
	}
}
