// //////////////////////////////////////////////////////////////////////////////
// /	@file			Reversi.go
// /	@brief			リバーシクラス実装ファイル
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /	$Version:		$
// /	$Revision:		$
// /
// / (c) 2020 Yuta Yoshinaga.
// /
// / MIT License (see LICENSE)
// /
// //////////////////////////////////////////////////////////////////////////////
// Package domain リバーシに関する構造体をまとめるパッケージ。
package domain

// //////////////////////////////////////////////////////////////////////////////
// /	@class		Reversi
// /	@brief		リバーシクラス
// /
// //////////////////////////////////////////////////////////////////////////////
type Reversi struct {
	MasuSts       [][]int           //!< マスの状態
	MasuStsOld    [][]int           //!< 以前のマスの状態
	MasuStsEnaB   [][]int           //!< 黒の置ける場所
	MasuStsCntB   [][]int           //!< 黒の獲得コマ数
	MasuPointB    []*ReversiPoint   //!< 黒の置ける場所座標一覧
	MasuPointCntB int               //!< 黒の置ける場所座標一覧数
	MasuBetCntB   int               //!< 黒コマ数
	MasuStsEnaW   [][]int           //!< 白の置ける場所
	MasuStsCntW   [][]int           //!< 白の獲得コマ数
	MasuPointW    []*ReversiPoint   //!< 白の置ける場所座標一覧
	MasuPointCntW int               //!< 白の置ける場所座標一覧数
	MasuBetCntW   int               //!< 白コマ数
	MasuCnt       int               //!< 縦横マス数
	MasuCntMax    int               //!< 縦横マス最大数
	MasuHist      []*ReversiHistory //!< 履歴
	MasuHistCur   int               //!< 履歴現在位置
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			コンストラクタ
// /	@fn				NewReversi(masuCnt int, masuMax int) *Reversi
// /	@param[in]		masuCnt int		縦横マス数
// /	@param[in]		masuMax int		縦横マス最大数
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuSts() [][]int
// /	@return			mMasuSts[][] int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuSts() [][]int {
	return r.MasuSts
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuSts(mMasuSts [][]int)
// /	@param[in]		mMasuSts [][]int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuSts(mMasuSts [][]int) {
	r.MasuSts = mMasuSts
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuStsOld() [][]int
// /	@return			mMasuStsOld [][]int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuStsOld() [][]int {
	return r.MasuStsOld
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuStsOld(mMasuStsOld [][]int)
// /	@param[in]		mMasuStsOld [][]int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuStsOld(mMasuStsOld [][]int) {
	r.MasuStsOld = mMasuStsOld
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuStsEnaB() [][]int
// /	@return			mMasuStsEnaB int[][]
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuStsEnaB() [][]int {
	return r.MasuStsEnaB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuStsEnaB(mMasuStsEnaB [][]int)
// /	@param[in]		mMasuStsEnaB [][]int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuStsEnaB(mMasuStsEnaB [][]int) {
	r.MasuStsEnaB = mMasuStsEnaB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuStsCntB() [][]int
// /	@return			mMasuStsCntB [][]int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuStsCntB() [][]int {
	return r.MasuStsCntB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuStsCntB(mMasuStsCntB [][]int)
// /	@param[in]		mMasuStsCntB [][]int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuStsCntB(mMasuStsCntB [][]int) {
	r.MasuStsCntB = mMasuStsCntB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuPointB() []*ReversiPoint
// /	@return			mMasuPointB []*ReversiPoint
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuPointB() []*ReversiPoint {
	return r.MasuPointB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuPointB(mMasuPointB []*ReversiPoint)
// /	@param[in]		mMasuPointB []*ReversiPoint
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuPointB(mMasuPointB []*ReversiPoint) {
	r.MasuPointB = mMasuPointB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuPointCntB() int
// /	@return			mMasuPointCntB int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuPointCntB() int {
	return r.MasuPointCntB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuPointCntB(mMasuPointCntB int)
// /	@param[in]		mMasuPointCntB int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuPointCntB(mMasuPointCntB int) {
	r.MasuPointCntB = mMasuPointCntB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuBetCntB() int
// /	@return			mMasuBetCntB int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuBetCntB() int {
	return r.MasuBetCntB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuBetCntB(mMasuBetCntB int)
// /	@param[in]		mMasuBetCntB int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuBetCntB(mMasuBetCntB int) {
	r.MasuBetCntB = mMasuBetCntB
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuStsEnaW() [][]int
// /	@return			mMasuStsEnaW [][]int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuStsEnaW() [][]int {
	return r.MasuStsEnaW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuStsEnaW(mMasuStsEnaW [][]int)
// /	@param[in]		mMasuStsEnaW [][]int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuStsEnaW(mMasuStsEnaW [][]int) {
	r.MasuStsEnaW = mMasuStsEnaW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuStsCntW() [][]int
// /	@return			mMasuStsCntW [][]int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuStsCntW() [][]int {
	return r.MasuStsCntW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuStsCntW(mMasuStsCntW [][]int)
// /	@param[in]		mMasuStsCntW [][]int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuStsCntW(mMasuStsCntW [][]int) {
	r.MasuStsCntW = mMasuStsCntW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuPointW() []*ReversiPoint
// /	@return			mMasuPointW []*ReversiPoint
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuPointW() []*ReversiPoint {
	return r.MasuPointW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuPointW(mMasuPointW []*ReversiPoint)
// /	@param[in]		mMasuPointW []*ReversiPoint
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuPointW(mMasuPointW []*ReversiPoint) {
	r.MasuPointW = mMasuPointW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuPointCntW() int
// /	@return			mMasuPointCntW int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuPointCntW() int {
	return r.MasuPointCntW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuPointCntW(mMasuPointCntW int)
// /	@param[in]		mMasuPointCntW int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuPointCntW(mMasuPointCntW int) {
	r.MasuPointCntW = mMasuPointCntW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuBetCntW() int
// /	@return			mMasuBetCntW int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuBetCntW() int {
	return r.MasuBetCntW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuBetCntW(mMasuBetCntW int)
// /	@param[in]		mMasuBetCntW int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuBetCntW(mMasuBetCntW int) {
	r.MasuBetCntW = mMasuBetCntW
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuCnt() int
// /	@return			mMasuCnt int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuCnt() int {
	return r.MasuCnt
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuCnt(mMasuCnt int)
// /	@param[in]		mMasuCnt int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuCnt(mMasuCnt int) {
	r.MasuCnt = mMasuCnt
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuCntMax() int
// /	@return			mMasuCntMax int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuCntMax() int {
	return r.MasuCntMax
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuCntMax(mMasuCntMax int)
// /	@param[in]		mMasuCntMax int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuCntMax(mMasuCntMax int) {
	r.MasuCntMax = mMasuCntMax
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuHist() []*ReversiHistory
// /	@return			mMasuHist []*ReversiHistory
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuHist() []*ReversiHistory {
	return r.MasuHist
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuHist(mMasuHist []*ReversiHistory)
// /	@param[in]		mMasuHist []*ReversiHistory
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuHist(mMasuHist []*ReversiHistory) {
	r.MasuHist = mMasuHist
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲッター
// /	@fn				GetmMasuHistCur() int
// /	@return			mMasuHistCur int
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetmMasuHistCur() int {
	return r.MasuHistCur
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			セッター
// /	@fn				SetmMasuHistCur(mMasuHistCur int)
// /	@param[in]		mMasuHistCur int
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetmMasuHistCur(mMasuHistCur int) {
	r.MasuHistCur = mMasuHistCur
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			リセット
// /	@fn				Reset()
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			各コマの置ける場所等のステータス作成
// /	@fn				makeMasuSts(color int)
// /	@param[in]		color int		ステータスを作成するコマ
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			コマをひっくり返す
// /	@fn				revMasuSts(color int,y int,x int)
// /	@param[in]		color int		ひっくり返す元コマ
// /	@param[in]		y int			ひっくり返す元コマのY座標
// /	@param[in]		x int			ひっくり返す元コマのX座標
// /	@return			ありません
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			パラメーター範囲チェック
// /	@fn				checkPara(para int,max int) int
// /	@param[in]		para int		チェックパラメーター
// /	@param[in]		max int			パラメーター上限 (含まない)
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) checkPara(para int, max int) int {
	ret := -1
	if 0 <= para && para < max {
		ret = 0
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			マスステータスを取得
// /	@fn				GetMasuSts(y int,x int) int
// /	@param[in]		y int			取得するマスのY座標
// /	@param[in]		x int			取得するマスのX座標
// /	@return			-1 : 失敗 それ以外 : マスステータス
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetMasuSts(y int, x int) int {
	ret := -1
	if r.checkPara(y, r.MasuCnt) == 0 && r.checkPara(x, r.MasuCnt) == 0 {
		ret = r.MasuSts[y][x]
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			以前のマスステータスを取得
// /	@fn				GetMasuStsOld(y int,x int) int
// /	@param[in]		y int			取得するマスのY座標
// /	@param[in]		x int			取得するマスのX座標
// /	@return			-1 : 失敗 それ以外 : マスステータス
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetMasuStsOld(y int, x int) int {
	ret := -1
	if r.checkPara(y, r.MasuCnt) == 0 && r.checkPara(x, r.MasuCnt) == 0 {
		ret = r.MasuStsOld[y][x]
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標に指定色を置けるかチェック
// /	@fn				GetMasuStsEna(color int,y int,x int) int
// /	@param[in]		color int		コマ色
// /	@param[in]		y int			マスのY座標
// /	@param[in]		x int			マスのX座標
// /	@return			1 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標の獲得コマ数取得
// /	@fn				GetMasuStsCnt(color int,y int,x int) int
// /	@param[in]		color int		コマ色
// /	@param[in]		y int			マスのY座標
// /	@param[in]		x int			マスのX座標
// /	@return			-1 : 失敗 それ以外 : 獲得コマ数
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定色が現在置ける場所があるかチェック
// /	@fn				GetColorEna(color int) int
// /	@param[in]		color int		コマ色
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ゲーム終了かチェック
// /	@fn				GetGameEndSts() int
// /	@return			0 : 続行 それ以外 : ゲーム終了
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標にコマを置く
// /	@fn				SetMasuSts(color int,y int,x int) int
// /	@param[in]		color int		コマ色
// /	@param[in]		y int			マスのY座標
// /	@param[in]		x int			マスのX座標
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標にコマを強制的に置く
// /	@fn				SetMasuStsForcibly(color int,y int,x int) int
// /	@param[in]		color int		コマ色
// /	@param[in]		y int			マスのY座標
// /	@param[in]		x int			マスのX座標
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r *Reversi) SetMasuStsForcibly(color int, y int, x int) int {
	ret := 0
	for i := 0; i < r.MasuCntMax; i++ {
		copy(r.MasuStsOld[i], r.MasuSts[i])
	}
	r.MasuSts[y][x] = color
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			マスの数変更
// /	@fn				SetMasuCnt(cnt int) int
// /	@param[in]		cnt int		マスの数
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ポイント座標取得
// /	@fn				GetPoint(color int,num int) *ReversiPoint
// /	@param[in]		color int		コマ色
// /	@param[in]		num int			ポイント
// /	@return			ポイント座標 nil : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			ポイント座標数取得
// /	@fn				GetPointCnt(color int) int
// /	@param[in]		color int		コマ色
// /	@return			ポイント座標数取得
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetPointCnt(color int) int {
	ret := 0
	if color == REVERSI_STS_BLACK {
		ret = r.MasuPointCntB
	} else {
		ret = r.MasuPointCntW
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			コマ数取得
// /	@fn				GetBetCnt(color int) int
// /	@param[in]		color int		コマ色
// /	@return			コマ数取得
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetBetCnt(color int) int {
	ret := 0
	if color == REVERSI_STS_BLACK {
		ret = r.MasuBetCntB
	} else {
		ret = r.MasuBetCntW
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			履歴取得
// /	@fn				GetHistory(num int) *ReversiHistory
// /	@param[in]		num	int		ポイント
// /	@return			履歴 nil : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetHistory(num int) *ReversiHistory {
	var ret *ReversiHistory = nil
	if r.checkPara(num, (r.MasuCnt*r.MasuCnt)) == 0 {
		ret = r.MasuHist[num]
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			履歴数取得
// /	@fn				GetHistoryCnt() int
// /	@return			履歴数
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetHistoryCnt() int {
	return r.MasuHistCur
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			角の隣に置いても角を取られないマス検索
// /	@fn				CheckEdge(color int,y int,x int) int
// /	@param[in]		color int		色
// /	@param[in]		y int			Y座標
// /	@param[in]		x int			X座標
// /	@return			0 : 取られる それ以外 : 取られない
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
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

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標が角か取得
// /	@fn				GetEdgeSideZero(y int,x int) int
// /	@param[in]		y int			Y座標
// /	@param[in]		x int			X座標
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetEdgeSideZero(y int, x int) int {
	ret := -1
	if (y == 0 && x == 0) || (y == 0 && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-1) && x == 0) || (y == (r.MasuCnt-1) && x == (r.MasuCnt-1)) {
		ret = 0
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標が角の一つ手前か取得
// /	@fn				GetEdgeSideOne(int y,int x) int
// /	@param[in]		y int			Y座標
// /	@param[in]		x int			X座標
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetEdgeSideOne(y int, x int) int {
	ret := -1
	if (y == 0 && x == 1) || (y == 0 && x == (r.MasuCnt-2)) || (y == 1 && x == 0) || (y == 1 && x == 1) || (y == 1 && x == (r.MasuCnt-2)) || (y == 1 && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-2) && x == 0) || (y == (r.MasuCnt-2) && x == 1) || (y == (r.MasuCnt-2) && x == (r.MasuCnt-2)) || (y == (r.MasuCnt-2) && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-1) && x == 1) || (y == (r.MasuCnt-1) && x == (r.MasuCnt-2)) {
		ret = 0
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標が角の二つ手前か取得
// /	@fn				GetEdgeSideTwo(int y,int x) int
// /	@param[in]		y int			Y座標
// /	@param[in]		x int			X座標
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetEdgeSideTwo(y int, x int) int {
	ret := -1
	if (y == 0 && x == 2) || (y == 0 && x == (r.MasuCnt-3)) || (y == 2 && x == 0) || (y == 2 && x == 2) || (y == 2 && x == (r.MasuCnt-3)) || (y == 2 && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-3) && x == 0) || (y == (r.MasuCnt-3) && x == 2) || (y == (r.MasuCnt-3) && x == (r.MasuCnt-3)) || (y == (r.MasuCnt-3) && x == (r.MasuCnt-1)) || (y == (r.MasuCnt-1) && x == 2) || (y == (r.MasuCnt-1) && x == (r.MasuCnt-3)) {
		ret = 0
	}
	return ret
}

// //////////////////////////////////////////////////////////////////////////////
// /	@brief			指定座標が角の三つ以上手前か取得
// /	@fn				GetEdgeSideThree(int y,int x) int
// /	@param[in]		y int			Y座標
// /	@param[in]		x int			X座標
// /	@return			0 : 成功 それ以外 : 失敗
// /	@author			Yuta Yoshinaga
// /	@date			2020.07.06
// /
// //////////////////////////////////////////////////////////////////////////////
func (r Reversi) GetEdgeSideThree(y int, x int) int {
	ret := -1
	if (y == 0 && (3 <= x && x <= (r.MasuCnt-4))) || ((3 <= y && y <= (r.MasuCnt-4)) && x == 0) || (y == (r.MasuCnt-1) && (3 <= x && x <= (r.MasuCnt-4))) || ((3 <= y && y <= (r.MasuCnt-4)) && x == (r.MasuCnt-1)) {
		ret = 0
	}
	return ret
}
