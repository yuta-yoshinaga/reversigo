package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

// restart moves the player to a new server that has none of the stored games.
func restart(t *testing.T, client *player) {
	t.Helper()
	old, err := url.Parse(client.url)
	if err != nil {
		t.Fatal(err)
	}
	next := newTestServer(t)
	target, err := url.Parse(next.URL + "/FrontController")
	if err != nil {
		t.Fatal(err)
	}
	cookies := client.Jar.Cookies(old)
	for _, cookie := range cookies {
		if cookie.Name == gameCookieName {
			cookie.Path = "/FrontController" // The jar does not report the path.
		}
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(target, cookies)
	client.Jar, client.url = jar, target.String()
}

func settingForm(t *testing.T, command string, change func(*domain.ReversiSetting)) url.Values {
	t.Helper()
	setting := domain.NewReversiSetting()
	change(setting)
	para, err := json.Marshal(setting)
	if err != nil {
		t.Fatal(err)
	}
	return url.Values{"func": {command}, "para": {string(para)}}
}

// TestGameContinuesAfterEveryRestart plays a whole two-player game twice, once
// with a restart before every move. Every reply must be the same.
func TestGameContinuesAfterEveryRestart(t *testing.T) {
	for _, size := range []int{6, 8} {
		change := func(s *domain.ReversiSetting) {
			s.SetmMode(domain.DEF_MODE_TWO)
			s.SetmMasuCnt(size)
			s.SetmGameSpd(domain.DEF_GAME_SPD_SLOW)
		}
		steady, restarted := newPlayer(t, newTestServer(t)), newPlayer(t, newTestServer(t))
		start := settingForm(t, "setSetting", change)
		opening := send(t, steady, start)
		if send(t, restarted, start) != opening {
			t.Fatal("the games start differently")
		}
		moves, ended := 0, false
		for progressed := true; progressed && !ended; {
			progressed = false
			for square := 0; square < size*size && !ended; square++ {
				form := move(square/size, square%size)
				want := send(t, steady, form)
				if strings.Contains(want, illegalMoveMessage) {
					continue
				}
				restart(t, restarted)
				if got := send(t, restarted, form); got != want {
					t.Fatalf("size %d, move %d: reply after a restart differs\n got: %.300s\nwant: %.300s", size, moves+1, got, want)
				}
				moves++
				progressed = true
				ended = strings.Contains(want, "ゲーム終了")
			}
		}
		if !ended {
			t.Fatalf("size %d: the game did not end after %d moves", size, moves)
		}
		if send(t, steady, settingForm(t, "resume", change)) != opening {
			t.Errorf("size %d: resume after the end did not start a new game", size)
		}
		restart(t, restarted)
		assertGameLost(t, restarted, move(0, 0))
	}
}

func TestResume(t *testing.T) {
	two := func(s *domain.ReversiSetting) { s.SetmMode(domain.DEF_MODE_TWO) }
	for _, restarts := range []bool{false, true} {
		client := newPlayer(t, newTestServer(t))
		// A first visit has no game to continue.
		if got, want := send(t, client, settingForm(t, "resume", two)), send(t, client, settingForm(t, "setSetting", two)); got != want {
			t.Fatal("the first resume did not start a new game")
		}
		send(t, client, move(2, 4))
		board := send(t, client, url.Values{"func": {"redraw"}})
		if restarts {
			restart(t, client)
			// The cookie does not hold the last move, so only its mark is missing.
			const marked, unmarked = `"LastMove","Param1":"2","Param2":"4"`, `"LastMove","Param1":"-1","Param2":"-1"`
			if !strings.Contains(board, marked) {
				t.Fatal("redraw does not mark the last move")
			}
			board = strings.Replace(board, marked, unmarked, 1)
		}
		if got := send(t, client, settingForm(t, "resume", two)); got != board {
			t.Errorf("restart=%v: resume did not draw the current game", restarts)
		}
		if got := send(t, client, move(2, 5)); strings.Contains(got, illegalMoveMessage) {
			t.Errorf("restart=%v: white's reply was rejected after resume", restarts)
		}
		// The page draws the board from its own settings, so other settings need a new game.
		larger := func(s *domain.ReversiSetting) { two(s); s.SetmMasuCnt(10) }
		if got, want := send(t, client, settingForm(t, "resume", larger)), send(t, client, settingForm(t, "setSetting", larger)); got != want {
			t.Errorf("restart=%v: resume with another board size did not start a new game", restarts)
		}
	}
}

// TestStoredGameWinsOverCookie sends an older game cookie with a live session,
// as after a move whose reply was lost.
func TestStoredGameWinsOverCookie(t *testing.T) {
	client := newPlayer(t, newTestServer(t))
	target, err := url.Parse(client.url)
	if err != nil {
		t.Fatal(err)
	}
	startTwoPlayerGame(t, client)
	var older *http.Cookie
	for _, cookie := range client.Jar.Cookies(target) {
		if cookie.Name == gameCookieName {
			older = cookie
		}
	}
	if older == nil {
		t.Fatal("the game cookie is missing")
	}
	older.Path = gameCookiePath
	send(t, client, move(2, 4))
	want := send(t, client, url.Values{"func": {"redraw"}})
	client.Jar.SetCookies(target, []*http.Cookie{older})
	if got := send(t, client, url.Values{"func": {"redraw"}}); got != want {
		t.Error("the older game cookie replaced the stored game")
	}
}

// TestGameCookieKeepsEverySetting changes one setting at a time.
func TestGameCookieKeepsEverySetting(t *testing.T) {
	changes := map[string]func(*domain.ReversiSetting){
		"defaults": func(*domain.ReversiSetting) {},
		"mode":     func(s *domain.ReversiSetting) { s.SetmMode(domain.DEF_MODE_TWO) },
		"type":     func(s *domain.ReversiSetting) { s.SetmType(domain.DEF_TYPE_EASY) },
		"player":   func(s *domain.ReversiSetting) { s.SetmPlayer(domain.REVERSI_STS_WHITE) },
		"assist":   func(s *domain.ReversiSetting) { s.SetmAssist(domain.DEF_ASSIST_OFF) },
		"speed":    func(s *domain.ReversiSetting) { s.SetmGameSpd(domain.DEF_GAME_SPD_SLOW) },
		"end":      func(s *domain.ReversiSetting) { s.SetmEndAnim(domain.DEF_END_ANIM_OFF) },
		"size":     func(s *domain.ReversiSetting) { s.SetmMasuCnt(10) },
	}
	for name, change := range changes {
		setting := domain.NewReversiSetting()
		change(setting)
		original := domain.NewReversiPlay()
		original.GetmSetting().Copy(setting)
		original.Reset()
		restored, err := decodeGame(encodeGame(original))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got, want := *restored.GetmSetting(), *original.GetmSetting(); got != want {
			t.Errorf("%s: restored setting = %+v, want %+v", name, got, want)
		}
		if !restored.CanContinue(setting) {
			t.Errorf("%s: the game cannot continue with its own setting", name)
		}
		for otherName, other := range changes {
			if otherName == name {
				continue
			}
			different := domain.NewReversiSetting()
			other(different)
			if restored.CanContinue(different) {
				t.Errorf("a game with %q changed continues with the setting for %q", name, otherName)
			}
		}
	}
}

// TestInvalidGameCookie checks that a damaged or edited cookie counts as a lost game.
func TestInvalidGameCookie(t *testing.T) {
	app, err := NewReversiWeb("../../../public", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	start := "1.1.2.1.1.1.1.6.1." + "000000" + "000000" + "001200" + "002100" + "000000" + "000000"
	post := func(value string, form url.Values) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/FrontController", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Cookie", sessionName+"=old; "+gameCookieName+"="+value)
		w := httptest.NewRecorder()
		app.Handler().ServeHTTP(w, r)
		return w
	}
	if w := post(start, move(1, 3)); w.Code != http.StatusOK || strings.Contains(w.Body.String(), illegalMoveMessage) {
		t.Fatalf("valid cookie: status=%d body=%.200s, want the move accepted", w.Code, w.Body)
	}
	for name, value := range map[string]string{
		"empty":            "",
		"garbage":          "%%%",
		"other version":    "2" + start[1:],
		"missing field":    strings.TrimPrefix(start, "1."),
		"not a number":     strings.Replace(start, ".2.", ".x.", 1),
		"unknown CPU type": strings.Replace(start, ".2.", ".9.", 1),
		"short board":      start[:len(start)-1],
		"long board":       start + "0",
		"very long":        start + strings.Repeat("0", 1<<20),
		"size too large":   strings.Replace(start, ".6.", ".1000.", 1),
		"negative size":    strings.Replace(start, ".6.", ".-6.", 1),
		"unknown stone":    strings.Replace(start, "12", "13", 1),
		"no turn":          strings.Replace(start, ".6.1.", ".6.0.", 1),
		"empty board":      start[:18] + strings.Repeat("0", 36),
	} {
		t.Run(name, func(t *testing.T) {
			if w := post(value, move(1, 3)); w.Code != http.StatusConflict {
				t.Errorf("status=%d, want 409", w.Code)
			}
		})
	}
}

// TestCookiesSecure checks that the cookies are limited to HTTPS on Render,
// which ends TLS in front of the server, and still work over local HTTP.
func TestCookiesSecure(t *testing.T) {
	app, err := NewReversiWeb("../../../public", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for proto, want := range map[string]bool{"https": true, "http": false, "": false} {
		r := httptest.NewRequest(http.MethodPost, "/FrontController", strings.NewReader("func=reset"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Forwarded-Proto", proto)
		w := httptest.NewRecorder()
		app.Handler().ServeHTTP(w, r)
		found := map[string]bool{}
		for _, cookie := range w.Result().Cookies() {
			found[cookie.Name] = true
			if cookie.Secure != want {
				t.Errorf("X-Forwarded-Proto %q: %s Secure = %v, want %v", proto, cookie.Name, cookie.Secure, want)
			}
		}
		for _, name := range []string{sessionName, gameCookieName} {
			if !found[name] {
				t.Errorf("X-Forwarded-Proto %q: no cookie %s", proto, name)
			}
		}
	}
}

func TestGameCookie(t *testing.T) {
	server := newTestServer(t)
	largest := func(s *domain.ReversiSetting) { s.SetmMasuCnt(domain.DEF_MASU_CNT_MAX_VAL) }
	res, err := http.PostForm(server.URL+"/FrontController", settingForm(t, "setSetting", largest))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	for _, cookie := range res.Cookies() {
		if cookie.Name != gameCookieName {
			continue
		}
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/FrontController" || cookie.MaxAge <= 0 {
			t.Errorf("unexpected attributes: %+v", cookie)
		}
		// Browsers drop cookies over 4096 bytes.
		if size := len(cookie.String()); size > 1024 {
			t.Errorf("cookie for the largest board is %d bytes, want at most 1024", size)
		}
		return
	}
	t.Fatal("the game cookie is missing")
}
