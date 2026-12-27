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
	// gameFormat names the order of the fields below. Change it with them, so
	// that cookies written by an older server are ignored.
	gameFormat = "1"
	gameFields = 10
)

// encodeGame writes the unfinished game as numbers separated by dots, followed
// by one digit for each square.
func encodeGame(game *domain.ReversiPlay) string {
	s := game.GetmSetting()
	var b strings.Builder
	b.WriteString(gameFormat)
	for _, n := range []int{s.Mode, s.Type, s.Player, s.Assist, s.GameSpd, s.EndAnim, s.MasuCnt, game.GetmCurColor()} {
		b.WriteString("." + strconv.Itoa(n))
	}
	b.WriteByte('.')
	for _, stone := range game.Board() {
		b.WriteString(strconv.Itoa(stone))
	}
	return b.String()
}

// decodeGame reads what encodeGame wrote. The player can edit the value, so it
// is not trusted: the domain checks everything that is read here.
func decodeGame(value string) (*domain.ReversiPlay, error) {
	if len(value) > 64+domain.DEF_MASU_CNT_MAX_VAL*domain.DEF_MASU_CNT_MAX_VAL {
		return nil, fmt.Errorf("saved game has %d bytes", len(value))
	}
	fields := strings.Split(value, ".")
	if len(fields) != gameFields || fields[0] != gameFormat {
		return nil, fmt.Errorf("unknown saved game format")
	}
	s := domain.NewReversiSetting()
	var turn int
	for i, target := range []*int{&s.Mode, &s.Type, &s.Player, &s.Assist, &s.GameSpd, &s.EndAnim, &s.MasuCnt, &turn} {
		n, err := strconv.Atoi(fields[i+1])
		if err != nil {
			return nil, fmt.Errorf("read saved game: %w", err)
		}
		*target = n
	}
	board := make([]int, 0, len(fields[gameFields-1]))
	for _, digit := range []byte(fields[gameFields-1]) {
		board = append(board, int(digit)-'0')
	}
	return domain.RestoreReversiPlay(s, board, turn)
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
