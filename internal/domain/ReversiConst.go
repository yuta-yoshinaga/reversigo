package domain

// DEF_MODE_ONE is the mode for one player against the CPU.
var DEF_MODE_ONE int = 0

// DEF_MODE_TWO is the mode for two players.
var DEF_MODE_TWO int = 1

// DEF_TYPE_EASY is the weak CPU, which moves at random.
var DEF_TYPE_EASY int = 0

// DEF_TYPE_NOR is the normal CPU, which prefers good squares.
var DEF_TYPE_NOR int = 1

// DEF_TYPE_HARD is the strong CPU, which looks ahead.
var DEF_TYPE_HARD int = 2

// DEF_TYPE_FAIR is the CPU between DEF_TYPE_NOR and DEF_TYPE_HARD, which looks
// ahead less far than the strong one. It was added last, and the other levels
// kept their values, because players have records and settings with them.
var DEF_TYPE_FAIR int = 3

// DEF_ASSIST_OFF is the setting that hides the legal moves.
var DEF_ASSIST_OFF int = 0

// DEF_ASSIST_ON is the setting that marks the legal moves.
var DEF_ASSIST_ON int = 1

// DEF_GAME_SPD_FAST is the fast game speed.
var DEF_GAME_SPD_FAST int = 0

// DEF_GAME_SPD_MID is the normal game speed.
var DEF_GAME_SPD_MID int = 1

// DEF_GAME_SPD_SLOW is the slow game speed.
var DEF_GAME_SPD_SLOW int = 2

// DEF_GAME_SPD_FAST_VAL is the PlayDrawInterVal of the fast speed.
var DEF_GAME_SPD_FAST_VAL int = 0

// DEF_GAME_SPD_MID_VAL is the PlayDrawInterVal of the normal speed.
var DEF_GAME_SPD_MID_VAL int = 50

// DEF_GAME_SPD_SLOW_VAL is the PlayDrawInterVal of the slow speed.
var DEF_GAME_SPD_SLOW_VAL int = 100

// DEF_GAME_SPD_FAST_VAL2 is the PlayCpuInterVal of the fast speed.
var DEF_GAME_SPD_FAST_VAL2 int = 0

// DEF_GAME_SPD_MID_VAL2 is the PlayCpuInterVal of the normal speed.
var DEF_GAME_SPD_MID_VAL2 int = 500

// DEF_GAME_SPD_SLOW_VAL2 is the PlayCpuInterVal of the slow speed.
var DEF_GAME_SPD_SLOW_VAL2 int = 1000

// DEF_GAME_SPD_FAST_END is the longest time for sorting the stones after the end
// at the fast speed, in milliseconds.
var DEF_GAME_SPD_FAST_END int = 1000

// DEF_GAME_SPD_MID_END is like DEF_GAME_SPD_FAST_END for the normal speed.
var DEF_GAME_SPD_MID_END int = 3000

// DEF_GAME_SPD_SLOW_END is like DEF_GAME_SPD_FAST_END for the slow speed.
var DEF_GAME_SPD_SLOW_END int = 6000

// DEF_END_ANIM_OFF is the setting that skips the end animation.
var DEF_END_ANIM_OFF int = 0

// DEF_END_ANIM_ON is the setting that shows the end animation.
var DEF_END_ANIM_ON int = 1

// DEF_MASU_CNT_6 is the menu position of a board with 6 squares on each side.
var DEF_MASU_CNT_6 int = 0

// DEF_MASU_CNT_8 is the menu position of a board with 8 squares on each side.
var DEF_MASU_CNT_8 int = 1

// DEF_MASU_CNT_10 is the menu position of a board with 10 squares on each
// side.
var DEF_MASU_CNT_10 int = 2

// DEF_MASU_CNT_12 is the menu position of a board with 12 squares on each
// side.
var DEF_MASU_CNT_12 int = 3

// DEF_MASU_CNT_14 is the menu position of a board with 14 squares on each
// side.
var DEF_MASU_CNT_14 int = 4

// DEF_MASU_CNT_16 is the menu position of a board with 16 squares on each
// side.
var DEF_MASU_CNT_16 int = 5

// DEF_MASU_CNT_18 stands for a board with 18 squares on each side, which the
// menu of the page does not offer.
var DEF_MASU_CNT_18 int = 6

// DEF_MASU_CNT_20 stands for a board with 20 squares on each side, which the
// menu of the page does not offer.
var DEF_MASU_CNT_20 int = 7

// DEF_MASU_CNT_6_VAL is the number of squares on each side of a 6x6 board.
var DEF_MASU_CNT_6_VAL int = 6

// DEF_MASU_CNT_8_VAL is the number of squares on each side of a 8x8 board.
var DEF_MASU_CNT_8_VAL int = 8

// DEF_MASU_CNT_10_VAL is the number of squares on each side of a 10x10 board.
var DEF_MASU_CNT_10_VAL int = 10

// DEF_MASU_CNT_12_VAL is the number of squares on each side of a 12x12 board.
var DEF_MASU_CNT_12_VAL int = 12

// DEF_MASU_CNT_14_VAL is the number of squares on each side of a 14x14 board.
var DEF_MASU_CNT_14_VAL int = 14

// DEF_MASU_CNT_16_VAL is the number of squares on each side of a 16x16 board.
var DEF_MASU_CNT_16_VAL int = 16

// DEF_MASU_CNT_18_VAL is the number of squares on each side of a 18x18 board.
var DEF_MASU_CNT_18_VAL int = 18

// DEF_MASU_CNT_20_VAL is the number of squares on each side of a 20x20 board.
var DEF_MASU_CNT_20_VAL int = 20

// DEF_MASU_CNT_MAX_VAL is the largest number of squares on each side.
var DEF_MASU_CNT_MAX_VAL int = DEF_MASU_CNT_20_VAL

// REVERSI_STS_NONE is an empty square.
var REVERSI_STS_NONE int = 0

// REVERSI_STS_BLACK is a black stone, or the color Black.
var REVERSI_STS_BLACK int = 1

// REVERSI_STS_WHITE is a white stone, or the color White.
var REVERSI_STS_WHITE int = 2

// LC_MSG_DRAW is the message that draws one square. It does the same as
// LC_MSG_DRAW_INFO.
var LC_MSG_DRAW int = 0

// LC_MSG_DRAW_INFO is the message that draws one square with its legal-move
// mark.
var LC_MSG_DRAW_INFO int = 2

// LC_MSG_ERASE_INFO is the message that draws one square without its legal-
// move mark.
var LC_MSG_ERASE_INFO int = 3

// LC_MSG_DRAW_ALL is the message that draws all squares. It does the same as
// LC_MSG_DRAW_INFO_ALL.
var LC_MSG_DRAW_ALL int = 4

// LC_MSG_ERASE_ALL is the message that draws all squares as empty.
var LC_MSG_ERASE_ALL int = 5

// LC_MSG_DRAW_INFO_ALL is the message that draws all squares with the legal-
// move marks.
var LC_MSG_DRAW_INFO_ALL int = 6

// LC_MSG_ERASE_INFO_ALL is the message that draws all squares without the
// legal-move marks.
var LC_MSG_ERASE_INFO_ALL int = 7

// LC_MSG_DRAW_END is the message that lets the player move again.
var LC_MSG_DRAW_END int = 8

// LC_MSG_CUR_COL is the message that shows whose turn it is or which color the
// player has.
var LC_MSG_CUR_COL int = 9

// LC_MSG_CUR_COL_ERASE is the message that clears the text of LC_MSG_CUR_COL.
var LC_MSG_CUR_COL_ERASE int = 10

// LC_MSG_CUR_STS is the message that shows the number of stones.
var LC_MSG_CUR_STS int = 11

// LC_MSG_CUR_STS_ERASE is the message that clears the text of LC_MSG_CUR_STS.
var LC_MSG_CUR_STS_ERASE int = 12

// LC_MSG_DRAW_ALL_RESET is a message that has no effect.
var LC_MSG_DRAW_ALL_RESET int = 14
