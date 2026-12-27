// Package domain contains Reversi rules, game state, and presentation events.
package domain

// ReversiEventKind identifies a drawing event produced by a game operation.
type ReversiEventKind string

const (
	// ViewMsgDlg identifies a message dialog event.
	ViewMsgDlg ReversiEventKind = "ViewMsgDlg"
	// DrawSingle identifies a single cell drawing event.
	DrawSingle ReversiEventKind = "DrawSingle"
	// CurColMsg identifies a current-color message event.
	CurColMsg ReversiEventKind = "CurColMsg"
	// CurStsMsg identifies a current-status message event.
	CurStsMsg ReversiEventKind = "CurStsMsg"
	// Wait identifies a delay event.
	Wait ReversiEventKind = "Wait"
	// LastMove identifies the square of the last move, or -1,-1 when there is none.
	LastMove ReversiEventKind = "LastMove"
	// GameResult identifies the winner's color in Sts, or REVERSI_STS_NONE for a
	// draw. In a game that counts for the record, Player is the player's color and
	// Level the CPU's level. Otherwise both are 0.
	GameResult ReversiEventKind = "GameResult"
	// Moves lists all moves of the game in Text. CanUndo reports whether the last one can be taken back.
	Moves ReversiEventKind = "Moves"
)

// ReversiEvent contains presentation-neutral values for one game drawing event.
type ReversiEvent struct {
	Kind    ReversiEventKind
	Y       int
	X       int
	Sts     int
	Bk      int
	Title   string
	Text    string
	WaitMs  int
	Player  int
	Level   int
	CanUndo bool
}
