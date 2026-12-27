package domain

import (
	"math/rand"
	"strconv"
)

// ReversiPlay runs a game: it takes the moves of the players, plays for the
// CPU, and records the events that the page has to show.
type ReversiPlay struct {
	Reversi    *Reversi        // the board
	Setting    *ReversiSetting // the settings of the game
	CurColor   int             // the player's color against the CPU, or the color to move with two players
	Cpu        []*ReversiPoint // the work area of the normal CPU for squares that are not next to a corner
	Edge       []*ReversiPoint // the work area of the normal CPU for squares next to a corner
	GameEndSts int             // 1 once the end of the game was announced, otherwise 0
	PlayLock   int             // 1 while a move is being processed, otherwise 0, also after the end of the game
	Events     []ReversiEvent  // the recorded events that TakeEvents has not returned yet
	Undone     bool            // whether a move was taken back in this game
	Partial    bool            // whether the game was resumed from a board without its earlier moves
}

// NewReversiPlay returns a new game with the default settings and no recorded
// events.
func NewReversiPlay() *ReversiPlay {
	r := new(ReversiPlay)
	r.Reversi = NewReversi(DEF_MASU_CNT_MAX_VAL, DEF_MASU_CNT_MAX_VAL)
	r.Setting = NewReversiSetting()
	r.Cpu = make([]*ReversiPoint, DEF_MASU_CNT_MAX_VAL*DEF_MASU_CNT_MAX_VAL)
	r.Edge = make([]*ReversiPoint, DEF_MASU_CNT_MAX_VAL*DEF_MASU_CNT_MAX_VAL)
	for i := 0; i < (DEF_MASU_CNT_MAX_VAL * DEF_MASU_CNT_MAX_VAL); i++ {
		r.Cpu[i] = NewReversiPoint()
		r.Edge[i] = NewReversiPoint()
	}
	r.CurColor = 0
	r.GameEndSts = 0
	r.PlayLock = 0
	r.Reset()
	r.Events = nil
	return r
}

// GetmReversi returns the board.
func (r ReversiPlay) GetmReversi() *Reversi {
	return r.Reversi
}

// SetmReversi sets the board.
func (r *ReversiPlay) SetmReversi(mReversi *Reversi) {
	r.Reversi = mReversi
}

// GetmSetting returns the settings of the game.
func (r ReversiPlay) GetmSetting() *ReversiSetting {
	return r.Setting
}

// SetmSetting sets the settings of the game.
func (r *ReversiPlay) SetmSetting(mSetting *ReversiSetting) {
	r.Setting = mSetting
}

// GetmCurColor returns the player's color against the CPU, or the color to
// move with two players.
func (r ReversiPlay) GetmCurColor() int {
	return r.CurColor
}

// SetmCurColor sets the player's color against the CPU, or the color to move
// with two players.
func (r *ReversiPlay) SetmCurColor(mCurColor int) {
	r.CurColor = mCurColor
}

// GetmCpu returns the work area of the normal CPU for squares that are not
// next to a corner.
func (r ReversiPlay) GetmCpu() []*ReversiPoint {
	return r.Cpu
}

// SetmCpu sets the work area of the normal CPU for squares that are not next
// to a corner.
func (r *ReversiPlay) SetmCpu(mCpu []*ReversiPoint) {
	r.Cpu = mCpu
}

// GetmEdge returns the work area of the normal CPU for squares next to a
// corner.
func (r ReversiPlay) GetmEdge() []*ReversiPoint {
	return r.Edge
}

// SetmEdge sets the work area of the normal CPU for squares next to a corner.
func (r *ReversiPlay) SetmEdge(mEdge []*ReversiPoint) {
	r.Edge = mEdge
}

// GetmGameEndSts returns 1 once the end of the game was announced, otherwise
// 0.
func (r ReversiPlay) GetmGameEndSts() int {
	return r.GameEndSts
}

// SetmGameEndSts sets 1 once the end of the game was announced, otherwise 0.
func (r *ReversiPlay) SetmGameEndSts(mGameEndSts int) {
	r.GameEndSts = mGameEndSts
}

// GetmPlayLock returns 1 while a move is being processed, otherwise 0, also
// after the end of the game.
func (r ReversiPlay) GetmPlayLock() int {
	return r.PlayLock
}

// SetmPlayLock sets 1 while a move is being processed, otherwise 0, also after
// the end of the game.
func (r *ReversiPlay) SetmPlayLock(mPlayLock int) {
	r.PlayLock = mPlayLock
}

// ReversiPlay plays a move for the player whose turn it is, and then the moves
// of the CPU. Play is the entry point for callers; it also records the list of
// moves.
func (r *ReversiPlay) ReversiPlay(y int, x int) {
	update := 0
	cpuEna := 0
	tmpCol := r.CurColor
	pass := 0
	if r.PlayLock == 1 {
		return
	}
	r.PlayLock = 1
	if r.Reversi.GetColorEna(r.CurColor) == 0 {
		if r.Reversi.SetMasuSts(r.CurColor, y, x) == 0 {
			if r.Setting.GetmAssist() == DEF_ASSIST_ON {
				r.ExecMessage(LC_MSG_ERASE_INFO_ALL, nil)
			}
			r.SendDrawMsg(y, x)
			r.sendLastMove()
			r.DrawUpdate(DEF_ASSIST_OFF)
			if r.Reversi.GetGameEndSts() == 0 {
				if tmpCol == REVERSI_STS_BLACK {
					tmpCol = REVERSI_STS_WHITE
				} else {
					tmpCol = REVERSI_STS_BLACK
				}
				if r.Reversi.GetColorEna(tmpCol) == 0 {
					if r.Setting.GetmMode() == DEF_MODE_ONE {
						cpuEna = 1
					} else {
						r.CurColor = tmpCol
						r.DrawUpdate(r.Setting.GetmAssist())
					}
				} else {
					r.ReversiPlayPass(tmpCol)
					pass = 1
				}
			} else {
				r.ReversiPlayEnd()
			}
			update = 1
		} else {
			r.ViewMsgDlgLocal("エラー", "そのマスには置けません。")
		}
	} else {
		if r.Reversi.GetGameEndSts() == 0 {
			if tmpCol == REVERSI_STS_BLACK {
				tmpCol = REVERSI_STS_WHITE
			} else {
				tmpCol = REVERSI_STS_BLACK
			}
			if r.Reversi.GetColorEna(tmpCol) == 0 {
				if r.Setting.GetmMode() == DEF_MODE_ONE {
					update = 1
					cpuEna = 1
				} else {
					r.CurColor = tmpCol
				}
			} else {
				r.ReversiPlayPass(tmpCol)
				pass = 1
			}
		} else {
			r.ReversiPlayEnd()
		}
	}
	if pass == 1 && r.Setting.GetmAssist() == DEF_ASSIST_ON {
		// The same player moves again, so draw the legal moves again.
		r.ExecMessage(LC_MSG_DRAW_INFO_ALL, nil)
	}
	if update == 1 {
		waitTime := 0
		if cpuEna == 1 {
			waitTime = r.Setting.GetmPlayCpuInterVal()
		}
		r.WaitLocal(waitTime)
		r.ReversiPlaySub(cpuEna, tmpCol)
		r.PlayLock = 0
	} else {
		r.PlayLock = 0
	}
}

// ReversiPlaySub lets the CPU play tmpCol until the player can move or the
// game is over. It does nothing if cpuEna is 0.
func (r *ReversiPlay) ReversiPlaySub(cpuEna int, tmpCol int) {
	for move := 0; ; move++ {
		ret := r.ReversiPlayCpu(tmpCol, cpuEna, cpuBudget(move))
		cpuEna = 0
		if ret == 1 {
			if r.Reversi.GetGameEndSts() == 0 {
				if r.Reversi.GetColorEna(r.CurColor) != 0 {
					r.ReversiPlayPass(r.CurColor)
					cpuEna = 1
				}
			} else {
				r.ReversiPlayEnd()
			}
		}
		if cpuEna == 0 {
			break
		}
	}
}

// ReversiPlayEnd records the end animation and the result. Only the first call
// in a game has an effect.
func (r *ReversiPlay) ReversiPlayEnd() {
	if r.GameEndSts == 0 {
		r.GameEndSts = 1
		waitTime := r.GameEndAnimExec()
		r.PlayLock = 1
		r.WaitLocal(waitTime)
		r.sendResult()
		if r.Setting.GetmEndAnim() == DEF_END_ANIM_ON {
			r.ExecMessage(LC_MSG_CUR_COL, nil)
			r.ExecMessage(LC_MSG_CUR_STS, nil)
		}
	}
}

// ReversiPlayPass records the message that color has to pass.
func (r *ReversiPlay) ReversiPlayPass(color int) {
	if r.Setting.GetmMode() == DEF_MODE_ONE {
		if color == r.CurColor {
			r.ViewMsgDlgLocal("", "あなたはパスです。")
		} else {
			r.ViewMsgDlgLocal("", "CPUはパスです。")
		}
	} else {
		if color == REVERSI_STS_BLACK {
			r.ViewMsgDlgLocal("", "プレイヤー1はパスです。")
		} else {
			r.ViewMsgDlgLocal("", "プレイヤー2はパスです。")
		}
	}
}

// ReversiPlayCpu plays one move for the CPU and returns 1 if it moved. It does
// nothing and returns 0 if cpuEna is 0. The budget limits the search of the
// levels that look ahead.
func (r *ReversiPlay) ReversiPlayCpu(color int, cpuEna int, budget int) int {
	update := 0
	var setY int
	var setX int
	for {
		if cpuEna == 1 {
			cpuEna = 0
			pCnt := r.Reversi.GetPointCnt(color)
			pInfo := r.Reversi.GetPoint(color, rand.Intn(pCnt))
			if pInfo != nil {
				setY = pInfo.GetY()
				setX = pInfo.GetX()
				if level := r.Setting.GetmType(); level == DEF_TYPE_HARD || level == DEF_TYPE_FAIR {
					moves := r.searchMoves(color, levelBudget(level, r.Setting.GetmMasuCnt(), budget))
					move := moves[rand.Intn(len(moves))]
					setY, setX = move.GetY(), move.GetX()
				} else if r.Setting.GetmType() == DEF_TYPE_NOR {
					cpuflg0 := 0
					cpuflg1 := 0
					cpuflg2 := 0
					cpuflg3 := 0
					mem := -1
					rcnt1 := 0
					rcnt2 := 0
					kadocnt := 0
					loop := r.Setting.GetmMasuCnt() * r.Setting.GetmMasuCnt()
					pcnt := 0
					othColor := opponent(color)
					othBet := r.Reversi.GetBetCnt(othColor)
					for i := 0; i < loop; i++ {
						r.Cpu[i].SetX(0)
						r.Cpu[i].SetY(0)
						r.Edge[i].SetX(0)
						r.Edge[i].SetY(0)
					}

					for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
						for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
							if r.Reversi.GetMasuStsEna(color, i, j) != 0 {
								// Keep the squares next to a corner apart: they can give the corner away.
								if r.Reversi.GetEdgeSideOne(i, j) == 0 {
									r.Edge[kadocnt].SetX(j)
									r.Edge[kadocnt].SetY(i)
									kadocnt++
								} else {
									r.Cpu[rcnt1].SetX(j)
									r.Cpu[rcnt1].SetY(i)
									rcnt1++
								}
								// Prefer a corner.
								if r.Reversi.GetEdgeSideZero(i, j) == 0 {
									cpuflg1 = 1
									rcnt2 = (rcnt1 - 1)
								}
								// Without a corner, prefer a square two steps from one.
								if cpuflg1 == 0 {
									if r.Reversi.GetEdgeSideTwo(i, j) == 0 {
										cpuflg2 = 1
										rcnt2 = (rcnt1 - 1)
									}
								}
								// Without those, prefer an edge square at least three steps from the corners.
								if cpuflg1 == 0 && cpuflg2 == 0 {
									if r.Reversi.GetEdgeSideThree(i, j) == 0 {
										cpuflg0 = 1
										rcnt2 = (rcnt1 - 1)
									}
								}
								// A move that captures all opposing stones wins at once.
								if r.Reversi.GetMasuStsCnt(color, i, j) == othBet {
									setY = i
									setX = j
									pcnt = 1
								}
							}
						}
					}

					if pcnt == 0 {
						if rcnt1 != 0 {
							for i := 0; i < rcnt1; i++ {
								if r.Reversi.GetMasuStsEna(color, r.Cpu[i].GetY(), r.Cpu[i].GetX()) == 2 {
									mem = i
								}
							}
							if mem == -1 {
								mem = rand.Intn(rcnt1)
							}
						} else if kadocnt != 0 {
							for i := 0; i < kadocnt; i++ {
								if r.Reversi.GetMasuStsEna(color, r.Edge[i].GetY(), r.Edge[i].GetX()) == 2 {
									mem = i
								}
							}
							if mem == -1 {
								mem = rand.Intn(kadocnt)
							}
							// Prefer a square next to a corner that CheckEdge finds safe.
							for i := 0; i < kadocnt; i++ {
								if r.Reversi.CheckEdge(color, r.Edge[i].GetY(), r.Edge[i].GetX()) != 0 {
									if cpuflg0 == 0 && cpuflg1 == 0 && cpuflg2 == 0 {
										cpuflg3 = 1
										rcnt2 = i
									}
								}
							}
						}
						if cpuflg1 == 0 && cpuflg2 == 0 && cpuflg0 == 0 && cpuflg3 == 0 {
							rcnt2 = mem
						}
						if rcnt1 != 0 {
							setY = r.Cpu[rcnt2].GetY()
							setX = r.Cpu[rcnt2].GetX()
						} else if kadocnt != 0 {
							setY = r.Edge[rcnt2].GetY()
							setX = r.Edge[rcnt2].GetX()
						}
					}
				}
				if r.Reversi.SetMasuSts(color, setY, setX) == 0 {
					r.SendDrawMsg(setY, setX)
					r.sendLastMove()
					update = 1
				}
			}
		} else {
			break
		}
	}
	if update == 1 {
		r.DrawUpdate(DEF_ASSIST_OFF)
		if r.Setting.GetmAssist() == DEF_ASSIST_ON {
			r.ExecMessage(LC_MSG_DRAW_INFO_ALL, nil)
		}
	}
	return update
}

// searchMoves returns the moves that are equally good after looking ahead. They come from the moves the rules allow, so they are always legal.
func (r *ReversiPlay) searchMoves(color int, budget int) []*ReversiPoint {
	size := r.Setting.GetmMasuCnt()
	search := newReversiSearch(r.Board(), size, budget)
	moves := make([]int, r.Reversi.GetPointCnt(color))
	for i := range moves {
		point := r.Reversi.GetPoint(color, i)
		moves[i] = search.at(point.GetY(), point.GetX(), size)
	}
	var points []*ReversiPoint
	for _, i := range search.best(moves, color) {
		points = append(points, r.Reversi.GetPoint(color, i))
	}
	return points
}

// DrawUpdate records events that draw the squares changed by the last move,
// and the messages about the turn and the stones. With DEF_ASSIST_ON it draws
// every square with the legal moves first.
func (r *ReversiPlay) DrawUpdate(assist int) {
	if assist == DEF_ASSIST_ON {
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				r.SendDrawInfoMsg(i, j)
			}
		}
	}
	waitTime := r.Setting.GetmPlayDrawInterVal()
	for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
		for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
			if r.Reversi.GetMasuSts(i, j) != r.Reversi.GetMasuStsOld(i, j) {
				r.WaitLocal(waitTime)
				r.SendDrawMsg(i, j)
			}
		}
	}
	r.ExecMessage(LC_MSG_CUR_COL, nil)
	r.ExecMessage(LC_MSG_CUR_STS, nil)
}

// DrawUpdateForcibly records events that draw the whole board, the last move,
// the list of moves, and the messages about the turn and the stones. With
// DEF_ASSIST_ON the legal moves are marked.
func (r *ReversiPlay) DrawUpdateForcibly(assist int) {
	r.ExecMessage(LC_MSG_DRAW_ALL, nil)
	if assist == DEF_ASSIST_ON {
		r.ExecMessage(LC_MSG_DRAW_INFO_ALL, nil)
	} else {
		r.ExecMessage(LC_MSG_ERASE_INFO_ALL, nil)
	}
	r.sendLastMove()
	r.sendMoves()
	r.ExecMessage(LC_MSG_CUR_COL, nil)
	r.ExecMessage(LC_MSG_CUR_STS, nil)
}

// Reset starts a new game with the current settings and records events that
// draw it. If the player is White against the CPU, the CPU has already made a
// random first move.
func (r *ReversiPlay) Reset() {
	r.applyGameSpd()
	r.CurColor = r.Setting.GetmPlayer()
	if r.Setting.GetmMode() == DEF_MODE_TWO {
		r.CurColor = REVERSI_STS_BLACK
	}
	r.Reversi.SetMasuCnt(r.Setting.GetmMasuCnt())
	r.Reversi.Reset()
	if r.Setting.GetmMode() == DEF_MODE_ONE {
		if r.CurColor == REVERSI_STS_WHITE {
			pCnt := r.Reversi.GetPointCnt(REVERSI_STS_BLACK)
			pInfo := r.Reversi.GetPoint(REVERSI_STS_BLACK, rand.Intn(pCnt))
			if pInfo != nil {
				r.Reversi.SetMasuSts(REVERSI_STS_BLACK, pInfo.GetY(), pInfo.GetX())
			}
		}
	}
	r.PlayLock = 1
	r.GameEndSts = 0
	r.Undone = false
	r.Partial = false
	r.DrawUpdateForcibly(r.Setting.GetmAssist())
	r.ExecMessage(LC_MSG_DRAW_END, nil)
}

// GameEndAnimExec records the end animation, which clears the board and lays
// out the stones by color. The stones on the board itself move too. It does
// nothing if the animation is off. It always returns 0.
func (r *ReversiPlay) GameEndAnimExec() int {
	var bCnt int
	var wCnt int
	ret := 0
	if r.Setting.GetmEndAnim() == DEF_END_ANIM_ON {
		bCnt = r.Reversi.GetBetCnt(REVERSI_STS_BLACK)
		wCnt = r.Reversi.GetBetCnt(REVERSI_STS_WHITE)
		r.ExecMessage(LC_MSG_CUR_COL_ERASE, nil)
		r.ExecMessage(LC_MSG_CUR_STS_ERASE, nil)
		r.WaitLocal(r.Setting.GetmEndInterVal())
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				r.Reversi.SetMasuStsForcibly(REVERSI_STS_NONE, i, j)
			}
		}
		r.ExecMessage(LC_MSG_ERASE_ALL, nil)
		r.sendLastMove()
		bCnt2 := 0
		wCnt2 := 0
		bEnd := 0
		wEnd := 0
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				if bCnt2 < bCnt {
					bCnt2++
					r.Reversi.SetMasuStsForcibly(REVERSI_STS_BLACK, i, j)
					r.SendDrawMsg(i, j)
				} else {
					bEnd = 1
				}
				if wCnt2 < wCnt {
					wCnt2++
					r.Reversi.SetMasuStsForcibly(REVERSI_STS_WHITE, (r.Setting.GetmMasuCnt()-1)-i, (r.Setting.GetmMasuCnt()-1)-j)
					r.SendDrawMsg((r.Setting.GetmMasuCnt()-1)-i, (r.Setting.GetmMasuCnt()-1)-j)
				} else {
					wEnd = 1
				}
				if bEnd == 1 && wEnd == 1 {
					break
				} else {
					r.WaitLocal(r.Setting.GetmEndDrawInterVal())
				}
			}
		}
		ret = 0
	}
	return ret
}

// SendDrawMsg records an event that draws one square, like SendDrawInfoMsg.
func (r *ReversiPlay) SendDrawMsg(y int, x int) {
	mTmpPoint := NewReversiPoint()
	mTmpPoint.SetY(y)
	mTmpPoint.SetX(x)
	r.ExecMessage(LC_MSG_DRAW, mTmpPoint)
}

// SendDrawInfoMsg records an event that draws one square with its legal-move
// mark.
func (r *ReversiPlay) SendDrawInfoMsg(y int, x int) {
	mTmpPoint := NewReversiPoint()
	mTmpPoint.SetY(y)
	mTmpPoint.SetX(x)
	r.ExecMessage(LC_MSG_DRAW_INFO, mTmpPoint)
}

// ExecMessage records the events for one of the LC_MSG values. The values for
// a single square need msgPoint; the others ignore it. LC_MSG_DRAW_END records
// nothing and sets PlayLock to 0.
func (r *ReversiPlay) ExecMessage(what int, msgPoint *ReversiPoint) {
	var dMode int
	var dBack int
	var dCnt int
	switch what {
	case LC_MSG_DRAW:
		dMode = r.Reversi.GetMasuSts(msgPoint.GetY(), msgPoint.GetX())
		dBack = r.Reversi.GetMasuStsEna(r.CurColor, msgPoint.GetY(), msgPoint.GetX())
		dCnt = r.Reversi.GetMasuStsCnt(r.CurColor, msgPoint.GetY(), msgPoint.GetX())
		r.DrawSingleLocal(msgPoint.GetY(), msgPoint.GetX(), dMode, dBack, strconv.Itoa(dCnt))
	case LC_MSG_ERASE:
		r.DrawSingleLocal(msgPoint.GetY(), msgPoint.GetX(), 0, 0, "0")
	case LC_MSG_DRAW_INFO:
		dMode = r.Reversi.GetMasuSts(msgPoint.GetY(), msgPoint.GetX())
		dBack = r.Reversi.GetMasuStsEna(r.CurColor, msgPoint.GetY(), msgPoint.GetX())
		dCnt = r.Reversi.GetMasuStsCnt(r.CurColor, msgPoint.GetY(), msgPoint.GetX())
		r.DrawSingleLocal(msgPoint.GetY(), msgPoint.GetX(), dMode, dBack, strconv.Itoa(dCnt))
	case LC_MSG_ERASE_INFO:
		dMode = r.Reversi.GetMasuSts(msgPoint.GetY(), msgPoint.GetX())
		r.DrawSingleLocal(msgPoint.GetY(), msgPoint.GetX(), dMode, 0, "0")
	case LC_MSG_DRAW_ALL:
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				dMode = r.Reversi.GetMasuSts(i, j)
				dBack = r.Reversi.GetMasuStsEna(r.CurColor, i, j)
				dCnt = r.Reversi.GetMasuStsCnt(r.CurColor, i, j)
				r.DrawSingleLocal(i, j, dMode, dBack, strconv.Itoa(dCnt))
			}
		}
	case LC_MSG_ERASE_ALL:
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				r.DrawSingleLocal(i, j, 0, 0, "0")
			}
		}
	case LC_MSG_DRAW_INFO_ALL:
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				dMode = r.Reversi.GetMasuSts(i, j)
				dBack = r.Reversi.GetMasuStsEna(r.CurColor, i, j)
				dCnt = r.Reversi.GetMasuStsCnt(r.CurColor, i, j)
				r.DrawSingleLocal(i, j, dMode, dBack, strconv.Itoa(dCnt))
			}
		}
	case LC_MSG_ERASE_INFO_ALL:
		for i := 0; i < r.Setting.GetmMasuCnt(); i++ {
			for j := 0; j < r.Setting.GetmMasuCnt(); j++ {
				dMode = r.Reversi.GetMasuSts(i, j)
				r.DrawSingleLocal(i, j, dMode, 0, "0")
			}
		}
	case LC_MSG_DRAW_END:
		r.PlayLock = 0
	case LC_MSG_CUR_COL:
		tmpStr := ""
		if r.Setting.GetmMode() == DEF_MODE_ONE {
			if r.CurColor == REVERSI_STS_BLACK {
				tmpStr = "あなたはプレイヤー1です "
			} else {
				tmpStr = "あなたはプレイヤー2です "
			}
		} else {
			if r.CurColor == REVERSI_STS_BLACK {
				tmpStr = "プレイヤー1の番です "
			} else {
				tmpStr = "プレイヤー2の番です "
			}
		}
		r.CurColMsgLocal(tmpStr)
	case LC_MSG_CUR_COL_ERASE:
		r.CurColMsgLocal("")
	case LC_MSG_CUR_STS:
		tmpStr := "プレイヤー1 = " + strconv.Itoa(r.Reversi.GetBetCnt(REVERSI_STS_BLACK)) + " プレイヤー2 = " + strconv.Itoa(r.Reversi.GetBetCnt(REVERSI_STS_WHITE))
		r.CurStsMsgLocal(tmpStr)
	case LC_MSG_CUR_STS_ERASE:
		r.CurStsMsgLocal("")
	case LC_MSG_MSG_DLG:
		// Intentionally no action for message dialog notifications.
	case LC_MSG_DRAW_ALL_RESET:
		// Intentionally no action for full-board reset notifications.
	}
}

// ViewMsgDlgLocal records a ViewMsgDlg event.
func (r *ReversiPlay) ViewMsgDlgLocal(title string, msg string) {
	r.Events = append(r.Events, ReversiEvent{Kind: ViewMsgDlg, Title: title, Text: msg})
}

// DrawSingleLocal records a DrawSingle event. The stone is sts, bk is a value
// of GetMasuStsEna, and text is the number of stones a move would capture.
func (r *ReversiPlay) DrawSingleLocal(y int, x int, sts int, bk int, text string) {
	r.Events = append(r.Events, ReversiEvent{Kind: DrawSingle, Y: y, X: x, Sts: sts, Bk: bk, Text: text})
}

// CurColMsgLocal records a CurColMsg event.
func (r *ReversiPlay) CurColMsgLocal(text string) {
	r.Events = append(r.Events, ReversiEvent{Kind: CurColMsg, Text: text})
}

// CurStsMsgLocal records a CurStsMsg event.
func (r *ReversiPlay) CurStsMsgLocal(text string) {
	r.Events = append(r.Events, ReversiEvent{Kind: CurStsMsg, Text: text})
}

// WaitLocal records a Wait event of time milliseconds. It does not wait
// itself.
func (r *ReversiPlay) WaitLocal(time int) {
	r.Events = append(r.Events, ReversiEvent{Kind: Wait, WaitMs: time})
}

// TakeEvents returns the recorded events and clears the event list.
func (r *ReversiPlay) TakeEvents() []ReversiEvent {
	events := r.Events
	r.Events = nil
	return events
}

// Play executes a move using the game rules.
func (r *ReversiPlay) Play(y, x int) {
	r.ReversiPlay(y, x)
	r.sendMoves()
}

// Redraw records events that draw the whole board without changing the game.
func (r *ReversiPlay) Redraw() {
	if !r.Ended() {
		r.DrawUpdateForcibly(r.Setting.GetmAssist())
		return
	}
	r.DrawUpdateForcibly(DEF_ASSIST_OFF)
	// The page asks for this when it missed a reply, perhaps the one with the result.
	r.sendResult()
}

// sendResult records the winner and the message about the end of the game.
func (r *ReversiPlay) sendResult() {
	black, white := r.Reversi.GetBetCnt(REVERSI_STS_BLACK), r.Reversi.GetBetCnt(REVERSI_STS_WHITE)
	winner, text := REVERSI_STS_NONE, "引き分けです。"
	if black != white {
		winner = REVERSI_STS_BLACK
		if white > black {
			winner = REVERSI_STS_WHITE
		}
		switch {
		case r.Setting.GetmMode() == DEF_MODE_TWO:
			text = "プレイヤー" + strconv.Itoa(winner) + "の勝ちです。"
		case winner == r.CurColor:
			text = "あなたの勝ちです。"
		default:
			text = "あなたの負けです。"
		}
	}
	result := ReversiEvent{Kind: GameResult, Sts: winner}
	if r.Setting.GetmMode() == DEF_MODE_ONE {
		if r.Undone {
			// Without a player, the page does not count the game.
			text += "\n待ったを使ったので、戦績には数えません。"
		} else {
			result.Player, result.Level = r.CurColor, r.Setting.GetmType()
		}
	}
	r.Events = append(r.Events, result)
	r.ViewMsgDlgLocal("ゲーム終了", "プレイヤー1 = "+strconv.Itoa(black)+" プレイヤー2 = "+strconv.Itoa(white)+"\n"+text)
}

// sendLastMove records the square of the last move. The end animation sorts the
// stones, and a Partial game can have no moves yet: then there is none.
func (r *ReversiPlay) sendLastMove() {
	event := ReversiEvent{Kind: LastMove, Y: -1, X: -1}
	sorted := r.Ended() && r.Setting.GetmEndAnim() == DEF_END_ANIM_ON
	if count := r.Reversi.GetHistoryCnt(); count > 0 && !sorted {
		point := r.Reversi.GetHistory(count - 1).GetPoint()
		event.Y, event.X = point.GetY(), point.GetX()
	}
	r.Events = append(r.Events, event)
}

// applyGameSpd sets the intervals that belong to the selected game speed.
func (r *ReversiPlay) applyGameSpd() {
	if r.Setting.GetmGameSpd() == DEF_GAME_SPD_FAST {
		r.Setting.SetmPlayDrawInterVal(DEF_GAME_SPD_FAST_VAL)
		r.Setting.SetmPlayCpuInterVal(DEF_GAME_SPD_FAST_VAL2)
	} else if r.Setting.GetmGameSpd() == DEF_GAME_SPD_MID {
		r.Setting.SetmPlayDrawInterVal(DEF_GAME_SPD_MID_VAL)
		r.Setting.SetmPlayCpuInterVal(DEF_GAME_SPD_MID_VAL2)
	} else {
		r.Setting.SetmPlayDrawInterVal(DEF_GAME_SPD_SLOW_VAL)
		r.Setting.SetmPlayCpuInterVal(DEF_GAME_SPD_SLOW_VAL2)
	}
}
