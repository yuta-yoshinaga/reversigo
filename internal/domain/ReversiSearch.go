package domain

import "slices"

// searchBudget limits the squares that the strong CPU looks at for one move. It
// counts work instead of time, so that the CPU plays alike on every machine.
const searchBudget = 300_000

// fairBudgetPerSquare is the budget of the fairly strong CPU for each square of
// the board.
const fairBudgetPerSquare = 100

const (
	searchInfinity = 1 << 30
	// A stone more at the end of the game outweighs every estimate.
	searchStoneValue = 100_000
	searchOutside    = -1
)

// reversiSearch looks ahead from a copy of a board. The copy has a border, so
// that a line of stones always ends inside it.
type reversiSearch struct {
	board      []int
	directions [8]int
	squares    []searchSquare // the most valuable squares first
	flipped    []int          // stones turned by the moves that lead to board
	budget     int
	exhausted  bool
}

type searchSquare struct {
	at, value int
	corner    int // the corner beside this square, or 0
}

func newReversiSearch(board []int, size, budget int) *reversiSearch {
	width := size + 2
	s := &reversiSearch{
		board:      make([]int, width*width),
		directions: [8]int{-width - 1, -width, -width + 1, -1, 1, width - 1, width, width + 1},
		budget:     budget,
	}
	for i := range s.board {
		s.board[i] = searchOutside
	}
	for i, stone := range board {
		y, x := i/size, i%size
		at := s.at(y, x, size)
		s.board[at] = stone
		s.squares = append(s.squares, s.square(y, x, size))
	}
	slices.SortStableFunc(s.squares, func(a, b searchSquare) int { return b.value - a.value })
	return s
}

func (s *reversiSearch) at(y, x, size int) int { return (y+1)*(size+2) + x + 1 }

// square rates a square by its distance to the edges, for boards of any size. A
// stone beside an empty corner helps the opponent to take that corner.
func (s *reversiSearch) square(y, x, size int) searchSquare {
	dy, dx := min(y, size-1-y), min(x, size-1-x)
	near, far := min(dy, dx), max(dy, dx)
	square := searchSquare{at: s.at(y, x, size)}
	switch {
	case far == 0:
		square.value = 100
	case far == 1:
		square.value = -25
		if near == 1 {
			square.value = -50
		}
		cy, cx := 0, 0
		if y > dy {
			cy = size - 1
		}
		if x > dx {
			cx = size - 1
		}
		square.corner = s.at(cy, cx, size)
	case near == 0:
		square.value = 8
	case near == 1:
		square.value = -2
	default:
		square.value = 1
	}
	return square
}

// cpuBudget returns the budget for a move of the CPU in one reply, counted from
// 0. The CPU moves again while the player has to pass, so the budgets shrink to
// keep the whole reply quick.
func cpuBudget(move int) int { return searchBudget >> min(move, 62) }

// levelBudget returns how much of budget a level uses for one move. The fairly
// strong CPU gets a small part that grows with the board, because the same
// budget would make it weak on a large board and nearly perfect on a small one.
func levelBudget(level, size, budget int) int {
	if level == DEF_TYPE_FAIR {
		return min(budget, fairBudgetPerSquare*size*size)
	}
	return budget
}

// best returns the moves that lead to the best position for color, as indexes
// into moves. It searches one move deeper each time and keeps the result of the
// last search that the budget allowed to finish.
func (s *reversiSearch) best(moves []int, color int) []int {
	empty := 0
	for _, stone := range s.board {
		if stone == REVERSI_STS_NONE {
			empty++
		}
	}
	order := make([]int, len(moves))
	for i := range order {
		order[i] = i
	}
	var best []int
	for depth := 0; depth < empty; depth++ {
		var equal []int
		value := -searchInfinity
		for _, i := range order {
			mark := len(s.flipped)
			s.play(moves[i], color)
			// The window lets a move that is just as good through.
			v := -s.search(opponent(color), depth, -searchInfinity, -(value - 1))
			s.undo(moves[i], color, mark)
			// The shallowest search always finishes.
			if s.exhausted && depth > 0 {
				return best
			}
			if v > value {
				value, equal = v, equal[:0]
			}
			if v == value {
				equal = append(equal, i)
			}
		}
		best = equal
		// Good moves first: they let the next search skip more of the others.
		order = slices.DeleteFunc(order, func(i int) bool { return slices.Contains(best, i) })
		order = append(slices.Clone(best), order...)
		if s.exhausted {
			break
		}
	}
	return best
}

// search returns the value of the board for color, who moves next.
func (s *reversiSearch) search(color, depth, alpha, beta int) int {
	if depth == 0 {
		return s.estimate(color)
	}
	if s.spend(); s.exhausted {
		return 0 // best ignores this search
	}
	value, moved := -searchInfinity, false
	for _, square := range s.squares {
		mark := len(s.flipped)
		if s.board[square.at] != REVERSI_STS_NONE || !s.play(square.at, color) {
			continue
		}
		moved = true
		value = max(value, -s.search(opponent(color), depth-1, -beta, -alpha))
		s.undo(square.at, color, mark)
		if s.exhausted {
			return 0
		}
		alpha = max(alpha, value)
		if alpha >= beta {
			break
		}
	}
	if moved {
		return value
	}
	if s.canMove(opponent(color)) {
		return -s.search(opponent(color), depth, -beta, -alpha)
	}
	return s.stones(color) * searchStoneValue
}

func (s *reversiSearch) spend() {
	s.budget -= len(s.squares)
	s.exhausted = s.exhausted || s.budget < 0
}

// estimate rates the squares both colors hold and the moves they can choose from.
func (s *reversiSearch) estimate(color int) int {
	s.spend()
	value, own, other := 0, 0, 0
	for _, square := range s.squares {
		switch s.board[square.at] {
		case REVERSI_STS_NONE:
			if s.legal(square.at, color) {
				own++
			}
			if s.legal(square.at, opponent(color)) {
				other++
			}
		case color:
			value += s.value(square)
		default:
			value -= s.value(square)
		}
	}
	if own == 0 && other == 0 {
		return s.stones(color) * searchStoneValue
	}
	return value + 6*(own-other)
}

func (s *reversiSearch) value(square searchSquare) int {
	if square.corner != 0 && s.board[square.corner] != REVERSI_STS_NONE {
		return 8
	}
	return square.value
}

func (s *reversiSearch) stones(color int) int {
	difference := 0
	for _, square := range s.squares {
		switch s.board[square.at] {
		case REVERSI_STS_NONE:
		case color:
			difference++
		default:
			difference--
		}
	}
	return difference
}

func (s *reversiSearch) canMove(color int) bool {
	for _, square := range s.squares {
		if s.board[square.at] == REVERSI_STS_NONE && s.legal(square.at, color) {
			return true
		}
	}
	return false
}

// legal reports whether color turns a stone by moving to the empty square at.
func (s *reversiSearch) legal(at, color int) bool {
	other := opponent(color)
	for _, step := range s.directions {
		i := at + step
		if s.board[i] != other {
			continue
		}
		for s.board[i] == other {
			i += step
		}
		if s.board[i] == color {
			return true
		}
	}
	return false
}

// play moves to the empty square at. It changes nothing and returns false when
// that turns no stone.
func (s *reversiSearch) play(at, color int) bool {
	other, mark := opponent(color), len(s.flipped)
	for _, step := range s.directions {
		i := at + step
		for s.board[i] == other {
			i += step
		}
		if s.board[i] != color {
			continue
		}
		for i -= step; i != at; i -= step {
			s.board[i] = color
			s.flipped = append(s.flipped, i)
		}
	}
	if len(s.flipped) == mark {
		return false
	}
	s.board[at] = color
	return true
}

// undo takes back a move after which flipped had mark entries less.
func (s *reversiSearch) undo(at, color, mark int) {
	for _, i := range s.flipped[mark:] {
		s.board[i] = opponent(color)
	}
	s.flipped = s.flipped[:mark]
	s.board[at] = REVERSI_STS_NONE
}

func opponent(color int) int {
	if color == REVERSI_STS_BLACK {
		return REVERSI_STS_WHITE
	}
	return REVERSI_STS_BLACK
}
