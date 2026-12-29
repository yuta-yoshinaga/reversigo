package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"slices"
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
			s.Mode = domain.DEF_MODE_TWO
			s.MasuCnt = size
			s.GameSpd = domain.DEF_GAME_SPD_SLOW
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
	two := func(s *domain.ReversiSetting) { s.Mode = domain.DEF_MODE_TWO }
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
		}
		if !strings.Contains(board, `"LastMove","Param1":"2","Param2":"4"`) || !strings.Contains(board, `"Moves","Param1":"1e3","Param2":"1"`) {
			t.Fatal("redraw does not send the moves")
		}
		if got := send(t, client, settingForm(t, "resume", two)); got != board {
			t.Errorf("restart=%v: resume did not draw the current game", restarts)
		}
		if got := send(t, client, move(2, 5)); strings.Contains(got, illegalMoveMessage) {
			t.Errorf("restart=%v: white's reply was rejected after resume", restarts)
		}
		// The hints, the speed and the end animation change without a new game, and the cookie keeps them.
		quiet := func(s *domain.ReversiSetting) {
			two(s)
			s.Assist, s.GameSpd, s.EndAnim = domain.DEF_ASSIST_OFF, domain.DEF_GAME_SPD_SLOW, domain.DEF_END_ANIM_OFF
		}
		want := send(t, client, settingForm(t, "resume", quiet))
		// The reply draws each square twice. The second time shows whether it is marked.
		legal := want[strings.LastIndex(want, `"DrawSingle","Param1":"2","Param2":"6"`):]
		if !strings.Contains(want, `"Moves","Param1":"1e3 2f3"`) || !strings.HasPrefix(legal, `"DrawSingle","Param1":"2","Param2":"6","Param3":"0","Param4":"0"`) {
			t.Errorf("restart=%v: resume without hints lost the game or drew hints", restarts)
		}
		restart(t, client)
		if got := send(t, client, url.Values{"func": {"redraw"}}); got != want {
			t.Errorf("restart=%v: the changed settings are lost after a restart", restarts)
		}
		// The page draws the board from its own settings, so another board needs a new game.
		larger := func(s *domain.ReversiSetting) { two(s); s.MasuCnt = 10 }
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
		"mode":     func(s *domain.ReversiSetting) { s.Mode = domain.DEF_MODE_TWO },
		"type":     func(s *domain.ReversiSetting) { s.Type = domain.DEF_TYPE_FAIR },
		"player":   func(s *domain.ReversiSetting) { s.Player = domain.REVERSI_STS_WHITE },
		"assist":   func(s *domain.ReversiSetting) { s.Assist = domain.DEF_ASSIST_OFF },
		"speed":    func(s *domain.ReversiSetting) { s.GameSpd = domain.DEF_GAME_SPD_SLOW },
		"end":      func(s *domain.ReversiSetting) { s.EndAnim = domain.DEF_END_ANIM_OFF },
		"size":     func(s *domain.ReversiSetting) { s.MasuCnt = 10 },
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
		if !restored.Continue(setting) {
			t.Errorf("%s: the game cannot continue with its own setting", name)
		}
		for otherName, other := range changes {
			if otherName == name {
				continue
			}
			different := domain.NewReversiSetting()
			other(different)
			// The game goes on if only the hints, the speed or the end animation differ.
			want := setting.Mode == different.Mode && setting.Type == different.Type &&
				setting.Player == different.Player && setting.MasuCnt == different.MasuCnt
			if got := restored.Continue(different); got != want {
				t.Errorf("a game with %q changed: Continue with the setting for %q = %v, want %v", name, otherName, got, want)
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
	played := "2.1.2.1.1.1.1.6.0.1312"
	for _, valid := range []string{start, played} {
		if w := post(valid, url.Values{"func": {"redraw"}}); w.Code != http.StatusOK {
			t.Fatalf("valid cookie %s: status=%d body=%.200s, want 200", valid, w.Code, w.Body)
		}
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
		"unknown version":  "3" + played[1:],
		"illegal move":     played + "00",
		"half a move":      played + "1",
		"not a digit":      played + "+1",
		"outside":          played + "zz",
		"moves, bad flag":  strings.Replace(played, ".6.0.", ".6.x.", 1),
		"moves, bad type":  strings.Replace(played, ".2.", ".9.", 1),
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
	largest := func(s *domain.ReversiSetting) { s.MasuCnt = domain.DEF_MASU_CNT_MAX_VAL }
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

// TestUndoAfterRestart checks that undo works after a restart, and that the
// server still knows about it after another one.
func TestUndoAfterRestart(t *testing.T) {
	client := newPlayer(t, newTestServer(t))
	undo := url.Values{"func": {"undo"}}
	startTwoPlayerGame(t, client)
	send(t, client, move(2, 4))
	before := send(t, client, url.Values{"func": {"redraw"}})
	send(t, client, move(2, 5))
	restart(t, client)
	if got := send(t, client, undo); got != before {
		t.Errorf("undo after a restart: got %.300s, want %.300s", got, before)
	}
	restart(t, client)
	target, err := url.Parse(client.url)
	if err != nil {
		t.Fatal(err)
	}
	for _, cookie := range client.Jar.Cookies(target) {
		if cookie.Name == gameCookieName {
			if game, err := decodeGame(cookie.Value); err != nil || !game.Undone {
				t.Errorf("game cookie %q: error=%v, want a game with an undo", cookie.Value, err)
			}
			return
		}
	}
	t.Fatal("the game cookie is missing")
}

// TestOldGameCookie continues a game that v1.4.0 started. Its moves are not known.
func TestOldGameCookie(t *testing.T) {
	const opening = "1.1.2.1.1.1.1.6.1.000000000000001200002100000000000000"
	const old = "1.1.2.1.1.1.1.6.2.000000000100001100002100000000000000"
	fresh, err := decodeGame(opening)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := encodeGame(fresh), "2.1.2.1.1.1.1.6.0."; got != want {
		t.Errorf("a game without a move becomes %s, want %s", got, want)
	}
	game, err := decodeGame(old)
	if err != nil {
		t.Fatal(err)
	}
	if got := encodeGame(game); got != old {
		t.Errorf("encodeGame() = %s, want %s", got, old)
	}
	game.Play(1, 4)
	board := game.Board()
	again, err := decodeGame(encodeGame(game))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again.Board(), board) || again.GetmCurColor() != game.GetmCurColor() {
		t.Error("the game changed in the cookie")
	}
	game.TakeEvents()
	game.Undo()
	if !slices.Equal(game.Board(), board) || game.Undone {
		t.Error("undo changed a game whose moves are not known")
	}
	events := game.TakeEvents()
	if last := events[slices.IndexFunc(events, func(e domain.ReversiEvent) bool { return e.Kind == domain.Moves })]; last.CanUndo || !strings.HasPrefix(last.Text, "… 2e2") {
		t.Errorf("Moves = %+v, want an ellipsis, the new moves and no undo", last)
	}
	game.Reset()
	if game.Partial {
		t.Error("a new game has unknown moves")
	}
}

// TestLargestGameFitsCookie plays the largest board to the end.
func TestLargestGameFitsCookie(t *testing.T) {
	game := domain.NewReversiPlay()
	game.GetmSetting().Mode = domain.DEF_MODE_TWO
	game.GetmSetting().MasuCnt = domain.DEF_MASU_CNT_MAX_VAL
	game.Reset()
	longest := ""
	for !game.Ended() {
		longest = encodeGame(game)
		next := game.Reversi.GetPoint(game.GetmCurColor(), 0)
		game.Play(next.GetY(), next.GetX())
	}
	if len(longest) < 400 || len(longest) > 1024 {
		t.Errorf("the longest cookie has %d bytes, want 400 to 1024", len(longest))
	}
	restored, err := decodeGame(longest)
	if err != nil || encodeGame(restored) != longest {
		t.Errorf("restore the longest game: %v", err)
	}
}

func BenchmarkRestoreLargestGame(b *testing.B) {
	game := domain.NewReversiPlay()
	game.GetmSetting().Mode = domain.DEF_MODE_TWO
	game.GetmSetting().MasuCnt = domain.DEF_MASU_CNT_MAX_VAL
	game.Reset()
	longest := ""
	for !game.Ended() {
		longest = encodeGame(game)
		next := game.Reversi.GetPoint(game.GetmCurColor(), 0)
		game.Play(next.GetY(), next.GetX())
	}
	for b.Loop() {
		if _, err := decodeGame(longest); err != nil {
			b.Fatal(err)
		}
	}
}
