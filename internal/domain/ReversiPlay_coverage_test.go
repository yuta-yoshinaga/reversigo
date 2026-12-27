package domain

import (
	"reflect"
	"testing"
)

func TestReversiPlayEvents(t *testing.T) {
	r := NewReversiPlay()
	if r.Events != nil {
		t.Fatal("constructor events must be nil")
	}
	r.ViewMsgDlgLocal("title", "message")
	r.DrawSingleLocal(2, 3, 1, 4, "piece")
	r.CurColMsgLocal("black")
	r.CurStsMsgLocal("score")
	r.WaitLocal(125)
	want := []ReversiEvent{{Kind: ViewMsgDlg, Title: "title", Text: "message"}, {Kind: DrawSingle, Y: 2, X: 3, Sts: 1, Bk: 4, Text: "piece"}, {Kind: CurColMsg, Text: "black"}, {Kind: CurStsMsg, Text: "score"}, {Kind: Wait, WaitMs: 125}}
	if !reflect.DeepEqual(r.TakeEvents(), want) {
		t.Fatal("event values or order mismatch")
	}
	if got := r.TakeEvents(); len(got) != 0 {
		t.Fatalf("events not cleared: %v", got)
	}
}

func TestReversiPlayCoverageHistoryCopyAndEdges(t *testing.T) {
	h := NewReversiHistory()
	p := NewReversiPoint()
	p.SetX(3)
	p.SetY(5)
	h.SetPoint(p)
	if h.GetPoint().GetX() != 3 || h.GetPoint().GetY() != 5 {
		t.Errorf("history point got=(%d,%d) want=(3,5)", h.GetPoint().GetX(), h.GetPoint().GetY())
	}
	// Every option differs from its default, so a field Copy forgets is detected.
	src, dst := NewReversiSetting(), NewReversiSetting()
	src.SetmMode(DEF_MODE_TWO)
	src.SetmType(DEF_TYPE_EASY)
	src.SetmPlayer(REVERSI_STS_WHITE)
	src.SetmAssist(DEF_ASSIST_OFF)
	src.SetmGameSpd(DEF_GAME_SPD_FAST)
	src.SetmEndAnim(DEF_END_ANIM_OFF)
	src.SetmMasuCnt(6)
	src.SetmMasuCntMenu(6)
	src.SetmPlayCpuInterVal(17)
	src.SetmPlayDrawInterVal(19)
	src.SetmEndDrawInterVal(23)
	src.SetmEndInterVal(29)
	src.SetmPlayerColor1("red")
	src.SetmPlayerColor2("blue")
	src.SetmBackGroundColor("green")
	src.SetmBorderColor("black")
	dst.Copy(src)
	if dst.Mode != src.Mode || dst.Type != src.Type || dst.Player != src.Player || dst.Assist != src.Assist || dst.GameSpd != src.GameSpd || dst.EndAnim != src.EndAnim || dst.MasuCnt != 6 || dst.MasuCntMenu != 6 || dst.PlayCpuInterVal != 17 || dst.PlayDrawInterVal != 19 || dst.EndDrawInterVal != 23 || dst.EndInterVal != 29 || dst.PlayerColor1 != "red" || dst.PlayerColor2 != "blue" || dst.BackGroundColor != "green" || dst.BorderColor != "black" {
		t.Errorf("copied setting got=%+v want all source options", dst)
	}
	r := NewReversi(8, 8)
	for _, tc := range []struct {
		name              string
		color, y, x, want int
		stones            [][3]int
	}{
		{"top edge enclosed by own stone", REVERSI_STS_BLACK, 0, 1, 1, [][3]int{{0, 2, REVERSI_STS_BLACK}}},
		{"top edge interrupted by opponent", REVERSI_STS_BLACK, 0, 1, 0, [][3]int{{0, 2, REVERSI_STS_WHITE}}},
		{"left edge enclosed", REVERSI_STS_WHITE, 1, 0, 1, [][3]int{{2, 0, REVERSI_STS_WHITE}}},
		{"diagonal enclosed", REVERSI_STS_BLACK, 1, 1, 1, [][3]int{{2, 2, REVERSI_STS_BLACK}}},
	} {
		r.Reset()
		for _, s := range tc.stones {
			r.SetMasuStsForcibly(s[2], s[0], s[1])
		}
		if got := r.CheckEdge(tc.color, tc.y, tc.x); got != tc.want {
			t.Errorf("%s got=%d want=%d", tc.name, got, tc.want)
		}
	}
}

func TestReversiPlayCoveragePassEndAndReset(t *testing.T) {
	r := NewReversiPlay()
	r.SetmCurColor(REVERSI_STS_BLACK)
	r.Setting.SetmMode(DEF_MODE_TWO)
	r.ReversiPlayPass(REVERSI_STS_BLACK)
	passEvents := r.TakeEvents()
	wantPassEvents := []ReversiEvent{{Kind: ViewMsgDlg, Title: "", Text: "プレイヤー1はパスです。"}}
	if !reflect.DeepEqual(passEvents, wantPassEvents) {
		t.Fatalf("pass events got=%+v want=%+v", passEvents, wantPassEvents)
	}
	r.Setting.SetmEndAnim(DEF_END_ANIM_OFF)
	r.ReversiPlayEnd()
	if r.GameEndSts != 1 {
		t.Fatalf("end status got=%d want=%d", r.GameEndSts, 1)
	}
	endEvents := r.TakeEvents()
	wantEndEvents := []ReversiEvent{{Kind: Wait, WaitMs: 0}, {Kind: ViewMsgDlg, Title: "ゲーム終了", Text: "プレイヤー1 = 2 プレイヤー2 = 2引き分けです。"}}
	if !reflect.DeepEqual(endEvents, wantEndEvents) {
		t.Fatalf("end events got=%+v want=%+v", endEvents, wantEndEvents)
	}
	eventsBeforeRepeatedEnd := len(r.Events)
	r.ReversiPlayEnd()
	if got := len(r.Events); got != eventsBeforeRepeatedEnd {
		t.Fatalf("event count after repeated end got=%d want=%d", got, eventsBeforeRepeatedEnd)
	}
	r.SetmGameEndSts(1)
	r.SetmPassEnaB(1)
	r.SetmPassEnaW(1)
	r.SetmPlayLock(1)
	r.Reset()
	if r.PassEnaB != 0 || r.PassEnaW != 0 || r.PlayLock != 0 || r.GameEndSts != 0 || r.CurColor != REVERSI_STS_BLACK {
		t.Fatalf("reset state got pass=(%d,%d) lock=%d end=%d color=%d want pass=(0,0) lock=0 end=0 color=%d", r.PassEnaB, r.PassEnaW, r.PlayLock, r.GameEndSts, r.CurColor, REVERSI_STS_BLACK)
	}
}

func TestReversiPlayCoverageMovesAndCpu(t *testing.T) {
	r := NewReversiPlay()
	r.Setting.SetmMode(DEF_MODE_TWO)
	r.SetmCurColor(REVERSI_STS_BLACK)
	r.ReversiPlay(2, 4)
	if got := r.Reversi.GetMasuSts(2, 4); got != REVERSI_STS_BLACK {
		t.Errorf("played square got=%d want black(%d)", got, REVERSI_STS_BLACK)
	}
	if got := r.Reversi.GetMasuSts(3, 4); got != REVERSI_STS_BLACK {
		t.Errorf("flipped square got=%d want black(%d)", got, REVERSI_STS_BLACK)
	}
	if got := r.CurColor; got != REVERSI_STS_WHITE {
		t.Errorf("next color got=%d want white(%d)", got, REVERSI_STS_WHITE)
	}
	r.ReversiPlay(0, 0)
	if got := r.Reversi.GetMasuSts(0, 0); got != REVERSI_STS_NONE {
		t.Errorf("illegal square got=%d want empty(%d)", got, REVERSI_STS_NONE)
	}

	cpu := NewReversiPlay()
	cpu.Setting.SetmType(DEF_TYPE_EASY)
	if got := cpu.ReversiPlayCpu(REVERSI_STS_WHITE, 0, searchBudget); got != 0 {
		t.Errorf("disabled CPU result got=%d want=0", got)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			cpu.Reversi.SetMasuStsForcibly(REVERSI_STS_BLACK, y, x)
		}
	}
	cpu.Reversi.SetMasuStsForcibly(REVERSI_STS_WHITE, 3, 4)
	cpu.Reversi.SetMasuStsForcibly(REVERSI_STS_NONE, 3, 5)
	cpu.Reversi.AnalysisReversi(0, 0)
	if got := cpu.Reversi.GetPointCnt(REVERSI_STS_BLACK); got != 1 {
		t.Fatalf("prepared CPU candidates got=%d want=1", got)
	}
	if got := cpu.ReversiPlayCpu(REVERSI_STS_BLACK, 1, searchBudget); got != 1 {
		t.Errorf("CPU move result got=%d want=1", got)
	}
	if got := cpu.Reversi.GetMasuSts(3, 5); got != REVERSI_STS_BLACK {
		t.Errorf("CPU's only legal move got=%d want black(%d)", got, REVERSI_STS_BLACK)
	}
}
