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
)

// ReversiEvent contains presentation-neutral values for one game drawing event.
type ReversiEvent struct {
	Kind   ReversiEventKind
	Y      int
	X      int
	Sts    int
	Bk     int
	Title  string
	Text   string
	WaitMs int
}
