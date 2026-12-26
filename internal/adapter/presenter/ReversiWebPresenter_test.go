package presenter

import (
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

func TestReversiWebPresenterOutput(t *testing.T) {
	p := NewReversiWebPresenter()
	got := p.Output([]domain.ReversiEvent{{Kind: domain.ViewMsgDlg, Title: "t", Text: "m"}, {Kind: domain.DrawSingle, Y: 1, X: 2, Sts: 3, Bk: 4, Text: "x"}, {Kind: domain.CurColMsg, Text: "black"}, {Kind: domain.CurStsMsg, Text: "score"}, {Kind: domain.Wait, WaitMs: 50}})
	want := "{\"Auth\":\"[SUCCESS]\",\"Callbacks\":{\"Funcs\":[{\"Function\":\"ViewMsgDlg\",\"Param1\":\"t\",\"Param2\":\"m\",\"Param3\":\"\",\"Param4\":\"\",\"Param5\":\"\"},{\"Function\":\"DrawSingle\",\"Param1\":\"1\",\"Param2\":\"2\",\"Param3\":\"3\",\"Param4\":\"4\",\"Param5\":\"x\"},{\"Function\":\"CurColMsg\",\"Param1\":\"black\",\"Param2\":\"\",\"Param3\":\"\",\"Param4\":\"\",\"Param5\":\"\"},{\"Function\":\"CurStsMsg\",\"Param1\":\"score\",\"Param2\":\"\",\"Param3\":\"\",\"Param4\":\"\",\"Param5\":\"\"},{\"Function\":\"Wait\",\"Param1\":\"50\",\"Param2\":\"\",\"Param3\":\"\",\"Param4\":\"\",\"Param5\":\"\"}]}}"
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	if got := p.OutputUnknown(); got != "{\"Auth\":\"\",\"Callbacks\":{\"Funcs\":[]}}" {
		t.Fatalf("unknown: %s", got)
	}
}
