package domain

import (
	"fmt"
	"testing"
)

// TestCheckEdgeSeesTheWholeLine checks the last square of the line in every
// direction: mirrored positions must get the same answer.
func TestCheckEdgeSeesTheWholeLine(t *testing.T) {
	for _, size := range []int{DEF_MASU_CNT_6_VAL, DEF_MASU_CNT_8_VAL} {
		last := size - 1
		for _, corner := range [][2]int{{0, 0}, {0, last}, {last, 0}, {last, last}} {
			down, right := 1, 1
			if corner[0] != 0 {
				down = -1
			}
			if corner[1] != 0 {
				right = -1
			}
			for _, step := range [][2]int{{0, right}, {down, 0}, {down, right}} {
				at := func(n int) (int, int) { return corner[0] + n*step[0], corner[1] + n*step[1] }
				for _, test := range []struct {
					name           string
					beforeEnd, end int
					want           int
				}{
					{"own stone at the end", REVERSI_STS_NONE, REVERSI_STS_BLACK, 1},
					{"opposing stone at the end", REVERSI_STS_BLACK, REVERSI_STS_WHITE, 0},
				} {
					y, x := at(1)
					t.Run(fmt.Sprintf("size %d, square %d,%d, %s", size, y, x, test.name), func(t *testing.T) {
						r := NewReversi(size, size)
						for i := range size {
							for j := range size {
								r.SetMasuStsForcibly(REVERSI_STS_NONE, i, j)
							}
						}
						endY, endX := at(last)
						r.SetMasuStsForcibly(test.end, endY, endX)
						nextY, nextX := at(last - 1)
						r.SetMasuStsForcibly(test.beforeEnd, nextY, nextX)
						if got := r.CheckEdge(REVERSI_STS_BLACK, y, x); got != test.want {
							t.Errorf("CheckEdge = %d, want %d", got, test.want)
						}
					})
				}
			}
		}
	}
}
