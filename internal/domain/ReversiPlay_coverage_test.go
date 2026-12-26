package domain

import (
	"fmt"
	"reflect"
	"testing"
)

type recordingPlayInterface struct {
	calls []string
}

func (f *recordingPlayInterface) ViewMsgDlg(title, msg string) *FuncsJson {
	f.calls = append(f.calls, fmt.Sprintf("dialog:%s:%s", title, msg))
	return &FuncsJson{Function: "dialog", Param1: title, Param2: msg}
}
func (f *recordingPlayInterface) DrawSingle(y, x, sts, bk int, text string) *FuncsJson {
	f.calls = append(f.calls, fmt.Sprintf("draw:%d:%d:%d:%d:%s", y, x, sts, bk, text))
	return &FuncsJson{Function: "draw", Param1: fmt.Sprint(y), Param2: fmt.Sprint(x), Param3: fmt.Sprint(sts), Param4: fmt.Sprint(bk), Param5: text}
}
func (f *recordingPlayInterface) CurColMsg(text string) *FuncsJson {
	f.calls = append(f.calls, "color:"+text)
	return &FuncsJson{Function: "color", Param1: text}
}
func (f *recordingPlayInterface) CurStsMsg(text string) *FuncsJson {
	f.calls = append(f.calls, "status:"+text)
	return &FuncsJson{Function: "status", Param1: text}
}
func (f *recordingPlayInterface) Wait(ms int) *FuncsJson {
	f.calls = append(f.calls, fmt.Sprintf("wait:%d", ms))
	return &FuncsJson{Function: "wait", Param1: fmt.Sprint(ms)}
}

func TestReversiPlayCoverageDelegateAndInterface(t *testing.T) {
	fake := &recordingPlayInterface{}
	d := NewReversiPlayDelegate(fake)
	got := []*FuncsJson{
		d.ViewMsgDlg("title", "message"), d.DrawSingle(2, 3, 1, 4, "piece"),
		d.CurColMsg("black"), d.CurStsMsg("score"), d.Wait(125),
	}
	wantCalls := []string{"dialog:title:message", "draw:2:3:1:4:piece", "color:black", "status:score", "wait:125"}
	if !reflect.DeepEqual(fake.calls, wantCalls) {
		t.Errorf("delegate calls got=%v want=%v", fake.calls, wantCalls)
	}
	if got[1].Param1 != "2" || got[1].Param2 != "3" || got[1].Param3 != "1" || got[1].Param4 != "4" || got[1].Param5 != "piece" {
		t.Errorf("draw params got=%+v want y=2 x=3 sts=1 bk=4 text=piece", got[1])
	}

	impl := NewReversiPlayInterfaceImpl()
	want := []*FuncsJson{
		{Function: "ViewMsgDlg", Param1: "heading", Param2: "body"},
		{Function: "DrawSingle", Param1: "7", Param2: "6", Param3: "1", Param4: "2", Param5: "x"},
		{Function: "CurColMsg", Param1: "turn"}, {Function: "CurStsMsg", Param1: "count"}, {Function: "Wait", Param1: "90"},
	}
	actual := []*FuncsJson{impl.ViewMsgDlg("heading", "body"), impl.DrawSingle(7, 6, 1, 2, "x"), impl.CurColMsg("turn"), impl.CurStsMsg("count"), impl.Wait(90)}
	if !reflect.DeepEqual(actual, want) {
		t.Errorf("interface results got=%+v want=%+v", actual, want)
	}
}

func TestReversiPlayCoverageLocalCallbacks(t *testing.T) {
	r := NewReversiPlay()
	fake := &recordingPlayInterface{}
	r.SetmDelegate(NewReversiPlayDelegate(fake))
	r.SetmCallbacks(NewCallbacksJson())
	r.ViewMsgDlgLocal("t", "m")
	r.DrawSingleLocal(3, 4, 1, 0, "1")
	r.CurColMsgLocal("black")
	r.CurStsMsgLocal("score")
	r.WaitLocal(0)
	want := []string{"dialog:t:m", "draw:3:4:1:0:1", "color:black", "status:score", "wait:0"}
	if !reflect.DeepEqual(fake.calls, want) {
		t.Errorf("local calls got=%v want=%v", fake.calls, want)
	}
	if got := len(r.Callbacks.GetFuncs()); got != 5 {
		t.Errorf("callback count got=%d want=5", got)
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
	fake := &recordingPlayInterface{}
	r.SetmDelegate(NewReversiPlayDelegate(fake))
	r.SetmCallbacks(NewCallbacksJson())
	r.SetmCurColor(REVERSI_STS_BLACK)
	r.Setting.SetmMode(DEF_MODE_TWO)
	r.ReversiPlayPass(REVERSI_STS_BLACK)
	if len(fake.calls) != 1 || fake.calls[0] != "dialog::プレイヤー1はパスです。" {
		t.Errorf("two-player pass got=%v want player 1 pass dialog", fake.calls)
	}

	r.Setting.SetmEndAnim(DEF_END_ANIM_OFF)
	r.ReversiPlayEnd()
	wantEnd := "dialog:ゲーム終了:プレイヤー1 = 2 プレイヤー2 = 2引き分けです。"
	if got := fake.calls[len(fake.calls)-1]; got != wantEnd {
		t.Errorf("end message got=%q want=%q", got, wantEnd)
	}
	if r.GameEndSts != 1 {
		t.Errorf("game end status got=%d want=1", r.GameEndSts)
	}
	endCallCount := len(fake.calls)
	r.ReversiPlayEnd()
	if got := len(fake.calls); got != endCallCount {
		t.Errorf("repeated end call count got=%d want=%d", got, endCallCount)
	}

	r.SetmGameEndSts(1)
	r.SetmPassEnaB(1)
	r.SetmPassEnaW(1)
	r.SetmPlayLock(1)
	r.Reset()
	if r.PassEnaB != 0 || r.PassEnaW != 0 || r.PlayLock != 0 || r.GameEndSts != 0 || r.CurColor != REVERSI_STS_BLACK {
		t.Errorf("reset state got pass=(%d,%d) lock=%d end=%d color=%d want zeros and black", r.PassEnaB, r.PassEnaW, r.PlayLock, r.GameEndSts, r.CurColor)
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
	if got := cpu.ReversiPlayCpu(REVERSI_STS_WHITE, 0); got != 0 {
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
	if got := cpu.ReversiPlayCpu(REVERSI_STS_BLACK, 1); got != 1 {
		t.Errorf("CPU move result got=%d want=1", got)
	}
	if got := cpu.Reversi.GetMasuSts(3, 5); got != REVERSI_STS_BLACK {
		t.Errorf("CPU's only legal move got=%d want black(%d)", got, REVERSI_STS_BLACK)
	}
}
