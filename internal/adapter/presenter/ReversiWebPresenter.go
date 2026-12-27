// Package presenter converts domain events into the existing web response.
package presenter

import (
	"encoding/json"
	"strconv"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

type funcsJson struct {
	Function string `json:"Function"`
	Param1   string `json:"Param1"`
	Param2   string `json:"Param2"`
	Param3   string `json:"Param3"`
	Param4   string `json:"Param4"`
	Param5   string `json:"Param5"`
}
type callbacksJson struct {
	Funcs []funcsJson `json:"Funcs"`
}
type resJson struct {
	Auth      string        `json:"Auth"`
	Callbacks callbacksJson `json:"Callbacks"`
}

// ReversiWebPresenter serializes game events using the existing web response format.
type ReversiWebPresenter struct{}

// NewReversiWebPresenter creates the web presenter.
func NewReversiWebPresenter() *ReversiWebPresenter { return &ReversiWebPresenter{} }

// Output serializes drawing events in the existing success response format.
func (p *ReversiWebPresenter) Output(events []domain.ReversiEvent) string {
	out := resJson{Auth: "[SUCCESS]", Callbacks: callbacksJson{Funcs: make([]funcsJson, 0, len(events))}}
	for _, e := range events {
		f := funcsJson{}
		switch e.Kind {
		case domain.ViewMsgDlg:
			f.Function = "ViewMsgDlg"
			f.Param1 = e.Title
			f.Param2 = e.Text
		case domain.DrawSingle:
			f.Function = "DrawSingle"
			f.Param1 = strconv.Itoa(e.Y)
			f.Param2 = strconv.Itoa(e.X)
			f.Param3 = strconv.Itoa(e.Sts)
			f.Param4 = strconv.Itoa(e.Bk)
			f.Param5 = e.Text
		case domain.CurColMsg:
			f.Function = "CurColMsg"
			f.Param1 = e.Text
		case domain.CurStsMsg:
			f.Function = "CurStsMsg"
			f.Param1 = e.Text
		case domain.Wait:
			f.Function = "Wait"
			f.Param1 = strconv.Itoa(e.WaitMs)
		case domain.LastMove:
			f.Function = "LastMove"
			f.Param1 = strconv.Itoa(e.Y)
			f.Param2 = strconv.Itoa(e.X)
		case domain.GameResult:
			f.Function = "GameResult"
			f.Param1 = strconv.Itoa(e.Sts)
			f.Param2 = strconv.Itoa(e.Player)
			f.Param3 = strconv.Itoa(e.Level)
		case domain.Moves:
			f.Function = "Moves"
			f.Param1 = e.Text
			if e.CanUndo {
				f.Param2 = "1"
			}
		}
		out.Callbacks.Funcs = append(out.Callbacks.Funcs, f)
	}
	b, err := json.Marshal(out)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// OutputUnknown serializes an unknown-command response.
func (p *ReversiWebPresenter) OutputUnknown() string {
	b, err := json.Marshal(resJson{Callbacks: callbacksJson{Funcs: make([]funcsJson, 0)}})
	if err != nil {
		panic(err)
	}
	return string(b)
}
