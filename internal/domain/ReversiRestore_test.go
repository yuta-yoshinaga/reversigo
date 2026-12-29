package domain

import (
	"math/rand"
	"reflect"
	"testing"
)

func startBoard(size int) []int {
	board := make([]int, size*size)
	h := size / 2
	board[(h-1)*size+h-1], board[h*size+h] = REVERSI_STS_BLACK, REVERSI_STS_BLACK
	board[(h-1)*size+h], board[h*size+h-1] = REVERSI_STS_WHITE, REVERSI_STS_WHITE
	return board
}

func TestRestoreRejectsInvalidState(t *testing.T) {
	tests := []struct {
		name   string
		change func(s *ReversiSetting, board *[]int, turn *int)
	}{
		{"invalid setting", func(s *ReversiSetting, _ *[]int, _ *int) { s.Mode = 5 }},
		{"invalid type", func(s *ReversiSetting, _ *[]int, _ *int) { s.Type = 4 }},
		{"negative type", func(s *ReversiSetting, _ *[]int, _ *int) { s.Type = -1 }},
		{"board does not match the size", func(s *ReversiSetting, _ *[]int, _ *int) { s.MasuCnt = 6 }},
		{"unknown stone", func(_ *ReversiSetting, b *[]int, _ *int) { (*b)[0] = 3 }},
		{"negative stone", func(_ *ReversiSetting, b *[]int, _ *int) { (*b)[0] = -1 }},
		{"empty center", func(_ *ReversiSetting, b *[]int, _ *int) { (*b)[27] = REVERSI_STS_NONE }},
		{"invalid turn", func(_ *ReversiSetting, _ *[]int, turn *int) { *turn = 0 }},
		{"the CPU's turn", func(s *ReversiSetting, _ *[]int, _ *int) { s.Mode = DEF_MODE_ONE }},
		{"no legal move", func(_ *ReversiSetting, b *[]int, _ *int) {
			for i := range *b {
				(*b)[i] = REVERSI_STS_BLACK
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setting, board, turn := NewReversiSetting(), startBoard(8), REVERSI_STS_WHITE
			setting.Mode = DEF_MODE_TWO
			if _, err := RestoreReversiPlay(setting, board, turn); err != nil {
				t.Fatalf("valid state: %v", err)
			}
			tt.change(setting, &board, &turn)
			if game, err := RestoreReversiPlay(setting, board, turn); err == nil || game != nil {
				t.Errorf("RestoreReversiPlay() = (%v, %v), want an error", game, err)
			}
		})
	}
}

// TestRestoreSurvivesUnreachableBoards restores boards that no real game can
// reach, as an edited save can contain, and plays on every square.
func TestRestoreSurvivesUnreachableBoards(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	restored := 0
	for i := 0; i < 200; i++ {
		setting := NewReversiSetting()
		size := DEF_MASU_CNT_6_VAL + rng.Intn(DEF_MASU_CNT_MAX_VAL-DEF_MASU_CNT_6_VAL+1)
		if i%3 != 0 { // Keep most boards small: large ones are slow to play.
			size = DEF_MASU_CNT_6_VAL + rng.Intn(4)
		}
		setting.MasuCnt = size
		setting.Mode = rng.Intn(2)
		setting.Type = rng.Intn(4)
		setting.Player = 1 + rng.Intn(2)
		board, empty := make([]int, size*size), rng.Float64()
		for square := range board {
			if rng.Float64() >= empty {
				board[square] = 1 + rng.Intn(2)
			}
		}
		for square, stone := range startBoard(size) {
			if stone != REVERSI_STS_NONE && board[square] == REVERSI_STS_NONE {
				board[square] = stone
			}
		}
		game, err := RestoreReversiPlay(setting, board, setting.GetmPlayer())
		if err != nil {
			continue
		}
		restored++
		for square := range board {
			game.Play(square/size, square%size)
			game.TakeEvents()
		}
	}
	if restored < 100 {
		t.Fatalf("only %d of 200 boards were restored, too few to prove anything", restored)
	}
}

func TestBoardRoundTrip(t *testing.T) {
	game := NewReversiPlay()
	game.Setting.Mode = DEF_MODE_TWO
	game.Reset()
	game.Play(2, 4)
	copied, err := RestoreReversiPlay(game.GetmSetting(), game.Board(), game.GetmCurColor())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(copied.Board(), game.Board()) || copied.CurColor != REVERSI_STS_WHITE {
		t.Error("the restored game differs from the original")
	}
	if len(copied.Events) != 0 {
		t.Errorf("restoring recorded %d events, want none", len(copied.Events))
	}
}

func TestContinue(t *testing.T) {
	newGame := func() *ReversiPlay {
		game := NewReversiPlay()
		game.Setting.Mode = DEF_MODE_TWO
		game.Setting.GameSpd = DEF_GAME_SPD_FAST
		game.Reset()
		game.Play(2, 4)
		game.TakeEvents()
		return game
	}

	game := newGame()
	setting := *game.Setting
	// The delays follow from the speed, whatever the page sends.
	setting.Assist, setting.GameSpd, setting.EndAnim = DEF_ASSIST_OFF, DEF_GAME_SPD_SLOW, DEF_END_ANIM_OFF
	if !game.Continue(&setting) {
		t.Fatal("the game does not continue with other hints, speed and end animation")
	}
	want := setting
	want.PlayCpuInterVal, want.PlayDrawInterVal = DEF_GAME_SPD_SLOW_VAL2, DEF_GAME_SPD_SLOW_VAL
	want.EndDrawInterVal = endDrawInterval(DEF_GAME_SPD_SLOW_END, setting.MasuCnt)
	if *game.Setting != want {
		t.Errorf("setting = %+v, want %+v", *game.Setting, want)
	}
	if len(game.Moves()) != 1 || len(game.TakeEvents()) == 0 {
		t.Error("the game was not drawn with its move")
	}

	refuse := func(name string, game *ReversiPlay, change func(*ReversiSetting)) {
		before := *game.Setting
		setting := before
		setting.Assist = DEF_ASSIST_OFF
		change(&setting)
		if game.Continue(&setting) {
			t.Errorf("%s: the game continues", name)
		}
		if *game.Setting != before || len(game.TakeEvents()) != 0 {
			t.Errorf("%s: a refused setting changed the game", name)
		}
	}
	refuse("mode", newGame(), func(s *ReversiSetting) { s.Mode = DEF_MODE_ONE })
	refuse("type", newGame(), func(s *ReversiSetting) { s.Type = DEF_TYPE_HARD })
	refuse("player", newGame(), func(s *ReversiSetting) { s.Player = REVERSI_STS_WHITE })
	refuse("size", newGame(), func(s *ReversiSetting) { s.MasuCnt = 10 })
	ended := newGame()
	ended.GameEndSts = 1
	refuse("ended", ended, func(*ReversiSetting) {})
}
