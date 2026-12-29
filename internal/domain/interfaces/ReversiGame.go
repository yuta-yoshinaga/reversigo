// Package interfaces contains contracts implemented by the domain layer.
package interfaces

import "github.com/yuta-yoshinaga/reversigo/internal/domain"

// ReversiGame exposes the operations needed by the game interactor.
type ReversiGame interface {
	// GetmSetting returns the mutable game setting.
	GetmSetting() *domain.ReversiSetting
	// Reset restores the game to its initial state.
	Reset()
	// Continue records events that draw the current game with setting. It reports
	// false and changes nothing if the game has ended or setting belongs to another game.
	Continue(setting *domain.ReversiSetting) bool
	// Redraw records events that draw the whole board without changing the game.
	Redraw()
	// Play makes a move at the given board coordinates.
	Play(y, x int)
	// Undo takes back the last move and draws the whole board.
	Undo()
	// TakeEvents returns and clears events produced by the game.
	TakeEvents() []domain.ReversiEvent
}
