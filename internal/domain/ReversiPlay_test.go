// Package test リバーシに関する構造体をまとめるパッケージ。
package domain

// Copyright Yuta Yoshinaga.

import (
	"testing"
)

// TestReversiPlay1 コンストラクタのテスト
func TestReversiPlay1(t *testing.T) {
	r := NewReversiPlay()
	if r == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay2 GetmReversi()のテスト
func TestReversiPlay2(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmReversi() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay3 SetmReversi()のテスト
func TestReversiPlay3(t *testing.T) {
	r := NewReversiPlay()
	r.SetmReversi(NewReversi(8, 8))
	if r.GetmReversi() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay4 GetmSetting()のテスト
func TestReversiPlay4(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmSetting() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay5 SetmSetting()のテスト
func TestReversiPlay5(t *testing.T) {
	r := NewReversiPlay()
	r.SetmSetting(NewReversiSetting())
	if r.GetmSetting() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay6 GetmCurColor()のテスト
func TestReversiPlay6(t *testing.T) {
	r := NewReversiPlay()
	expected := NewReversiSetting().GetmPlayer()
	if expected != REVERSI_STS_BLACK {
		t.Fatalf("default player color = %d, want %d", expected, REVERSI_STS_BLACK)
	}
	if got := r.GetmCurColor(); got != expected {
		t.Errorf("current color = %d, want %d", got, expected)
	}
}

// TestReversiPlay7 SetmSetting()のテスト
func TestReversiPlay7(t *testing.T) {
	r := NewReversiPlay()
	r.SetmCurColor(1)
	if r.GetmCurColor() == 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay8 GetmCpu()のテスト
func TestReversiPlay8(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmCpu() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay9 SetmCpu()のテスト
func TestReversiPlay9(t *testing.T) {
	r := NewReversiPlay()
	r.SetmCpu(make([]*ReversiPoint, 0))
	if r.GetmCpu() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay10 GetmEdge()のテスト
func TestReversiPlay10(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmEdge() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay11 SetmEdge()のテスト
func TestReversiPlay11(t *testing.T) {
	r := NewReversiPlay()
	r.SetmEdge(make([]*ReversiPoint, 0))
	if r.GetmEdge() == nil {
		t.Errorf("NG")
	}
}

// TestReversiPlay12 GetmPassEnaB()のテスト
func TestReversiPlay12(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmPassEnaB() != 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay13 SetmPassEnaB()のテスト
func TestReversiPlay13(t *testing.T) {
	r := NewReversiPlay()
	r.SetmPassEnaB(1)
	if r.GetmPassEnaB() == 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay14 GetmPassEnaW()のテスト
func TestReversiPlay14(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmPassEnaW() != 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay15 SetmPassEnaW()のテスト
func TestReversiPlay15(t *testing.T) {
	r := NewReversiPlay()
	r.SetmPassEnaW(1)
	if r.GetmPassEnaW() == 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay16 GetmPassEnaW()のテスト
func TestReversiPlay16(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmGameEndSts() != 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay17 SetmGameEndSts()のテスト
func TestReversiPlay17(t *testing.T) {
	r := NewReversiPlay()
	r.SetmGameEndSts(1)
	if r.GetmGameEndSts() == 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay18 GetmPlayLock()のテスト
func TestReversiPlay18(t *testing.T) {
	r := NewReversiPlay()
	if r.GetmPlayLock() != 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay19 SetmPlayLock()のテスト
func TestReversiPlay19(t *testing.T) {
	r := NewReversiPlay()
	r.SetmPlayLock(1)
	if r.GetmPlayLock() == 0 {
		t.Errorf("NG")
	}
}

// TestReversiPlay24 ReversiPlay()のテスト
func TestReversiPlay24(t *testing.T) {
	r := NewReversiPlay()
	r.ReversiPlay(2, 4)
}

// TestReversiPlay25 ReversiPlaySub()のテスト
func TestReversiPlay25(t *testing.T) {
	r := NewReversiPlay()
	r.ReversiPlaySub(1, REVERSI_STS_WHITE)
}

// TestReversiPlay26 ReversiPlayEnd()のテスト
func TestReversiPlay26(t *testing.T) {
	r := NewReversiPlay()
	r.ReversiPlayEnd()
}

// TestReversiPlay27 ReversiPlayPass()のテスト
func TestReversiPlay27(t *testing.T) {
	r := NewReversiPlay()
	r.ReversiPlayPass(REVERSI_STS_BLACK)
}

// TestReversiPlay28 ReversiPlayCpu()のテスト
func TestReversiPlay28(t *testing.T) {
	r := NewReversiPlay()
	r.ReversiPlayCpu(REVERSI_STS_WHITE, 1, searchBudget)
}

// TestReversiPlay29 DrawUpdate()のテスト
func TestReversiPlay29(t *testing.T) {
	r := NewReversiPlay()
	r.DrawUpdate(1)
}

// TestReversiPlay30 DrawUpdateForcibly()のテスト
func TestReversiPlay30(t *testing.T) {
	r := NewReversiPlay()
	r.DrawUpdateForcibly(1)
}

// TestReversiPlay31 Reset()のテスト
func TestReversiPlay31(t *testing.T) {
	r := NewReversiPlay()
	r.Reset()
}

// TestReversiPlay32 GameEndAnimExec()のテスト
func TestReversiPlay32(t *testing.T) {
	r := NewReversiPlay()
	r.GameEndAnimExec()
}

// TestReversiPlay33 SendDrawMsg()のテスト
func TestReversiPlay33(t *testing.T) {
	r := NewReversiPlay()
	r.SendDrawMsg(0, 0)
}

// TestReversiPlay34 SendDrawInfoMsg()のテスト
func TestReversiPlay34(t *testing.T) {
	r := NewReversiPlay()
	r.SendDrawInfoMsg(0, 0)
}

// TestReversiPlay35 ExecMessage()のテスト
func TestReversiPlay35(t *testing.T) {
	r := NewReversiPlay()
	r.ExecMessage(LC_MSG_CUR_COL, nil)
}

// TestReversiPlay36 ViewMsgDlgLocal()のテスト
func TestReversiPlay36(t *testing.T) {
	r := NewReversiPlay()
	r.ViewMsgDlgLocal("", "")
}

// TestReversiPlay37 DrawSingleLocal()のテスト
func TestReversiPlay37(t *testing.T) {
	r := NewReversiPlay()
	r.DrawSingleLocal(0, 0, 0, 0, "")
}

// TestReversiPlay38 CurColMsgLocal()のテスト
func TestReversiPlay38(t *testing.T) {
	r := NewReversiPlay()
	r.CurColMsgLocal("")
}

// TestReversiPlay39 CurStsMsgLocal()のテスト
func TestReversiPlay39(t *testing.T) {
	r := NewReversiPlay()
	r.CurStsMsgLocal("")
}

// TestReversiPlay40 WaitLocal()のテスト
func TestReversiPlay40(t *testing.T) {
	r := NewReversiPlay()
	r.WaitLocal(0)
}

// TestPassShowsNextMoves checks that a player who moves again after the
// opponent's pass sees the legal squares, in both modes.
func TestPassShowsNextMoves(t *testing.T) {
	for _, assist := range []int{DEF_ASSIST_ON, DEF_ASSIST_OFF} {
		setting := NewReversiSetting()
		setting.SetmMode(DEF_MODE_TWO)
		setting.SetmMasuCnt(6)
		setting.SetmAssist(assist)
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
