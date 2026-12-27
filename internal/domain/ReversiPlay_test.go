package domain

import (
	"slices"
	"testing"
)

func TestBlackMovesFirst(t *testing.T) {
	if got := NewReversiPlay().GetmCurColor(); got != REVERSI_STS_BLACK {
		t.Errorf("current color = %d, want %d", got, REVERSI_STS_BLACK)
	}
}

// TestRecordedEvents checks the event that each of these methods records.
func TestRecordedEvents(t *testing.T) {
	for name, test := range map[string]struct {
		record func(*ReversiPlay)
		want   ReversiEvent
	}{
		"message": {
			func(r *ReversiPlay) { r.ViewMsgDlgLocal("title", "text") },
			ReversiEvent{Kind: ViewMsgDlg, Title: "title", Text: "text"},
		},
		"pass": {
			func(r *ReversiPlay) { r.ReversiPlayPass(REVERSI_STS_BLACK) },
			ReversiEvent{Kind: ViewMsgDlg, Text: "あなたはパスです。"},
		},
		"square": {
			func(r *ReversiPlay) { r.DrawSingleLocal(1, 2, REVERSI_STS_WHITE, 1, "3") },
			ReversiEvent{Kind: DrawSingle, Y: 1, X: 2, Sts: REVERSI_STS_WHITE, Bk: 1, Text: "3"},
		},
		"legal square": {
			func(r *ReversiPlay) { r.SendDrawInfoMsg(2, 4) },
			ReversiEvent{Kind: DrawSingle, Y: 2, X: 4, Bk: 2, Text: "1"},
		},
		"square with a stone": {
			func(r *ReversiPlay) { r.SendDrawMsg(3, 4) },
			ReversiEvent{Kind: DrawSingle, Y: 3, X: 4, Sts: REVERSI_STS_WHITE, Text: "0"},
		},
		"turn": {
			func(r *ReversiPlay) { r.CurColMsgLocal("text") },
			ReversiEvent{Kind: CurColMsg, Text: "text"},
		},
		"score": {
			func(r *ReversiPlay) { r.CurStsMsgLocal("text") },
			ReversiEvent{Kind: CurStsMsg, Text: "text"},
		},
		"delay": {
			func(r *ReversiPlay) { r.WaitLocal(5) },
			ReversiEvent{Kind: Wait, WaitMs: 5},
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := NewReversiPlay()
			r.Events = nil
			test.record(r)
			if !slices.Equal(r.Events, []ReversiEvent{test.want}) {
				t.Errorf("events %+v, want only %+v", r.Events, test.want)
			}
		})
	}
}

// TestPassShowsNextMoves checks that a player who moves again after the
// opponent's pass sees the legal squares, in both modes.
func TestPassShowsNextMoves(t *testing.T) {
	for _, assist := range []int{DEF_ASSIST_ON, DEF_ASSIST_OFF} {
		setting := NewReversiSetting()
		setting.Mode = DEF_MODE_TWO
		setting.MasuCnt = 6
		setting.Assist = assist
		// Black plays (0,2). White then has no move, and black can still take (5,5).
		game, err := RestoreReversiPlay(setting, []int{
			1, 2, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0,
			0, 0, 1, 1, 0, 0,
			0, 0, 1, 1, 0, 0,
			0, 0, 0, 0, 0, 0,
			1, 1, 1, 2, 2, 0,
		}, REVERSI_STS_BLACK)
		if err != nil {
			t.Fatal(err)
		}
		game.Play(0, 2)
		passed, hint := false, 0
		for _, e := range game.TakeEvents() {
			if e.Kind == ViewMsgDlg && e.Text == "プレイヤー2はパスです。" {
				passed = true
			}
			if e.Kind == DrawSingle && e.Y == 5 && e.X == 5 {
				hint = e.Bk
			}
		}
		if !passed || game.GetmCurColor() != REVERSI_STS_BLACK {
			t.Fatalf("assist %d: white did not pass", assist)
		}
		if got, want := hint != 0, assist == DEF_ASSIST_ON; got != want {
			t.Errorf("assist %d: legal square shown = %v, want %v", assist, got, want)
		}
	}
}
