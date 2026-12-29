// Package usecase coordinates game commands and presentation.
package usecase

import (
	"fmt"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
	"github.com/yuta-yoshinaga/reversigo/internal/domain/interfaces"
	"github.com/yuta-yoshinaga/reversigo/internal/usecase/presenter"
)

// ReversiInteractorIF coordinates game commands and presentation.
type ReversiInteractorIF interface {
	// SetSetting applies settings and returns the formatted response.
	SetSetting(s *domain.ReversiSetting) (string, error)
	// Resume continues the current game with s if it can, and otherwise applies s
	// like SetSetting.
	Resume(s *domain.ReversiSetting) (string, error)
	// Reset resets the game and returns the formatted response.
	Reset() string
	// Redraw returns a formatted response that draws the current game.
	Redraw() string
	// Play makes a move and returns the formatted response.
	Play(y, x int) string
	// Undo takes back the last move and returns the formatted response.
	Undo() string
	// Unknown returns the formatted response for an unknown command.
	Unknown() string
}

type reversiInteractor struct {
	game      interfaces.ReversiGame
	presenter presenter.ReversiPresenter
}

// NewReversiInteractor creates an interactor and panics when a dependency is nil.
func NewReversiInteractor(game interfaces.ReversiGame, p presenter.ReversiPresenter) ReversiInteractorIF {
	if game == nil || p == nil {
		panic("nil interactor dependency")
	}
	return &reversiInteractor{game: game, presenter: p}
}

func (i *reversiInteractor) SetSetting(s *domain.ReversiSetting) (string, error) {
	if err := s.Validate(); err != nil {
		return "", fmt.Errorf("invalid setting: %w", err)
	}
	i.game.GetmSetting().Copy(s)
	i.game.Reset()
	return i.presenter.Output(i.game.TakeEvents()), nil
}

func (i *reversiInteractor) Resume(s *domain.ReversiSetting) (string, error) {
	if err := s.Validate(); err != nil {
		return "", fmt.Errorf("invalid setting: %w", err)
	}
	if i.game.Continue(s) {
		return i.presenter.Output(i.game.TakeEvents()), nil
	}
	return i.SetSetting(s)
}

func (i *reversiInteractor) Reset() string {
	i.game.Reset()
	return i.presenter.Output(i.game.TakeEvents())
}

func (i *reversiInteractor) Redraw() string {
	i.game.Redraw()
	return i.presenter.Output(i.game.TakeEvents())
}

func (i *reversiInteractor) Play(y, x int) string {
	i.game.Play(y, x)
	return i.presenter.Output(i.game.TakeEvents())
}

func (i *reversiInteractor) Undo() string {
	i.game.Undo()
	return i.presenter.Output(i.game.TakeEvents())
}

func (i *reversiInteractor) Unknown() string { return i.presenter.OutputUnknown() }
