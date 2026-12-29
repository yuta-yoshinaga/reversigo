package domain

import (
	"reflect"
	"testing"
)

// endedGame plays a game without a CPU move until it ends and returns the last events.
func endedGame(t *testing.T, mode, player, animation int) (*ReversiPlay, []ReversiEvent) {
	t.Helper()
	game := NewReversiPlay()
	game.Setting.Mode = DEF_MODE_TWO
	game.Setting.Type = DEF_TYPE_NOR
	game.Setting.MasuCnt = 6
	game.Setting.EndAnim = animation
	game.Reset()
	for move := 0; move < 40; move++ {
		if game.Reversi.GetGameEndSts() != 0 {
			break
		}
		color := game.CurColor
		point := game.Reversi.GetPoint(color, move*7%game.Reversi.GetPointCnt(color))
		if game.Reversi.GetBetCnt(1)+game.Reversi.GetBetCnt(2) == 35 {
			break // The last move is played below, with the wanted mode.
		}
		game.Play(point.GetY(), point.GetX())
	}
	if mode == DEF_MODE_ONE {
		game.Setting.Mode = DEF_MODE_ONE
		game.CurColor = player
	}
	game.TakeEvents()
	game.ReversiPlayEnd()
	return game, game.TakeEvents()
}

func only(events []ReversiEvent, kinds ...ReversiEventKind) []ReversiEvent {
	var found []ReversiEvent
	for _, event := range events {
		for _, kind := range kinds {
			if event.Kind == kind {
				found = append(found, event)
			}
		}
	}
	return found
}

// TestRedrawRepeatsTheResult covers a player whose page missed the reply that ended the game.
func TestRedrawRepeatsTheResult(t *testing.T) {
	texts := map[string]bool{}
	for _, animation := range []int{DEF_END_ANIM_OFF, DEF_END_ANIM_ON} {
		for _, side := range []struct{ mode, player int }{{DEF_MODE_TWO, REVERSI_STS_BLACK}, {DEF_MODE_ONE, REVERSI_STS_BLACK}, {DEF_MODE_ONE, REVERSI_STS_WHITE}} {
			game, events := endedGame(t, side.mode, side.player, animation)
			want := only(events, GameResult, ViewMsgDlg)
			if len(want) != 2 || want[0].Kind != GameResult || want[1].Title != "ゲーム終了" {
				t.Fatalf("animation %d, %+v: the end sent %+v", animation, side, want)
			}
			winner := REVERSI_STS_NONE
			if black, white := game.Reversi.GetBetCnt(REVERSI_STS_BLACK), game.Reversi.GetBetCnt(REVERSI_STS_WHITE); black > white {
				winner = REVERSI_STS_BLACK
			} else if white > black {
				winner = REVERSI_STS_WHITE
			}
			if want[0].Sts != winner {
				t.Errorf("winner = %d, want %d", want[0].Sts, winner)
			}
			player, level := 0, 0
			if side.mode == DEF_MODE_ONE {
				player, level = side.player, DEF_TYPE_NOR
			}
			if want[0].Player != player || want[0].Level != level {
				t.Errorf("%+v: player %d, level %d; want %d and %d", side, want[0].Player, want[0].Level, player, level)
			}
			texts[want[1].Text] = true
			for range 2 {
				game.Redraw()
				events := game.TakeEvents()
				if got := only(events, GameResult, ViewMsgDlg); !reflect.DeepEqual(got, want) {
					t.Errorf("animation %d, %+v: redraw sent %+v, want %+v", animation, side, got, want)
				}
				if drawn := only(events, DrawSingle); drawn[len(drawn)-1].Bk != 0 {
					t.Error("redraw shows legal moves in an ended game")
				}
			}
		}
	}
	if len(texts) != 3 {
		t.Errorf("texts = %v, want one for two players, a win, and a loss", texts)
	}
	game := NewReversiPlay()
	game.Redraw()
	if got := only(game.TakeEvents(), GameResult, ViewMsgDlg); got != nil {
		t.Errorf("redraw of a running game sent %+v", got)
	}
}

func TestLastMove(t *testing.T) {
	last := func(game *ReversiPlay) [2]int {
		t.Helper()
		events := only(game.TakeEvents(), LastMove)
		if len(events) == 0 {
			t.Fatal("no last move was sent")
		}
		return [2]int{events[len(events)-1].Y, events[len(events)-1].X}
	}
	none := [2]int{-1, -1}
	game := NewReversiPlay()
	game.Setting.Mode = DEF_MODE_TWO
	game.Reset()
	if got := last(game); got != none {
		t.Errorf("new game: %v, want none", got)
	}
	game.Play(2, 4)
	if got := last(game); got != [2]int{2, 4} {
		t.Errorf("after a move: %v, want 2,4", got)
	}
	game.Play(0, 0)
	if got := only(game.TakeEvents(), LastMove); got != nil {
		t.Errorf("an illegal move sent %v", got)
	}
	game.Redraw()
	if got := last(game); got != [2]int{2, 4} {
		t.Errorf("redraw: %v, want 2,4", got)
	}
	game.Reset()
	if got := last(game); got != none {
		t.Errorf("reset: %v, want none", got)
	}

	// The CPU's answer replaces the player's move, and the CPU opens for a player with white.
	for _, player := range []int{REVERSI_STS_BLACK, REVERSI_STS_WHITE} {
		game := NewReversiPlay()
		game.Setting.Player = player
		game.Reset()
		if player == REVERSI_STS_BLACK {
			game.TakeEvents()
			game.Play(2, 4)
		}
		got := last(game)
		history := game.Reversi.GetHistory(game.Reversi.GetHistoryCnt() - 1)
		if history.GetColor() == player || got != [2]int{history.GetPoint().GetY(), history.GetPoint().GetX()} {
			t.Errorf("player %d: %v, want the CPU's move %+v", player, got, *history.GetPoint())
		}
	}

	// The end animation sorts the stones, so no square is the last move anymore.
	for animation, marked := range map[int]bool{DEF_END_ANIM_OFF: true, DEF_END_ANIM_ON: false} {
		game, events := endedGame(t, DEF_MODE_TWO, REVERSI_STS_BLACK, animation)
		if sent := only(events, LastMove); !marked && (len(sent) != 1 || sent[0].Y != -1) {
			t.Errorf("the animation sent %v, want one event without a move", sent)
		}
		game.Redraw()
		if got := last(game); (got != none) != marked {
			t.Errorf("animation %d: redraw sent %v", animation, got)
		}
	}
}

// TestEndAnimationTime plays games to the end and adds up the delays after the
// last move.
func TestEndAnimationTime(t *testing.T) {
	for _, tt := range []struct{ speed, limit int }{
		{DEF_GAME_SPD_FAST, 1000}, {DEF_GAME_SPD_MID, 3000}, {DEF_GAME_SPD_SLOW, 6000},
	} {
		for size := DEF_MASU_CNT_6_VAL; size <= DEF_MASU_CNT_MAX_VAL; size += 2 {
			game := NewReversiPlay()
			game.Setting.GameSpd = tt.speed
			game.Setting.MasuCnt = size
			game.Setting.EndDrawInterVal = 100 // The page of an older version sends this.
			game.Reset()
			for i := 0; i < size*size; i++ {
				game.Reversi.SetMasuStsForcibly(REVERSI_STS_BLACK, i/size, i%size)
			}
			game.TakeEvents()
			game.ReversiPlayEnd()
			total := 0
			for _, event := range game.TakeEvents() {
				total += event.WaitMs
			}
			if limit := tt.limit + game.Setting.EndInterVal; total <= game.Setting.EndInterVal || total > limit {
				t.Errorf("speed %d, size %d: animation takes %d ms, want at most %d", tt.speed, size, total, limit)
			}
		}
	}
}
