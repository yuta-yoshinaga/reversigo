package domain

import "fmt"

// ReversiSetting holds the settings of a game.
type ReversiSetting struct {
	Mode             int    // the game mode, DEF_MODE_ONE or DEF_MODE_TWO
	Type             int    // the level of the CPU, one of the DEF_TYPE values
	Player           int    // the player's color against the CPU
	Assist           int    // whether to mark the legal moves, DEF_ASSIST_ON or DEF_ASSIST_OFF
	GameSpd          int    // the game speed, one of the DEF_GAME_SPD values without a VAL suffix
	EndAnim          int    // whether to show the end animation, DEF_END_ANIM_ON or DEF_END_ANIM_OFF
	MasuCntMenu      int    // the position of MasuCnt in the menu of the page
	MasuCnt          int    // the number of squares on each side of the board
	PlayCpuInterVal  int    // the delay before the CPU moves, in milliseconds
	PlayDrawInterVal int    // the delay before each changed square is drawn, in milliseconds
	EndDrawInterVal  int    // the delay between the steps of the end animation, in milliseconds
	EndInterVal      int    // the delay before the end animation starts, in milliseconds
	PlayerColor1     string // the color of the black stones on the page
	PlayerColor2     string // the color of the white stones on the page
	BackGroundColor  string // the color of the board on the page
	BorderColor      string // the color of the lines on the page
}

// NewReversiSetting returns the default settings.
func NewReversiSetting() *ReversiSetting {
	r := new(ReversiSetting)
	r.Reset()
	return r
}

// Validate returns an error if a color is longer than 64 bytes, or if Mode,
// Type, Player, Assist, GameSpd, EndAnim or MasuCnt has a value that the game
// does not support. It does not check the other fields.
func (r ReversiSetting) Validate() error {
	for _, color := range []struct {
		name  string
		value string
	}{{"PlayerColor1", r.PlayerColor1}, {"PlayerColor2", r.PlayerColor2}, {"BackGroundColor", r.BackGroundColor}, {"BorderColor", r.BorderColor}} {
		if len(color.value) > 64 {
			return fmt.Errorf("%s length %d exceeds maximum 64 bytes", color.name, len(color.value))
		}
	}
	if r.Mode != DEF_MODE_ONE && r.Mode != DEF_MODE_TWO {
		return fmt.Errorf("invalid Mode value %d", r.Mode)
	}
	if r.Player != REVERSI_STS_BLACK && r.Player != REVERSI_STS_WHITE {
		return fmt.Errorf("invalid Player value %d", r.Player)
	}
	for _, field := range []struct {
		name            string
		value, min, max int
	}{
		{"Type", r.Type, DEF_TYPE_EASY, DEF_TYPE_FAIR},
		{"Assist", r.Assist, DEF_ASSIST_OFF, DEF_ASSIST_ON},
		{"GameSpd", r.GameSpd, DEF_GAME_SPD_FAST, DEF_GAME_SPD_SLOW},
		{"EndAnim", r.EndAnim, DEF_END_ANIM_OFF, DEF_END_ANIM_ON},
	} {
		if field.value < field.min || field.value > field.max {
			return fmt.Errorf("invalid %s value %d", field.name, field.value)
		}
	}
	if r.MasuCnt < DEF_MASU_CNT_6_VAL || r.MasuCnt > DEF_MASU_CNT_MAX_VAL {
		return fmt.Errorf("MasuCnt %d is outside the allowed range %d-%d", r.MasuCnt, DEF_MASU_CNT_6_VAL, DEF_MASU_CNT_MAX_VAL)
	}
	return nil
}

// GetmMode returns the game mode, DEF_MODE_ONE or DEF_MODE_TWO.
func (r ReversiSetting) GetmMode() int {
	return r.Mode
}

// GetmType returns the level of the CPU, one of the DEF_TYPE values.
func (r ReversiSetting) GetmType() int {
	return r.Type
}

// GetmPlayer returns the player's color against the CPU.
func (r ReversiSetting) GetmPlayer() int {
	return r.Player
}

// GetmAssist returns whether to mark the legal moves, DEF_ASSIST_ON or
// DEF_ASSIST_OFF.
func (r ReversiSetting) GetmAssist() int {
	return r.Assist
}

// GetmGameSpd returns the game speed, one of the DEF_GAME_SPD values without a
// VAL suffix.
func (r ReversiSetting) GetmGameSpd() int {
	return r.GameSpd
}

// GetmEndAnim returns whether to show the end animation, DEF_END_ANIM_ON or
// DEF_END_ANIM_OFF.
func (r ReversiSetting) GetmEndAnim() int {
	return r.EndAnim
}

// GetmMasuCnt returns the number of squares on each side of the board.
func (r ReversiSetting) GetmMasuCnt() int {
	return r.MasuCnt
}

// GetmPlayCpuInterVal returns the delay before the CPU moves, in milliseconds.
func (r ReversiSetting) GetmPlayCpuInterVal() int {
	return r.PlayCpuInterVal
}

// SetmPlayCpuInterVal sets the delay before the CPU moves, in milliseconds.
func (r *ReversiSetting) SetmPlayCpuInterVal(mPlayCpuInterVal int) {
	r.PlayCpuInterVal = mPlayCpuInterVal
}

// GetmPlayDrawInterVal returns the delay before each changed square is drawn,
// in milliseconds.
func (r ReversiSetting) GetmPlayDrawInterVal() int {
	return r.PlayDrawInterVal
}

// SetmPlayDrawInterVal sets the delay before each changed square is drawn, in
// milliseconds.
func (r *ReversiSetting) SetmPlayDrawInterVal(mPlayDrawInterVal int) {
	r.PlayDrawInterVal = mPlayDrawInterVal
}

// GetmEndDrawInterVal returns the delay between the steps of the end
// animation, in milliseconds.
func (r ReversiSetting) GetmEndDrawInterVal() int {
	return r.EndDrawInterVal
}

// GetmEndInterVal returns the delay before the end animation starts, in
// milliseconds.
func (r ReversiSetting) GetmEndInterVal() int {
	return r.EndInterVal
}

// Reset restores the default settings.
func (r *ReversiSetting) Reset() {
	r.Mode = DEF_MODE_ONE
	r.Type = DEF_TYPE_NOR
	r.Player = REVERSI_STS_BLACK
	r.Assist = DEF_ASSIST_ON
	r.GameSpd = DEF_GAME_SPD_MID
	r.EndAnim = DEF_END_ANIM_ON
	r.MasuCntMenu = DEF_MASU_CNT_8
	r.MasuCnt = DEF_MASU_CNT_8_VAL
	r.PlayCpuInterVal = DEF_GAME_SPD_MID_VAL2
	r.PlayDrawInterVal = DEF_GAME_SPD_MID_VAL
	r.EndDrawInterVal = endDrawInterval(DEF_GAME_SPD_MID_END, r.MasuCnt)
	r.EndInterVal = 500
	r.PlayerColor1 = "#000000"
	r.PlayerColor2 = "#FFFFFF"
	r.BackGroundColor = "#00FF00"
	r.BorderColor = "#000000"
}

// Copy copies all settings from s.
func (r *ReversiSetting) Copy(s *ReversiSetting) {
	r.Mode = s.Mode
	r.Type = s.Type
	r.Player = s.Player
	r.Assist = s.Assist
	r.GameSpd = s.GameSpd
	r.EndAnim = s.EndAnim
	r.MasuCntMenu = s.MasuCntMenu
	r.MasuCnt = s.MasuCnt
	r.PlayCpuInterVal = s.PlayCpuInterVal
	r.PlayDrawInterVal = s.PlayDrawInterVal
	r.EndDrawInterVal = s.EndDrawInterVal
	r.EndInterVal = s.EndInterVal
	r.PlayerColor1 = s.PlayerColor1
	r.PlayerColor2 = s.PlayerColor2
	r.BackGroundColor = s.BackGroundColor
	r.BorderColor = s.BorderColor
}
