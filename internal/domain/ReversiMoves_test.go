package domain

import (
	"slices"
	"strings"
	"testing"
)

type position struct {
	board []int
	turn  int
}

func positionOf(r *ReversiPlay) position { return position{r.Board(), r.CurColor} }

func (p position) equal(q position) bool { return p.turn == q.turn && slices.Equal(p.board, q.board) }

func lastEvent(t *testing.T, events []ReversiEvent, kind ReversiEventKind) ReversiEvent {
	t.Helper()
	for i := len(events) - 1; i >= 0; i-- {
		if events[i].Kind == kind {
			return events[i]
		}
	}
	t.Fatalf("no %s event", kind)
	return ReversiEvent{}
}

// TestUndoTakesBackEveryTurn plays whole games, with their passes, and takes
// them back to the start. Every position must be the one the player saw.
func TestUndoTakesBackEveryTurn(t *testing.T) {
	passes := 0
	for _, side := range []struct{ mode, player int }{
		{DEF_MODE_TWO, REVERSI_STS_BLACK}, {DEF_MODE_ONE, REVERSI_STS_BLACK}, {DEF_MODE_ONE, REVERSI_STS_WHITE},
	} {
		for round := range 20 {
			game := NewReversiPlay()
			game.Setting.SetmMode(side.mode)
			game.Setting.SetmPlayer(side.player)
			game.Setting.SetmType(DEF_TYPE_EASY)
			game.Setting.SetmMasuCnt(6)
			game.Reset()
			var seen []position
			for !game.Ended() {
				seen = append(seen, positionOf(game))
				color := game.CurColor
				next := game.Reversi.GetPoint(color, round%game.Reversi.GetPointCnt(color))
				game.Play(next.GetY(), next.GetX())
				if side.mode == DEF_MODE_TWO && game.CurColor == color && !game.Ended() {
					passes++
				}
			}
			// Take back what can be: all turns but the one that ended the game.
			final := positionOf(game)
			game.Undo()
			if !positionOf(game).equal(final) || game.Undone {
				t.Fatalf("%+v: undo changed an ended game", side)
			}
			moves := game.Moves()
			for len(moves) > 0 { // Continue from the last position before the end.
				moves = moves[:len(moves)-1]
				if restored, err := ReplayReversiPlay(game.Setting, moves, false); err == nil && positionOf(restored).equal(seen[len(seen)-1]) {
					game = restored
					break
				}
			}
			for i := len(seen) - 2; i >= 0; i-- {
				game.TakeEvents()
				game.Undo()
				if !positionOf(game).equal(seen[i]) {
					t.Fatalf("%+v, round %d: undo to turn %d gives another position", side, round, i)
				}
				if moved := lastEvent(t, game.TakeEvents(), Moves); moved.CanUndo != (i > 0) {
					t.Fatalf("%+v, turn %d: CanUndo = %v", side, i, moved.CanUndo)
				}
			}
			// Nothing is left but the CPU's opening move, if it has one.
			game.Undo()
			if !positionOf(game).equal(seen[0]) || !game.Undone {
				t.Fatalf("%+v: undo at the start changed the game", side)
			}
			game.Reset()
			if game.Undone {
				t.Fatalf("%+v: a new game remembers the undo", side)
			}
		}
	}
	if passes == 0 {
		t.Error("no game had a pass")
	}
}

func TestUndoneGameDoesNotCount(t *testing.T) {
	for _, mode := range []int{DEF_MODE_ONE, DEF_MODE_TWO} {
		for _, undone := range []bool{false, true} {
			game := NewReversiPlay()
			game.Setting.SetmMode(mode)
			game.Reset()
			game.Undone = undone
			game.GameEndSts = 1
			game.TakeEvents()
			game.Redraw()
			events := game.TakeEvents()
			result, text := lastEvent(t, events, GameResult), lastEvent(t, events, ViewMsgDlg).Text
			if counts := mode == DEF_MODE_ONE && !undone; (result.Player != 0) != counts {
				t.Errorf("mode %d, undone %v: Player = %d", mode, undone, result.Player)
			}
			if told := strings.Contains(text, "戦績には数えません"); told != (mode == DEF_MODE_ONE && undone) {
				t.Errorf("mode %d, undone %v: text = %q", mode, undone, text)
			}
		}
	}
}

func TestMovesEvent(t *testing.T) {
	game := NewReversiPlay()
	game.Setting.SetmMode(DEF_MODE_TWO)
	game.Reset()
	check := func(text string, canUndo bool) {
		t.Helper()
		if got := lastEvent(t, game.TakeEvents(), Moves); got.Text != text || got.CanUndo != canUndo {
			t.Errorf("Moves = %q, CanUndo %v; want %q, %v", got.Text, got.CanUndo, text, canUndo)
		}
	}
	check("", false)
	game.Play(2, 4)
	check("1e3", true)
	game.Play(2, 5)
	check("1e3 2f3", true)
	game.Play(0, 0) // Illegal.
	check("1e3 2f3", true)
	game.Undo()
	check("1e3", true)
}
