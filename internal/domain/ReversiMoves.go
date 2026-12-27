package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// ReversiMove is one stone that was placed.
type ReversiMove struct {
	Color int
	Y     int
	X     int
}

// Moves returns the moves of the game in order. For a Partial game they start
// where it was restored.
func (r *ReversiPlay) Moves() []ReversiMove {
	moves := make([]ReversiMove, r.Reversi.GetHistoryCnt())
	for i := range moves {
		history := r.Reversi.GetHistory(i)
		moves[i] = ReversiMove{Color: history.GetColor(), Y: history.GetPoint().GetY(), X: history.GetPoint().GetX()}
	}
	return moves
}

// movesToKeep returns how many moves are left after an undo. It reports false
// when there is nothing to take back.
func (r *ReversiPlay) movesToKeep() (int, bool) {
	if r.Ended() || r.Partial {
		return 0, false
	}
	moves := r.Moves()
	for i := len(moves) - 1; i >= 0; i-- {
		// The CPU's answers go together with the player's move.
		if r.Setting.GetmMode() == DEF_MODE_TWO || moves[i].Color == r.CurColor {
			return i, true
		}
	}
	return 0, false
}

// Undo takes back the last move. Against the CPU, that is the player's last
// move with the answers to it. It records events that draw the whole board. An
// ended game stays as it is, because its result has been announced.
func (r *ReversiPlay) Undo() {
	if keep, ok := r.movesToKeep(); ok {
		turn, err := r.replay(r.Moves()[:keep])
		if err != nil {
			panic(err) // The game accepted these moves before.
		}
		r.CurColor = turn
		r.Undone = true
	}
	r.Redraw()
}

// replay plays moves from the start and returns the color to move next. It
// finds the color of each move itself, because a color without a legal move passes.
func (r *ReversiPlay) replay(moves []ReversiMove) (int, error) {
	r.Reversi.Reset()
	turn := REVERSI_STS_BLACK
	pass := func() {
		if r.Reversi.GetColorEna(turn) != 0 {
			turn = opponent(turn)
		}
	}
	for i, move := range moves {
		pass()
		if r.Reversi.SetMasuSts(turn, move.Y, move.X) != 0 {
			return 0, fmt.Errorf("move %d to %d,%d is illegal", i+1, move.Y, move.X)
		}
		turn = opponent(turn)
	}
	pass()
	return turn, nil
}

// ReplayReversiPlay rebuilds an unfinished game from its setting and its moves,
// whose colors it ignores. The values can come from the player's browser, so it
// rejects everything that cannot happen in a game.
func ReplayReversiPlay(setting *ReversiSetting, moves []ReversiMove, undone bool) (*ReversiPlay, error) {
	game, err := newSavedGame(setting)
	if err != nil {
		return nil, err
	}
	turn, err := game.replay(moves)
	if err != nil {
		return nil, err
	}
	if err := game.setTurn(turn); err != nil {
		return nil, err
	}
	game.Undone = undone
	return game, nil
}

// sendMoves records the moves, each as the digit of its color and its square,
// such as "1e3 2f3". An ellipsis stands for moves that are not known.
func (r *ReversiPlay) sendMoves() {
	var names []string
	if r.Partial {
		names = append(names, "…")
	}
	for _, move := range r.Moves() {
		names = append(names, strconv.Itoa(move.Color)+string(rune('a'+move.X))+strconv.Itoa(move.Y+1))
	}
	_, canUndo := r.movesToKeep()
	r.Events = append(r.Events, ReversiEvent{Kind: Moves, Text: strings.Join(names, " "), CanUndo: canUndo})
}
