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
		{"invalid setting", func(s *ReversiSetting, _ *[]int, _ *int) { s.SetmMode(5) }},
		{"invalid type", func(s *ReversiSetting, _ *[]int, _ *int) { s.SetmType(3) }},
		{"negative type", func(s *ReversiSetting, _ *[]int, _ *int) { s.SetmType(-1) }},
		{"board does not match the size", func(s *ReversiSetting, _ *[]int, _ *int) { s.SetmMasuCnt(6) }},
		{"unknown stone", func(_ *ReversiSetting, b *[]int, _ *int) { (*b)[0] = 3 }},
		{"negative stone", func(_ *ReversiSetting, b *[]int, _ *int) { (*b)[0] = -1 }},
		{"empty center", func(_ *ReversiSetting, b *[]int, _ *int) { (*b)[27] = REVERSI_STS_NONE }},
		{"invalid turn", func(_ *ReversiSetting, _ *[]int, turn *int) { *turn = 0 }},
		{"the CPU's turn", func(s *ReversiSetting, _ *[]int, _ *int) { s.SetmMode(DEF_MODE_ONE) }},
		{"no legal move", func(_ *ReversiSetting, b *[]int, _ *int) {
			for i := range *b {
				(*b)[i] = REVERSI_STS_BLACK
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setting, board, turn := NewReversiSetting(), startBoard(8), REVERSI_STS_WHITE
			setting.SetmMode(DEF_MODE_TWO)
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
		setting.SetmMasuCnt(size)
		setting.SetmMode(rng.Intn(2))
		setting.SetmType(rng.Intn(3))
		setting.SetmPlayer(1 + rng.Intn(2))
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
	game.Setting.SetmMode(DEF_MODE_TWO)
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
