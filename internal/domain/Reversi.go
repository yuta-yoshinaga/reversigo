package domain

// Reversi holds a board and applies the rules to it. Squares are given as row
// y and column x, both counted from 0. Colors are REVERSI_STS_BLACK and
// REVERSI_STS_WHITE. The getters return the slices of the board itself, not
// copies.
type Reversi struct {
	MasuSts       [][]int           // the stones on the board, by row and column
	MasuStsOld    [][]int           // the board before the last move
	MasuStsEnaB   [][]int           // the squares where Black can play, with the values of GetMasuStsEna
	MasuStsCntB   [][]int           // how many stones Black would capture on each square
	MasuPointB    []*ReversiPoint   // the squares where Black can play, as a list
	MasuPointCntB int               // the number of valid entries in MasuPointB
	MasuBetCntB   int               // the number of black stones
	MasuStsEnaW   [][]int           // the squares where White can play, with the values of GetMasuStsEna
	MasuStsCntW   [][]int           // how many stones White would capture on each square
	MasuPointW    []*ReversiPoint   // the squares where White can play, as a list
	MasuPointCntW int               // the number of valid entries in MasuPointW
	MasuBetCntW   int               // the number of white stones
	MasuCnt       int               // the number of squares on each side of the board
	MasuCntMax    int               // the largest supported number of squares on each side
	MasuHist      []*ReversiHistory // the moves of the game
	MasuHistCur   int               // the number of valid entries in MasuHist
}

// NewReversi returns a board with masuCnt squares on each side and the four
// starting stones. SetMasuCnt can change the size up to masuMax.
func NewReversi(masuCnt int, masuMax int) *Reversi {
	r := new(Reversi)
	r.MasuCnt = masuCnt
	r.MasuCntMax = masuMax

	r.MasuSts = make([][]int, r.MasuCntMax)
	r.MasuStsOld = make([][]int, r.MasuCntMax)
	r.MasuStsEnaB = make([][]int, r.MasuCntMax)
	r.MasuStsCntB = make([][]int, r.MasuCntMax)
	for i := 0; i < r.MasuCntMax; i++ {
		r.MasuSts[i] = make([]int, r.MasuCntMax)
		r.MasuStsOld[i] = make([]int, r.MasuCntMax)
		r.MasuStsEnaB[i] = make([]int, r.MasuCntMax)
		r.MasuStsCntB[i] = make([]int, r.MasuCntMax)
	}
	r.MasuPointB = make([]*ReversiPoint, r.MasuCntMax*r.MasuCntMax)
	for i := 0; i < (r.MasuCntMax * r.MasuCntMax); i++ {
		r.MasuPointB[i] = NewReversiPoint()
	}
	r.MasuPointCntB = 0
	r.MasuStsEnaW = make([][]int, r.MasuCntMax)
	r.MasuStsCntW = make([][]int, r.MasuCntMax)
	for i := 0; i < r.MasuCntMax; i++ {
		r.MasuStsEnaW[i] = make([]int, r.MasuCntMax)
		r.MasuStsCntW[i] = make([]int, r.MasuCntMax)
	}
	r.MasuPointW = make([]*ReversiPoint, r.MasuCntMax*r.MasuCntMax)
	for i := 0; i < (r.MasuCntMax * r.MasuCntMax); i++ {
		r.MasuPointW[i] = NewReversiPoint()
	}
	r.MasuPointCntW = 0
	r.MasuBetCntB = 0
	r.MasuBetCntW = 0
	r.MasuHist = make([]*ReversiHistory, r.MasuCntMax*r.MasuCntMax)
	for i := 0; i < (r.MasuCntMax * r.MasuCntMax); i++ {
		r.MasuHist[i] = NewReversiHistory()
	}
	r.MasuHistCur = 0
	for i := 0; i < r.MasuCntMax; i++ {
		copy(r.MasuStsOld[i], r.MasuSts[i])
	}
	r.Reset()
	return r
}

// GetmMasuSts returns the stones on the board, by row and column.
func (r Reversi) GetmMasuSts() [][]int {
	return r.MasuSts
}

// SetmMasuSts sets the stones on the board, by row and column.
func (r *Reversi) SetmMasuSts(mMasuSts [][]int) {
	r.MasuSts = mMasuSts
}

// GetmMasuStsOld returns the board before the last move.
func (r Reversi) GetmMasuStsOld() [][]int {
	return r.MasuStsOld
}

// SetmMasuStsOld sets the board before the last move.
func (r *Reversi) SetmMasuStsOld(mMasuStsOld [][]int) {
	r.MasuStsOld = mMasuStsOld
}

// GetmMasuStsEnaB returns the squares where Black can play, with the values of
// GetMasuStsEna.
func (r Reversi) GetmMasuStsEnaB() [][]int {
	return r.MasuStsEnaB
}

// SetmMasuStsEnaB sets the squares where Black can play, with the values of
// GetMasuStsEna.
func (r *Reversi) SetmMasuStsEnaB(mMasuStsEnaB [][]int) {
	r.MasuStsEnaB = mMasuStsEnaB
}

// GetmMasuStsCntB returns how many stones Black would capture on each square.
func (r Reversi) GetmMasuStsCntB() [][]int {
	return r.MasuStsCntB
}

// SetmMasuStsCntB sets how many stones Black would capture on each square.
func (r *Reversi) SetmMasuStsCntB(mMasuStsCntB [][]int) {
	r.MasuStsCntB = mMasuStsCntB
}

// GetmMasuPointB returns the squares where Black can play, as a list.
func (r Reversi) GetmMasuPointB() []*ReversiPoint {
	return r.MasuPointB
}

// SetmMasuPointB sets the squares where Black can play, as a list.
func (r *Reversi) SetmMasuPointB(mMasuPointB []*ReversiPoint) {
	r.MasuPointB = mMasuPointB
}

// GetmMasuPointCntB returns the number of valid entries in MasuPointB.
func (r Reversi) GetmMasuPointCntB() int {
	return r.MasuPointCntB
}

// SetmMasuPointCntB sets the number of valid entries in MasuPointB.
func (r *Reversi) SetmMasuPointCntB(mMasuPointCntB int) {
	r.MasuPointCntB = mMasuPointCntB
}

// GetmMasuBetCntB returns the number of black stones.
func (r Reversi) GetmMasuBetCntB() int {
	return r.MasuBetCntB
}

// SetmMasuBetCntB sets the number of black stones.
func (r *Reversi) SetmMasuBetCntB(mMasuBetCntB int) {
	r.MasuBetCntB = mMasuBetCntB
}

// GetmMasuStsEnaW returns the squares where White can play, with the values of
// GetMasuStsEna.
func (r Reversi) GetmMasuStsEnaW() [][]int {
	return r.MasuStsEnaW
}

// SetmMasuStsEnaW sets the squares where White can play, with the values of
// GetMasuStsEna.
func (r *Reversi) SetmMasuStsEnaW(mMasuStsEnaW [][]int) {
	r.MasuStsEnaW = mMasuStsEnaW
}

// GetmMasuStsCntW returns how many stones White would capture on each square.
func (r Reversi) GetmMasuStsCntW() [][]int {
	return r.MasuStsCntW
}

// SetmMasuStsCntW sets how many stones White would capture on each square.
func (r *Reversi) SetmMasuStsCntW(mMasuStsCntW [][]int) {
	r.MasuStsCntW = mMasuStsCntW
}

// GetmMasuPointW returns the squares where White can play, as a list.
func (r Reversi) GetmMasuPointW() []*ReversiPoint {
	return r.MasuPointW
}

// SetmMasuPointW sets the squares where White can play, as a list.
func (r *Reversi) SetmMasuPointW(mMasuPointW []*ReversiPoint) {
	r.MasuPointW = mMasuPointW
}

// GetmMasuPointCntW returns the number of valid entries in MasuPointW.
func (r Reversi) GetmMasuPointCntW() int {
	return r.MasuPointCntW
}

// SetmMasuPointCntW sets the number of valid entries in MasuPointW.
func (r *Reversi) SetmMasuPointCntW(mMasuPointCntW int) {
	r.MasuPointCntW = mMasuPointCntW
}

// GetmMasuBetCntW returns the number of white stones.
func (r Reversi) GetmMasuBetCntW() int {
	return r.MasuBetCntW
}

// SetmMasuBetCntW sets the number of white stones.
func (r *Reversi) SetmMasuBetCntW(mMasuBetCntW int) {
	r.MasuBetCntW = mMasuBetCntW
}

// GetmMasuCnt returns the number of squares on each side of the board.
func (r Reversi) GetmMasuCnt() int {
	return r.MasuCnt
}

// SetmMasuCnt sets the number of squares on each side of the board. It does
// not reset the board; SetMasuCnt does.
func (r *Reversi) SetmMasuCnt(mMasuCnt int) {
	r.MasuCnt = mMasuCnt
}

// GetmMasuCntMax returns the largest supported number of squares on each side.
func (r Reversi) GetmMasuCntMax() int {
	return r.MasuCntMax
}

// SetmMasuCntMax sets the largest supported number of squares on each side.
func (r *Reversi) SetmMasuCntMax(mMasuCntMax int) {
	r.MasuCntMax = mMasuCntMax
}

// GetmMasuHist returns the moves of the game.
func (r Reversi) GetmMasuHist() []*ReversiHistory {
	return r.MasuHist
}

// SetmMasuHist sets the moves of the game.
func (r *Reversi) SetmMasuHist(mMasuHist []*ReversiHistory) {
	r.MasuHist = mMasuHist
}

// GetmMasuHistCur returns the number of valid entries in MasuHist.
func (r Reversi) GetmMasuHistCur() int {
	return r.MasuHistCur
}

// SetmMasuHistCur sets the number of valid entries in MasuHist.
func (r *Reversi) SetmMasuHistCur(mMasuHistCur int) {
	r.MasuHistCur = mMasuHistCur
}

// Reset puts the four starting stones on an empty board and forgets the moves.
func (r *Reversi) Reset() {
	for i := 0; i < r.MasuCnt; i++ {
		for j := 0; j < r.MasuCnt; j++ {
			r.MasuSts[i][j] = REVERSI_STS_NONE
		}
	}
	r.MasuSts[(r.MasuCnt>>1)-1][(r.MasuCnt>>1)-1] = REVERSI_STS_BLACK
	r.MasuSts[(r.MasuCnt>>1)-1][(r.MasuCnt >> 1)] = REVERSI_STS_WHITE
	r.MasuSts[(r.MasuCnt >> 1)][(r.MasuCnt>>1)-1] = REVERSI_STS_WHITE
	r.MasuSts[(r.MasuCnt >> 1)][(r.MasuCnt >> 1)] = REVERSI_STS_BLACK
	r.makeMasuSts(REVERSI_STS_BLACK)
	r.makeMasuSts(REVERSI_STS_WHITE)
	r.MasuHistCur = 0
	for i := 0; i < r.MasuCntMax; i++ {
		copy(r.MasuStsOld[i], r.MasuSts[i])
	}
}

// makeMasuSts finds the squares where color can play and counts the stones of
// both colors.
func (r *Reversi) makeMasuSts(color int) {
	var flg int
	var okflg int
	var cnt1 int
	var cnt2 int
	var count1 int
	var count2 int
	var countMax int
	var loop int
	for i := 0; i < r.MasuCnt; i++ {
		// 初期化
		for j := 0; j < r.MasuCnt; j++ {
			if color == REVERSI_STS_BLACK {
				r.MasuStsEnaB[i][j] = 0
				r.MasuStsCntB[i][j] = 0
			} else {
				r.MasuStsEnaW[i][j] = 0
				r.MasuStsCntW[i][j] = 0
			}
		}
	}

	loop = r.MasuCnt * r.MasuCnt
	for i := 0; i < loop; i++ {
		// 初期化
		if color == REVERSI_STS_BLACK {
			r.MasuPointB[i].SetX(0)
			r.MasuPointB[i].SetY(0)
		} else {
			r.MasuPointW[i].SetX(0)
			r.MasuPointW[i].SetY(0)
		}
	}
	if color == REVERSI_STS_BLACK {
		r.MasuPointCntB = 0
	} else {
		r.MasuPointCntW = 0
	}
	r.MasuBetCntB = 0
	r.MasuBetCntW = 0

	for i := 0; i < r.MasuCnt; i++ {
		for j := 0; j < r.MasuCnt; j++ {
			okflg = 0
			count2 = 0
			switch r.MasuSts[i][j] {
			case REVERSI_STS_NONE:
				// 何も置かれていないマスなら
				cnt1 = i
				count1 = 0
				flg = 0
				// *** 上方向を調べる *** //
				for (cnt1 > 0) && (r.MasuSts[cnt1-1][j] != REVERSI_STS_NONE && r.MasuSts[cnt1-1][j] != color) {
					flg = 1
					cnt1--
					count1++
				}
				if (cnt1 > 0) && (flg == 1) && (r.MasuSts[cnt1-1][j] == color) {
					okflg = 1
					count2 += count1
				}
				cnt1 = i
				count1 = 0
				flg = 0
				// *** 下方向を調べる *** //
				for (cnt1 < (r.MasuCnt - 1)) && (r.MasuSts[cnt1+1][j] != REVERSI_STS_NONE && r.MasuSts[cnt1+1][j] != color) {
					flg = 1
					cnt1++
					count1++
				}
				if (cnt1 < (r.MasuCnt - 1)) && (flg == 1) && (r.MasuSts[cnt1+1][j] == color) {
					okflg = 1
					count2 += count1
				}
				cnt2 = j
				count1 = 0
				flg = 0
				// *** 右方向を調べる *** //
				for (cnt2 < (r.MasuCnt - 1)) && (r.MasuSts[i][cnt2+1] != REVERSI_STS_NONE && r.MasuSts[i][cnt2+1] != color) {
					flg = 1
					cnt2++
					count1++
				}
				if (cnt2 < (r.MasuCnt - 1)) && (flg == 1) && (r.MasuSts[i][cnt2+1] == color) {
					okflg = 1
					count2 += count1
				}
				cnt2 = j
				count1 = 0
				flg = 0
				// *** 左方向を調べる *** //
				for (cnt2 > 0) && (r.MasuSts[i][cnt2-1] != REVERSI_STS_NONE && r.MasuSts[i][cnt2-1] != color) {
					flg = 1
					cnt2--
					count1++
				}
				if (cnt2 > 0) && (flg == 1) && (r.MasuSts[i][cnt2-1] == color) {
					okflg = 1
					count2 += count1
				}
				cnt2 = j
				cnt1 = i
				count1 = 0
				flg = 0
				// *** 右上方向を調べる *** //
				for ((cnt2 < (r.MasuCnt - 1)) && (cnt1 > 0)) && (r.MasuSts[cnt1-1][cnt2+1] != REVERSI_STS_NONE && r.MasuSts[cnt1-1][cnt2+1] != color) {
					flg = 1
					cnt1--
					cnt2++
					count1++
				}
				if ((cnt2 < (r.MasuCnt - 1)) && (cnt1 > 0)) && (flg == 1) && (r.MasuSts[cnt1-1][cnt2+1] == color) {
					okflg = 1
					count2 += count1
				}
				cnt2 = j
				cnt1 = i
				count1 = 0
				flg = 0
				// *** 左上方向を調べる *** //
				for ((cnt2 > 0) && (cnt1 > 0)) && (r.MasuSts[cnt1-1][cnt2-1] != REVERSI_STS_NONE && r.MasuSts[cnt1-1][cnt2-1] != color) {
					flg = 1
					cnt1--
					cnt2--
					count1++
				}
				if ((cnt2 > 0) && (cnt1 > 0)) && (flg == 1) && (r.MasuSts[cnt1-1][cnt2-1] == color) {
					okflg = 1
					count2 += count1
				}
				cnt2 = j
				cnt1 = i
				count1 = 0
				flg = 0
				// *** 右下方向を調べる *** //
				for ((cnt2 < (r.MasuCnt - 1)) && (cnt1 < (r.MasuCnt - 1))) && (r.MasuSts[cnt1+1][cnt2+1] != REVERSI_STS_NONE && r.MasuSts[cnt1+1][cnt2+1] != color) {
					flg = 1
					cnt1++
					cnt2++
					count1++
				}
				if ((cnt2 < (r.MasuCnt - 1)) && (cnt1 < (r.MasuCnt - 1))) && (flg == 1) && (r.MasuSts[cnt1+1][cnt2+1] == color) {
					okflg = 1
					count2 += count1
				}
				cnt2 = j
				cnt1 = i
				count1 = 0
				flg = 0
				// *** 左下方向を調べる *** //
				for ((cnt2 > 0) && (cnt1 < (r.MasuCnt - 1))) && (r.MasuSts[cnt1+1][cnt2-1] != REVERSI_STS_NONE && r.MasuSts[cnt1+1][cnt2-1] != color) {
					flg = 1
					cnt1++
					cnt2--
					count1++
				}
				if ((cnt2 > 0) && (cnt1 < (r.MasuCnt - 1))) && (flg == 1) && (r.MasuSts[cnt1+1][cnt2-1] == color) {
					okflg = 1
					count2 += count1
				}
				if okflg == 1 {
					if color == REVERSI_STS_BLACK {
						r.MasuStsEnaB[i][j] = 1
						r.MasuStsCntB[i][j] = count2
						// *** 置ける場所をリニアに保存、置けるポイント数も保存 *** //
						r.MasuPointB[r.MasuPointCntB].SetY(i)
						r.MasuPointB[r.MasuPointCntB].SetX(j)
						r.MasuPointCntB++
					} else {
						r.MasuStsEnaW[i][j] = 1
						r.MasuStsCntW[i][j] = count2
						// *** 置ける場所をリニアに保存、置けるポイント数も保存 *** //
						r.MasuPointW[r.MasuPointCntW].SetY(i)
						r.MasuPointW[r.MasuPointCntW].SetX(j)
						r.MasuPointCntW++
					}
					if countMax < count2 {
						countMax = count2
					}
				}
			case REVERSI_STS_BLACK:
				r.MasuBetCntB++
			case REVERSI_STS_WHITE:
				r.MasuBetCntW++
			}
		}
	}

	// *** 一番枚数を獲得できるマスを設定 *** //
	for i := 0; i < r.MasuCnt; i++ {
		for j := 0; j < r.MasuCnt; j++ {
			if color == REVERSI_STS_BLACK {
				if r.MasuStsEnaB[i][j] != 0 && r.MasuStsCntB[i][j] == countMax {
					r.MasuStsEnaB[i][j] = 2
				}
			} else {
				if r.MasuStsEnaW[i][j] != 0 && r.MasuStsCntW[i][j] == countMax {
					r.MasuStsEnaW[i][j] = 2
				}
			}
		}
	}
}

// revMasuSts flips the stones that color captures by playing on a square.
func (r *Reversi) revMasuSts(color int, y int, x int) {
	var cnt1 int
	var cnt2 int
	var rcnt1 int
	var rcnt2 int
	var flg int

	// *** 左方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt1 > 0; {
		if r.MasuSts[cnt2][cnt1-1] != REVERSI_STS_NONE && r.MasuSts[cnt2][cnt1-1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt1--
		} else if r.MasuSts[cnt2][cnt1-1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2][cnt1-1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		for rcnt1 = cnt1; rcnt1 < x; rcnt1++ {
			r.MasuSts[cnt2][rcnt1] = color
		}
	}

	// *** 右方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt1 < (r.MasuCnt - 1); {
		if r.MasuSts[cnt2][cnt1+1] != REVERSI_STS_NONE && r.MasuSts[cnt2][cnt1+1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt1++
		} else if r.MasuSts[cnt2][cnt1+1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2][cnt1+1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		for rcnt1 = cnt1; rcnt1 > x; rcnt1-- {
			r.MasuSts[cnt2][rcnt1] = color
		}
	}

	// *** 上方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt2 > 0; {
		if r.MasuSts[cnt2-1][cnt1] != REVERSI_STS_NONE && r.MasuSts[cnt2-1][cnt1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt2--
		} else if r.MasuSts[cnt2-1][cnt1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2-1][cnt1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		for rcnt1 = cnt2; rcnt1 < y; rcnt1++ {
			r.MasuSts[rcnt1][cnt1] = color
		}
	}

	// *** 下方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt2 < (r.MasuCnt - 1); {
		if r.MasuSts[cnt2+1][cnt1] != REVERSI_STS_NONE && r.MasuSts[cnt2+1][cnt1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt2++
		} else if r.MasuSts[cnt2+1][cnt1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2+1][cnt1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		for rcnt1 = cnt2; rcnt1 > y; rcnt1-- {
			r.MasuSts[rcnt1][cnt1] = color
		}
	}

	// *** 左上方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt2 > 0 && cnt1 > 0; {
		if r.MasuSts[cnt2-1][cnt1-1] != REVERSI_STS_NONE && r.MasuSts[cnt2-1][cnt1-1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt2--
			cnt1--
		} else if r.MasuSts[cnt2-1][cnt1-1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2-1][cnt1-1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		rcnt2 = cnt1
		for rcnt1 = cnt2; (rcnt1 < y) && (rcnt2 < x); rcnt1++ {
			r.MasuSts[rcnt1][rcnt2] = color
			rcnt2++
		}
	}

	// *** 左下方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt2 < (r.MasuCnt-1) && cnt1 > 0; {
		if r.MasuSts[cnt2+1][cnt1-1] != REVERSI_STS_NONE && r.MasuSts[cnt2+1][cnt1-1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt2++
			cnt1--
		} else if r.MasuSts[cnt2+1][cnt1-1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2+1][cnt1-1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		rcnt2 = cnt1
		for rcnt1 = cnt2; (rcnt1 > y) && (rcnt2 < x); rcnt1-- {
			r.MasuSts[rcnt1][rcnt2] = color
			rcnt2++
		}
	}

	// *** 右上方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt2 > 0 && cnt1 < (r.MasuCnt-1); {
		if r.MasuSts[cnt2-1][cnt1+1] != REVERSI_STS_NONE && r.MasuSts[cnt2-1][cnt1+1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt2--
			cnt1++
		} else if r.MasuSts[cnt2-1][cnt1+1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2-1][cnt1+1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		rcnt2 = cnt1
		for rcnt1 = cnt2; (rcnt1 < y) && (rcnt2 > x); rcnt1++ {
			r.MasuSts[rcnt1][rcnt2] = color
			rcnt2--
		}
	}

	// *** 右下方向にある駒を調べる *** //
	cnt1 = x
	cnt2 = y
	for flg = 0; cnt2 < (r.MasuCnt-1) && cnt1 < (r.MasuCnt-1); {
		if r.MasuSts[cnt2+1][cnt1+1] != REVERSI_STS_NONE && r.MasuSts[cnt2+1][cnt1+1] != color {
			// *** プレイヤー以外の色の駒があるなら *** //
			cnt2++
			cnt1++
		} else if r.MasuSts[cnt2+1][cnt1+1] == color {
			flg = 1
			break
		} else if r.MasuSts[cnt2+1][cnt1+1] == REVERSI_STS_NONE {
			break
		}
	}
	if flg == 1 {
		// *** 駒をひっくり返す *** //
		rcnt2 = cnt1
		for rcnt1 = cnt2; (rcnt1 > y) && (rcnt2 > x); rcnt1-- {
			r.MasuSts[rcnt1][rcnt2] = color
			rcnt2--
		}
	}
}

// checkPara returns 0 if para is at least 0 and less than max, otherwise -1.
func (r Reversi) checkPara(para int, max int) int {
	ret := -1
	if 0 <= para && para < max {
		ret = 0
	}
	return ret
}

// GetMasuSts returns the stone on a square, or -1 if the square is not on the
// board.
func (r Reversi) GetMasuSts(y int, x int) int {
	ret := -1
	if r.checkPara(y, r.MasuCnt) == 0 && r.checkPara(x, r.MasuCnt) == 0 {
		ret = r.MasuSts[y][x]
	}
	return ret
}

// GetMasuStsOld returns the stone that was on a square before the last move,
// or -1 if the square is not on the board.
func (r Reversi) GetMasuStsOld(y int, x int) int {
	ret := -1
	if r.checkPara(y, r.MasuCnt) == 0 && r.checkPara(x, r.MasuCnt) == 0 {
		ret = r.MasuStsOld[y][x]
	}
	return ret
}

// GetMasuStsEna reports whether color can play on a square:
//   - 0: it cannot, or the square is not on the board
//   - 1: it can
//   - 2: it can, and no other move captures more stones
func (r Reversi) GetMasuStsEna(color int, y int, x int) int {
	ret := 0
	if r.checkPara(y, r.MasuCnt) == 0 && r.checkPara(x, r.MasuCnt) == 0 {
		if color == REVERSI_STS_BLACK {
			ret = r.MasuStsEnaB[y][x]
		} else {
			ret = r.MasuStsEnaW[y][x]
		}
	}
	return ret
}

// GetMasuStsCnt returns how many stones color would capture on a square, or -1
// if the square is not on the board.
func (r Reversi) GetMasuStsCnt(color int, y int, x int) int {
	ret := -1
	if r.checkPara(y, r.MasuCnt) == 0 && r.checkPara(x, r.MasuCnt) == 0 {
		if color == REVERSI_STS_BLACK {
			ret = r.MasuStsCntB[y][x]
		} else {
			ret = r.MasuStsCntW[y][x]
		}
	}
	return ret
}

// GetColorEna returns 0 if color has a legal move, otherwise -1.
func (r Reversi) GetColorEna(color int) int {
	ret := -1
	for i := 0; i < r.MasuCnt; i++ {
		for j := 0; j < r.MasuCnt; j++ {
			if r.GetMasuStsEna(color, i, j) != 0 {
				ret = 0
				break
			}
		}
	}
	return ret
}

// GetGameEndSts returns 0 while at least one color has a legal move, and 1
// when the game is over.
func (r Reversi) GetGameEndSts() int {
	ret := 1
	if r.GetColorEna(REVERSI_STS_BLACK) == 0 {
		ret = 0
	}
	if r.GetColorEna(REVERSI_STS_WHITE) == 0 {
		ret = 0
	}
	return ret
}

// SetMasuSts plays a move: it places the stone, flips the captured stones and
// adds the move to the history. It returns 0, or -1 without changing anything
// if the move is not legal.
func (r *Reversi) SetMasuSts(color int, y int, x int) int {
	ret := -1
	if r.GetMasuStsEna(color, y, x) != 0 {
		ret = 0
		for i := 0; i < r.MasuCntMax; i++ {
			copy(r.MasuStsOld[i], r.MasuSts[i])
		}
		r.MasuSts[y][x] = color
		r.revMasuSts(color, y, x)
		r.makeMasuSts(REVERSI_STS_BLACK)
		r.makeMasuSts(REVERSI_STS_WHITE)
		// *** 履歴保存 *** //
		if r.MasuHistCur < (r.MasuCntMax * r.MasuCntMax) {
			r.MasuHist[r.MasuHistCur].SetColor(color)
			r.MasuHist[r.MasuHistCur].GetPoint().SetY(y)
			r.MasuHist[r.MasuHistCur].GetPoint().SetX(x)
			r.MasuHistCur++
		}
	}
	return ret
}

// SetMasuStsForcibly changes one square without applying the rules: it flips
// nothing, does not update the legal moves or the stone counts, and does not
// add to the history. Like a move, it first copies the board to MasuStsOld.
// The square must be on the board. It always returns 0.
func (r *Reversi) SetMasuStsForcibly(color int, y int, x int) int {
	ret := 0
	for i := 0; i < r.MasuCntMax; i++ {
		copy(r.MasuStsOld[i], r.MasuSts[i])
	}
	r.MasuSts[y][x] = color
	return ret
}

// SetMasuCnt changes the number of squares on each side, and resets the board
// if the size is different. It returns 0, or -1 without changing anything if
// cnt is negative or more than the maximum. It panics if cnt is 0 or 1,
// because the starting stones do not fit.
func (r *Reversi) SetMasuCnt(cnt int) int {
	ret := -1
	chg := 0
	// cnt is a count, so MasuCntMax itself is a valid value.
	if r.checkPara(cnt, r.MasuCntMax+1) == 0 {
		if r.MasuCnt != cnt {
			chg = 1
		}
		r.MasuCnt = cnt
		ret = 0
		if chg == 1 {
			r.Reset()
		}
	}
	return ret
}

// GetPoint returns entry num of the list of legal moves of color, or nil if
// num is not less than the number of squares. Only the first GetPointCnt
// entries are legal moves.
func (r Reversi) GetPoint(color int, num int) *ReversiPoint {
	var ret *ReversiPoint = nil
	if r.checkPara(num, (r.MasuCnt*r.MasuCnt)) == 0 {
		if color == REVERSI_STS_BLACK {
			ret = r.MasuPointB[num]
		} else {
			ret = r.MasuPointW[num]
		}
	}
	return ret
}

// GetPointCnt returns the number of legal moves of color.
func (r Reversi) GetPointCnt(color int) int {
	ret := 0
	if color == REVERSI_STS_BLACK {
		ret = r.MasuPointCntB
	} else {
		ret = r.MasuPointCntW
	}
	return ret
}

// GetBetCnt returns the number of stones of color.
func (r Reversi) GetBetCnt(color int) int {
	ret := 0
	if color == REVERSI_STS_BLACK {
		ret = r.MasuBetCntB
	} else {
		ret = r.MasuBetCntW
	}
	return ret
}

// GetHistory returns move num, counted from 0, or nil if num is not less than
// the number of squares. Only the first GetHistoryCnt entries are moves of
// this game.
func (r Reversi) GetHistory(num int) *ReversiHistory {
	var ret *ReversiHistory = nil
	if r.checkPara(num, (r.MasuCnt*r.MasuCnt)) == 0 {
		ret = r.MasuHist[num]
	}
	return ret
}

// GetHistoryCnt returns the number of moves in the history.
func (r Reversi) GetHistoryCnt() int {
	return r.MasuHistCur
}

// CheckEdge helps the normal CPU to judge a square next to a corner. It scans
// from the square away from the corner and returns 1 if it finds a stone of
// color, with no opposing stone between the first one and the next empty
// square or the end of the scan. Otherwise, and for all other squares, it
// returns 0. It does not look at the corner itself. Scans that go down to row
// 0 or column 0 stop before the last square.
func (r Reversi) CheckEdge(color int, y int, x int) int {
	style := 0
	flg1 := 0
	flg2 := 0
	var loop int
	var loop2 int
	if y == 0 && x == 1 {
		flg1 = 0
		flg2 = 0
		for loop = x; loop < r.MasuCnt; loop++ {
			if r.GetMasuSts(y, loop) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(y, loop) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(y, loop) != color) && (r.GetMasuSts(y, loop) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == 1 && x == 0 {
		flg1 = 0
		flg2 = 0
		for loop = y; loop < r.MasuCnt; loop++ {
			if r.GetMasuSts(loop, x) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, x) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, x) != color) && (r.GetMasuSts(loop, x) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == 1 && x == 1 {
		flg1 = 0
		flg2 = 0
		for loop = y; loop < r.MasuCnt; loop++ {
			if r.GetMasuSts(loop, loop) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, loop) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, loop) != color) && (r.GetMasuSts(loop, loop) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == 0 && x == (r.MasuCnt-2) {
		flg1 = 0
		flg2 = 0
		for loop = x; loop > 0; loop-- {
			if r.GetMasuSts(y, loop) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(y, loop) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(y, loop) != color) && (r.GetMasuSts(y, loop) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == 1 && x == (r.MasuCnt-1) {
		flg1 = 0
		flg2 = 0
		for loop = y; loop < r.MasuCnt; loop++ {
			if r.GetMasuSts(loop, x) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, x) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, x) != color) && (r.GetMasuSts(loop, x) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == 1 && x == (r.MasuCnt-2) {
		loop2 = x
		flg1 = 0
		flg2 = 0
		for loop = y; loop < r.MasuCnt; loop++ {
			if r.GetMasuSts(loop, loop2) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, loop2) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, loop2) != color) && (r.GetMasuSts(loop, loop2) != REVERSI_STS_NONE) {
				flg2 = 1
			}
			loop2--
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == (r.MasuCnt-2) && x == 0 {
		flg1 = 0
		flg2 = 0
		for loop = y; loop > 0; loop-- {
			if r.GetMasuSts(loop, x) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, x) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, x) != color) && (r.GetMasuSts(loop, x) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == (r.MasuCnt-1) && x == 1 {
		flg1 = 0
		flg2 = 0
		for loop = x; loop < r.MasuCnt; loop++ {
			if r.GetMasuSts(y, loop) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(y, loop) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(y, loop) != color) && (r.GetMasuSts(y, loop) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == (r.MasuCnt-2) && x == 1 {
		loop2 = x
		flg1 = 0
		flg2 = 0
		for loop = y; loop > 0; loop-- {
			if r.GetMasuSts(loop, loop2) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, loop2) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, loop2) != color) && (r.GetMasuSts(loop, loop2) != REVERSI_STS_NONE) {
				flg2 = 1
			}
			loop2++
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == (r.MasuCnt-2) && x == (r.MasuCnt-1) {
		flg1 = 0
		flg2 = 0
		for loop = y; loop > 0; loop-- {
			if r.GetMasuSts(loop, x) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, x) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, x) != color) && (r.GetMasuSts(loop, x) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == (r.MasuCnt-1) && x == (r.MasuCnt-2) {
		flg1 = 0
		flg2 = 0
		for loop = x; loop > 0; loop-- {
			if r.GetMasuSts(y, loop) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(y, loop) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(y, loop) != color) && (r.GetMasuSts(y, loop) != REVERSI_STS_NONE) {
				flg2 = 1
			}
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	if y == (r.MasuCnt-2) && x == (r.MasuCnt-2) {
		loop2 = x
		flg1 = 0
		flg2 = 0
		for loop = y; loop > 0; loop-- {
			if r.GetMasuSts(loop, loop2) == color {
				flg1 = 1
			}
			if flg1 == 1 && r.GetMasuSts(loop, loop2) == REVERSI_STS_NONE {
				break
			}
			if (flg1 == 1) && (r.GetMasuSts(loop, loop2) != color) && (r.GetMasuSts(loop, loop2) != REVERSI_STS_NONE) {
				flg2 = 1
			}
			loop2--
		}
		if (flg1 == 1) && (flg2 == 0) {
			style = 1
		}
	}
	return style
}

// GetEdgeSideZero returns 0 if the square is a corner, otherwise -1.
func (r Reversi) GetEdgeSideZero(y int, x int) int {
	ret := -1
	if (y == 0 && x == 0) || (y == 0 && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-1) && x == 0) || (y == (r.MasuCnt-1) && x == (r.MasuCnt-1)) {
		ret = 0
	}
	return ret
}

// GetEdgeSideOne returns 0 if the square is next to a corner, also diagonally,
// otherwise -1.
func (r Reversi) GetEdgeSideOne(y int, x int) int {
	ret := -1
	if (y == 0 && x == 1) || (y == 0 && x == (r.MasuCnt-2)) || (y == 1 && x == 0) || (y == 1 && x == 1) || (y == 1 && x == (r.MasuCnt-2)) || (y == 1 && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-2) && x == 0) || (y == (r.MasuCnt-2) && x == 1) || (y == (r.MasuCnt-2) && x == (r.MasuCnt-2)) || (y == (r.MasuCnt-2) && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-1) && x == 1) || (y == (r.MasuCnt-1) && x == (r.MasuCnt-2)) {
		ret = 0
	}
	return ret
}

// GetEdgeSideTwo returns 0 if the square is two steps from a corner in a
// straight or diagonal line, otherwise -1.
func (r Reversi) GetEdgeSideTwo(y int, x int) int {
	ret := -1
	if (y == 0 && x == 2) || (y == 0 && x == (r.MasuCnt-3)) || (y == 2 && x == 0) || (y == 2 && x == 2) || (y == 2 && x == (r.MasuCnt-3)) || (y == 2 && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-3) && x == 0) || (y == (r.MasuCnt-3) && x == 2) || (y == (r.MasuCnt-3) && x == (r.MasuCnt-3)) || (y == (r.MasuCnt-3) && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-1) && x == 2) || (y == (r.MasuCnt-1) && x == (r.MasuCnt-3)) {
		ret = 0
	}
	return ret
}

// GetEdgeSideThree returns 0 if the square is on the edge of the board and at
// least three steps from both corners, otherwise -1.
func (r Reversi) GetEdgeSideThree(y int, x int) int {
	ret := -1
	if (y == 0 && (3 <= x && x <= (r.MasuCnt-4))) || ((3 <= y && y <= (r.MasuCnt-4)) && x == 0) || (y == (r.MasuCnt-1) && (3 <= x && x <= (r.MasuCnt-4))) || ((3 <= y && y <= (r.MasuCnt-4)) && x == (r.MasuCnt-1)) {
		ret = 0
	}
	return ret
}
