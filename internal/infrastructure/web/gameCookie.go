package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

const (
	gameCookieName = "reversi-game"
	gameCookiePath = "/FrontController"
	// The formats name the order of the fields in encodeGame. Add a new one for
	// other fields, and keep reading the one before it, so that a deploy does not
	// end the games in progress.
	movesFormat = "2"
	boardFormat = "1" // Without the moves. Written by v1.4.0 and older, and for the games they started.
	gameFields  = 10
)

// encodeGame writes the unfinished game as numbers separated by dots: the
// settings, whether a move was taken back, and two digits in base 36 for
// each move. For a game whose moves are not known, the last two are the color to
// move and one digit for each square.
func encodeGame(game *domain.ReversiPlay) string {
	s := game.GetmSetting()
	format, flag := movesFormat, 0
	var state strings.Builder
	if game.Partial {
		format, flag = boardFormat, game.GetmCurColor()
		for _, stone := range game.Board() {
			state.WriteString(strconv.Itoa(stone))
		}
	} else {
		if game.Undone {
			flag = 1
		}
		for _, move := range game.Moves() {
			state.WriteString(strconv.FormatInt(int64(move.Y), 36) + strconv.FormatInt(int64(move.X), 36))
		}
	}
	var b strings.Builder
	b.WriteString(format)
	for _, n := range []int{s.Mode, s.Type, s.Player, s.Assist, s.GameSpd, s.EndAnim, s.MasuCnt, flag} {
		b.WriteString("." + strconv.Itoa(n))
	}
	return b.String() + "." + state.String()
}

// decodeGame reads what encodeGame wrote. The player can edit the value, so it
// is not trusted: the domain checks everything that is read here.
func decodeGame(value string) (*domain.ReversiPlay, error) {
	if len(value) > 64+2*domain.DEF_MASU_CNT_MAX_VAL*domain.DEF_MASU_CNT_MAX_VAL {
		return nil, fmt.Errorf("saved game has %d bytes", len(value))
	}
	fields := strings.Split(value, ".")
	if len(fields) != gameFields || fields[0] != movesFormat && fields[0] != boardFormat {
		return nil, fmt.Errorf("unknown saved game format")
	}
	s := domain.NewReversiSetting()
	var flag int
	for i, target := range []*int{&s.Mode, &s.Type, &s.Player, &s.Assist, &s.GameSpd, &s.EndAnim, &s.MasuCnt, &flag} {
		n, err := strconv.Atoi(fields[i+1])
		if err != nil {
			return nil, fmt.Errorf("read saved game: %w", err)
		}
		*target = n
	}
	state := fields[gameFields-1]
	if fields[0] == boardFormat {
		board := make([]int, 0, len(state))
		for _, digit := range []byte(state) {
			board = append(board, int(digit)-'0')
		}
		return domain.RestoreReversiPlay(s, board, flag)
	}
	if len(state)%2 != 0 {
		return nil, fmt.Errorf("moves have %d digits", len(state))
	}
	moves := make([]domain.ReversiMove, len(state)/2)
	for i := range moves {
		square, err := strconv.ParseUint(state[2*i:2*i+2], 36, 16)
		if err != nil {
			return nil, fmt.Errorf("read moves: %w", err)
		}
		moves[i] = domain.ReversiMove{Y: int(square / 36), X: int(square % 36)}
	}
	return domain.ReplayReversiPlay(s, moves, flag != 0)
}

// gameCookie keeps the game in the browser, because the server loses its
// sessions when it restarts. It expires at once when there is nothing to continue.
func gameCookie(r *http.Request, game *domain.ReversiPlay, maxAge int) *http.Cookie {
	cookie := &http.Cookie{Name: gameCookieName, Path: gameCookiePath, MaxAge: maxAge, Secure: overHTTPS(r), HttpOnly: true, SameSite: http.SameSiteLaxMode}
	if game.Ended() {
		cookie.MaxAge = -1
	} else {
		cookie.Value = encodeGame(game)
	}
	return cookie
}

// overHTTPS reports whether the browser uses HTTPS. Render ends TLS in front of
// the server, and local HTTP must keep working.
func overHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}
