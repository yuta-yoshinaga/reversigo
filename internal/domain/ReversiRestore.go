package domain

import (
	"fmt"
	"slices"
)

// Board returns the stones row by row.
func (r *ReversiPlay) Board() []int {
	size := r.Setting.GetmMasuCnt()
	board := make([]int, 0, size*size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			board = append(board, r.Reversi.GetMasuSts(y, x))
		}
	}
	return board
}

// Ended reports whether the result has been announced. The end animation has
// then replaced the board, so the game can no longer be continued.
func (r *ReversiPlay) Ended() bool { return r.GameEndSts != 0 }

// Continue draws the current game with setting. It reports false and changes
// nothing if the game has ended, or if setting belongs to another game: another
// opponent, color or board size. The hints, the speed and the end animation can
// change during a game.
func (r *ReversiPlay) Continue(setting *ReversiSetting) bool {
	s := r.Setting
	if r.Ended() || s.Mode != setting.Mode || s.Type != setting.Type || s.Player != setting.Player || s.MasuCnt != setting.MasuCnt {
		return false
	}
	s.Copy(setting)
	r.applyGameSpd()
	r.Redraw()
	return true
}

// RestoreReversiPlay rebuilds an unfinished game from its setting, its board as
// returned by Board, and the color to move. Its earlier moves are not known. The
// values can come from the player's browser, so it rejects everything the game
// cannot be played from.
func RestoreReversiPlay(setting *ReversiSetting, board []int, turn int) (*ReversiPlay, error) {
	game, err := newSavedGame(setting)
	if err != nil {
		return nil, err
	}
	size := setting.MasuCnt
	if len(board) != size*size {
		return nil, fmt.Errorf("board has %d squares, want %d", len(board), size*size)
	}
	for i, stone := range board {
		if stone < REVERSI_STS_NONE || stone > REVERSI_STS_WHITE {
			return nil, fmt.Errorf("invalid stone %d", stone)
		}
		// The first four stones never leave the board.
		y, x := i/size, i%size
		if stone == REVERSI_STS_NONE && (y == size/2-1 || y == size/2) && (x == size/2-1 || x == size/2) {
			return nil, fmt.Errorf("no stone at the center square %d,%d", y, x)
		}
	}
	// Without a move there is nothing unknown.
	game.Reversi.Reset()
	if turn != REVERSI_STS_BLACK || !slices.Equal(board, game.Board()) {
		game.Reversi.setBoard(board)
		game.Partial = true
	}
	if err := game.setTurn(turn); err != nil {
		return nil, err
	}
	return game, nil
}

// newSavedGame returns a game with a saved setting and an empty board.
func newSavedGame(setting *ReversiSetting) (*ReversiPlay, error) {
	if err := setting.Validate(); err != nil {
		return nil, err
	}
	if setting.Type < DEF_TYPE_EASY || setting.Type > DEF_TYPE_FAIR {
		return nil, fmt.Errorf("invalid Type value %d", setting.Type)
	}
	game := NewReversiPlay()
	game.Setting.Copy(setting)
	game.applyGameSpd()
	game.Reversi.SetMasuCnt(setting.MasuCnt)
	return game, nil
}

// setTurn sets the color to move in a saved game.
func (r *ReversiPlay) setTurn(turn int) error {
	if turn != REVERSI_STS_BLACK && turn != REVERSI_STS_WHITE {
		return fmt.Errorf("invalid turn %d", turn)
	}
	if r.Setting.Mode == DEF_MODE_ONE && turn != r.Setting.Player {
		return fmt.Errorf("turn %d is the CPU's", turn)
	}
	// Every reply leaves the turn with a color that can move, or ends the game.
	if r.Reversi.GetColorEna(turn) != 0 {
		return fmt.Errorf("color %d has no legal move", turn)
	}
	r.CurColor = turn
	return nil
}

// setBoard replaces all stones and recalculates the legal moves.
func (r *Reversi) setBoard(board []int) {
	for i, stone := range board {
		r.MasuSts[i/r.MasuCnt][i%r.MasuCnt] = stone
	}
	r.makeMasuSts(REVERSI_STS_BLACK)
	r.makeMasuSts(REVERSI_STS_WHITE)
	for i := range r.MasuSts {
		copy(r.MasuStsOld[i], r.MasuSts[i])
	}
}
