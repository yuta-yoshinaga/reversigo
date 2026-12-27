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
// Player or MasuCnt has a value that the game does not support. It does not
// check the other fields.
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
	if r.MasuCnt < DEF_MASU_CNT_6_VAL || r.MasuCnt > DEF_MASU_CNT_MAX_VAL {
		return fmt.Errorf("MasuCnt %d is outside the allowed range %d-%d", r.MasuCnt, DEF_MASU_CNT_6_VAL, DEF_MASU_CNT_MAX_VAL)
	}
	return nil
}

// GetmMode returns the game mode, DEF_MODE_ONE or DEF_MODE_TWO.
func (r ReversiSetting) GetmMode() int {
	return r.Mode
}

// SetmMode sets the game mode, DEF_MODE_ONE or DEF_MODE_TWO.
func (r *ReversiSetting) SetmMode(mMode int) {
	r.Mode = mMode
}

// GetmType returns the level of the CPU, one of the DEF_TYPE values.
func (r ReversiSetting) GetmType() int {
	return r.Type
}

// SetmType sets the level of the CPU, one of the DEF_TYPE values.
func (r *ReversiSetting) SetmType(mType int) {
	r.Type = mType
}

// GetmPlayer returns the player's color against the CPU.
func (r ReversiSetting) GetmPlayer() int {
	return r.Player
}

// SetmPlayer sets the player's color against the CPU.
func (r *ReversiSetting) SetmPlayer(mPlayer int) {
	r.Player = mPlayer
}

// GetmAssist returns whether to mark the legal moves, DEF_ASSIST_ON or
// DEF_ASSIST_OFF.
func (r ReversiSetting) GetmAssist() int {
	return r.Assist
}

// SetmAssist sets whether to mark the legal moves, DEF_ASSIST_ON or
// DEF_ASSIST_OFF.
func (r *ReversiSetting) SetmAssist(mAssist int) {
	r.Assist = mAssist
}

// GetmGameSpd returns the game speed, one of the DEF_GAME_SPD values without a
// VAL suffix.
func (r ReversiSetting) GetmGameSpd() int {
	return r.GameSpd
}

// SetmGameSpd sets the game speed, one of the DEF_GAME_SPD values without a
// VAL suffix.
func (r *ReversiSetting) SetmGameSpd(mGameSpd int) {
	r.GameSpd = mGameSpd
}

// GetmEndAnim returns whether to show the end animation, DEF_END_ANIM_ON or
// DEF_END_ANIM_OFF.
func (r ReversiSetting) GetmEndAnim() int {
	return r.EndAnim
}

// SetmEndAnim sets whether to show the end animation, DEF_END_ANIM_ON or
// DEF_END_ANIM_OFF.
func (r *ReversiSetting) SetmEndAnim(mEndAnim int) {
	r.EndAnim = mEndAnim
}

// GetmMasuCntMenu returns the position of MasuCnt in the menu of the page.
func (r ReversiSetting) GetmMasuCntMenu() int {
	return r.MasuCntMenu
}

// SetmMasuCntMenu sets the position of MasuCnt in the menu of the page.
func (r *ReversiSetting) SetmMasuCntMenu(mMasuCntMenu int) {
	r.MasuCntMenu = mMasuCntMenu
}

// GetmMasuCnt returns the number of squares on each side of the board.
func (r ReversiSetting) GetmMasuCnt() int {
	return r.MasuCnt
}

// SetmMasuCnt sets the number of squares on each side of the board.
func (r *ReversiSetting) SetmMasuCnt(mMasuCnt int) {
	r.MasuCnt = mMasuCnt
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

// SetmEndDrawInterVal sets the delay between the steps of the end animation,
// in milliseconds.
func (r *ReversiSetting) SetmEndDrawInterVal(mEndDrawInterVal int) {
	r.EndDrawInterVal = mEndDrawInterVal
}

// GetmEndInterVal returns the delay before the end animation starts, in
// milliseconds.
func (r ReversiSetting) GetmEndInterVal() int {
	return r.EndInterVal
}

// SetmEndInterVal sets the delay before the end animation starts, in
// milliseconds.
func (r *ReversiSetting) SetmEndInterVal(mEndInterVal int) {
	r.EndInterVal = mEndInterVal
}

// GetmPlayerColor1 returns the color of the black stones on the page.
func (r ReversiSetting) GetmPlayerColor1() string {
	return r.PlayerColor1
}

// SetmPlayerColor1 sets the color of the black stones on the page.
func (r *ReversiSetting) SetmPlayerColor1(mPlayerColor1 string) {
	r.PlayerColor1 = mPlayerColor1
}

// GetmPlayerColor2 returns the color of the white stones on the page.
func (r ReversiSetting) GetmPlayerColor2() string {
	return r.PlayerColor2
}

// SetmPlayerColor2 sets the color of the white stones on the page.
func (r *ReversiSetting) SetmPlayerColor2(mPlayerColor2 string) {
	r.PlayerColor2 = mPlayerColor2
}

// GetmBackGroundColor returns the color of the board on the page.
func (r ReversiSetting) GetmBackGroundColor() string {
	return r.BackGroundColor
}

// SetmBackGroundColor sets the color of the board on the page.
func (r *ReversiSetting) SetmBackGroundColor(mBackGroundColor string) {
	r.BackGroundColor = mBackGroundColor
}

// GetmBorderColor returns the color of the lines on the page.
func (r ReversiSetting) GetmBorderColor() string {
	return r.BorderColor
}

// SetmBorderColor sets the color of the lines on the page.
func (r *ReversiSetting) SetmBorderColor(mBorderColor string) {
	r.BorderColor = mBorderColor
}

// Reset restores the default settings.
func (r *ReversiSetting) Reset() {
	r.Mode = DEF_MODE_ONE                     // 現在のモード
	r.Type = DEF_TYPE_HARD                    // 現在のタイプ
	r.Player = REVERSI_STS_BLACK              // プレイヤーの色
	r.Assist = DEF_ASSIST_ON                  // アシスト
	r.GameSpd = DEF_GAME_SPD_MID              // ゲームスピード
	r.EndAnim = DEF_END_ANIM_ON               // ゲーム終了アニメーション
	r.MasuCntMenu = DEF_MASU_CNT_8            // マスの数
	r.MasuCnt = DEF_MASU_CNT_8_VAL            // マスの数
	r.PlayCpuInterVal = DEF_GAME_SPD_MID_VAL2 // CPU対戦時のインターバル(msec)
	r.PlayDrawInterVal = DEF_GAME_SPD_MID_VAL // 描画のインターバル(msec)
	r.EndDrawInterVal = 100                   // 終了アニメーション描画のインターバル(msec)
	r.EndInterVal = 500                       // 終了アニメーションのインターバル(msec)
	r.PlayerColor1 = "#000000"                // プレイヤー1の色
	r.PlayerColor2 = "#FFFFFF"                // プレイヤー2の色
	r.BackGroundColor = "#00FF00"             // 背景の色
	r.BorderColor = "#000000"                 // 枠線の色
}

// Copy copies all settings from s.
func (r *ReversiSetting) Copy(s *ReversiSetting) {
	r.Mode = s.Mode                         // 現在のモード
	r.Type = s.Type                         // 現在のタイプ
	r.Player = s.Player                     // プレイヤーの色
	r.Assist = s.Assist                     // アシスト
	r.GameSpd = s.GameSpd                   // ゲームスピード
	r.EndAnim = s.EndAnim                   // ゲーム終了アニメーション
	r.MasuCntMenu = s.MasuCntMenu           // マスの数
	r.MasuCnt = s.MasuCnt                   // マスの数
	r.PlayCpuInterVal = s.PlayCpuInterVal   // CPU対戦時のインターバル(msec)
	r.PlayDrawInterVal = s.PlayDrawInterVal // 描画のインターバル(msec)
	r.EndDrawInterVal = s.EndDrawInterVal   // 終了アニメーション描画のインターバル(msec)
	r.EndInterVal = s.EndInterVal           // 終了アニメーションのインターバル(msec)
	r.PlayerColor1 = s.PlayerColor1         // プレイヤー1の色
	r.PlayerColor2 = s.PlayerColor2         // プレイヤー2の色
	r.BackGroundColor = s.BackGroundColor   // 背景の色
	r.BorderColor = s.BorderColor           // 枠線の色
}
