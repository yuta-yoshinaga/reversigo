package domain

import (
	"slices"
	"testing"
)

// playOut plays a two-player game without random moves and calls visit before each move.
func playOut(t *testing.T, size int, visit func(game *ReversiPlay)) {
	t.Helper()
	game := NewReversiPlay()
	game.Setting.SetmMode(DEF_MODE_TWO)
	game.Setting.SetmMasuCnt(size)
	game.Setting.SetmEndAnim(DEF_END_ANIM_OFF)
	game.Reset()
	for move := 0; !game.Ended(); move++ {
		if move > size*size {
			t.Fatalf("size %d: the game does not end", size)
		}
		visit(game)
		color := game.GetmCurColor()
		point := game.Reversi.GetPoint(color, move*7%game.Reversi.GetPointCnt(color))
		game.Play(point.GetY(), point.GetX())
		game.TakeEvents()
	}
}

// TestSearchFollowsTheRules compares the fast rules of the search with the rules of the game.
func TestSearchFollowsTheRules(t *testing.T) {
	for _, size := range []int{6, 8, 10, 16, 20} {
		playOut(t, size, func(game *ReversiPlay) {
			board := game.Board()
			search := newReversiSearch(board, size, 0)
			for _, color := range []int{REVERSI_STS_BLACK, REVERSI_STS_WHITE} {
				for i, stone := range board {
					y, x := i/size, i%size
					at := search.at(y, x, size)
					want := game.Reversi.GetMasuStsEna(color, y, x) != 0
					if got := stone == REVERSI_STS_NONE && search.legal(at, color); got != want {
						t.Fatalf("size %d, color %d, square %d,%d: legal = %v, want %v", size, color, y, x, got, want)
					}
					if !want {
						continue
					}
					before := slices.Clone(search.board)
					search.play(at, color)
					if got, want := len(search.flipped), game.Reversi.GetMasuStsCnt(color, y, x); got != want {
						t.Fatalf("size %d, color %d, square %d,%d: turned %d stones, want %d", size, color, y, x, got, want)
					}
					search.undo(at, color, 0)
					if !slices.Equal(search.board, before) {
						t.Fatalf("size %d, color %d, square %d,%d: undo left another board", size, color, y, x)
					}
				}
			}
		})
	}
}

// result returns the final difference in stones for color when both play perfectly.
func result(s *reversiSearch, color int) int {
	best, moved := -searchInfinity, false
	for _, square := range s.squares {
		mark := len(s.flipped)
		if s.board[square.at] != REVERSI_STS_NONE || !s.play(square.at, color) {
			continue
		}
		moved = true
		best = max(best, -result(s, opponent(color)))
		s.undo(square.at, color, mark)
	}
	switch {
	case moved:
		return best
	case s.canMove(opponent(color)):
		return -result(s, opponent(color))
	default:
		return s.stones(color)
	}
}

// TestSearchPlaysTheEndPerfectly compares the chosen moves with a search of all moves.
func TestSearchPlaysTheEndPerfectly(t *testing.T) {
	positions, choices := 0, 0
	for _, size := range []int{6, 8, 10} {
		playOut(t, size, func(game *ReversiPlay) {
			empty := 0
			for _, stone := range game.Board() {
				if stone == REVERSI_STS_NONE {
					empty++
				}
			}
			if empty > 7 {
				return
			}
			positions++
			color := game.GetmCurColor()
			search := newReversiSearch(game.Board(), size, searchBudget)
			value := func(y, x int) int {
				at := search.at(y, x, size)
				search.play(at, color)
				defer search.undo(at, color, 0)
				return -result(search, opponent(color))
			}
			want, worst := -searchInfinity, searchInfinity
			for i := range game.Reversi.GetPointCnt(color) {
				point := game.Reversi.GetPoint(color, i)
				v := value(point.GetY(), point.GetX())
				want, worst = max(want, v), min(worst, v)
			}
			if worst < want {
				choices++
			}
			y, x := game.searchMove(color, searchBudget)
			if got := value(y, x); got != want {
				t.Errorf("size %d, %d empty squares: move %d,%d ends with %d stones, want %d", size, empty, y, x, got, want)
			}
		})
	}
	if choices < 3 {
		t.Errorf("only %d of %d positions have a wrong move", choices, positions)
	}
}

func TestSearchTakesTheCorner(t *testing.T) {
	for _, size := range []int{6, 8, 16} {
		game := NewReversiPlay()
		game.Setting.SetmMasuCnt(size)
		game.Reset()
		last := size - 1
		for corner, line := range map[[2]int][2][2]int{
			{0, 0}:       {{0, 1}, {0, 2}},
			{last, last}: {{last - 1, last}, {last - 2, last}},
		} {
			game.Reversi.Reset()
			game.Reversi.SetMasuStsForcibly(REVERSI_STS_BLACK, line[0][0], line[0][1])
			game.Reversi.SetMasuStsForcibly(REVERSI_STS_WHITE, line[1][0], line[1][1])
			game.Reversi.setBoard(game.Board()) // Find the legal moves again.
			// The shallowest search is enough, and the budget must not prevent it.
			if y, x := game.searchMove(REVERSI_STS_WHITE, 1); [2]int{y, x} != corner {
				t.Errorf("size %d: move %d,%d, want the corner %v", size, y, x, corner)
			}
		}
	}
}

// TestSearchKeepsToTheBudget checks that a reply cannot take much longer on the largest board.
func TestSearchKeepsToTheBudget(t *testing.T) {
	const budget = 100_000
	size := DEF_MASU_CNT_MAX_VAL
	playOut(t, size, func(game *ReversiPlay) {
		color := game.GetmCurColor()
		search := newReversiSearch(game.Board(), size, budget)
		var moves []int
		for i := range game.Reversi.GetPointCnt(color) {
			point := game.Reversi.GetPoint(color, i)
			moves = append(moves, search.at(point.GetY(), point.GetX(), size))
		}
		before := slices.Clone(search.board)
		if best := search.best(moves, color); best < 0 || best >= len(moves) {
			t.Fatalf("best = %d of %d moves", best, len(moves))
		}
		if !slices.Equal(search.board, before) {
			t.Fatal("the search left another board")
		}
		if board := size * size; search.budget < -board {
			t.Fatalf("%d squares over the budget, want at most one board (%d)", -search.budget, board)
		}
	})
}
