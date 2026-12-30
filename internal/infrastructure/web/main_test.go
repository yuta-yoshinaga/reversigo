package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

const (
	illegalMoveMessage = "そのマスには置けません。"
	emptyResponse      = `{"Auth":"","Callbacks":{"Funcs":[]}}`
)

// newTestServer serves frontController over plain HTTP, storing sessions in a temporary directory.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	app, err := NewReversiWeb("../../../public", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.Handler())
	t.Cleanup(server.Close)
	return server
}

// player is a client that keeps cookies the way a browser does.
type player struct {
	http.Client
	url string
}

func newPlayer(t *testing.T, server *httptest.Server) *player {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("create cookie jar: %v", err)
	}
	return &player{Client: http.Client{Jar: jar}, url: server.URL + "/FrontController"}
}

func post(t *testing.T, client *player, form url.Values) string {
	t.Helper()
	res, err := client.PostForm(client.url, form)
	if err != nil {
		t.Fatalf("post %v: %v", form, err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "[SUCCESS]") {
		t.Fatalf("post %v: status=%d body=%s, want 200 with [SUCCESS]", form, res.StatusCode, body)
	}
	return string(body)
}

func startTwoPlayerGame(t *testing.T, client *player) {
	t.Helper()
	setting := domain.NewReversiSetting()
	setting.Mode = domain.DEF_MODE_TWO
	para, err := json.Marshal(setting)
	if err != nil {
		t.Fatalf("encode setting: %v", err)
	}
	post(t, client, url.Values{"func": {"setSetting"}, "para": {string(para)}})
}

// play puts a stone on square, written as "y,x".
func play(t *testing.T, client *player, square string) (accepted bool) {
	t.Helper()
	y, x, _ := strings.Cut(square, ",")
	body := post(t, client, url.Values{"func": {"reversiPlay"}, "y": {y}, "x": {x}})
	return !strings.Contains(body, illegalMoveMessage)
}

// assertGameLost checks that the server reports a lost game instead of running
// the command on a new game that the page does not show.
func assertGameLost(t *testing.T, client *player, form url.Values) {
	t.Helper()
	res, err := client.PostForm(client.url, form)
	if err != nil {
		t.Fatalf("post %v: %v", form, err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if res.StatusCode != http.StatusConflict || string(body) != emptyResponse {
		t.Fatalf("post %v for a lost game: status=%d body=%s, want 409 with no events", form, res.StatusCode, body)
	}
}

// TestFrontControllerKeepsGameAcrossRequests plays black at (2,4) and then white at (2,5).
// White's move is only legal once black's move, the turn and the two-player setting have all persisted.
func TestFrontControllerKeepsGameAcrossRequests(t *testing.T) {
	server := newTestServer(t)
	client := newPlayer(t, server)
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") {
		t.Fatal("black's opening move at (2,4) was rejected, want accepted")
	}
	if !play(t, client, "2,5") {
		t.Error("white's reply at (2,5) was rejected, want accepted: the game did not persist between requests")
	}
}

// TestFrontControllerRedraw checks that redraw sends the whole current board and
// leaves the turn unchanged, so that a page that missed a reply can catch up.
func TestFrontControllerRedraw(t *testing.T) {
	client := newPlayer(t, newTestServer(t))
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") {
		t.Fatal("black's opening move was rejected")
	}
	var response struct {
		Callbacks struct {
			Funcs []struct{ Function, Param1, Param2, Param3 string }
		}
	}
	body := post(t, client, url.Values{"func": {"redraw"}})
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("parse %s: %v", body, err)
	}
	stones := map[string]string{}
	turn := ""
	for _, f := range response.Callbacks.Funcs {
		switch f.Function {
		case "DrawSingle":
			stones[f.Param1+","+f.Param2] = f.Param3
		case "CurColMsg":
			turn = f.Param1
		}
	}
	if len(stones) != 64 {
		t.Errorf("redraw sent %d squares, want 64", len(stones))
	}
	for square, want := range map[string]string{"2,4": "1", "3,4": "1", "4,3": "2", "2,5": "0"} {
		if stones[square] != want {
			t.Errorf("square %s = %q, want %q", square, stones[square], want)
		}
	}
	if !strings.Contains(turn, "プレイヤー2の番です") {
		t.Errorf("turn = %q, want player 2", turn)
	}
	if !play(t, client, "2,5") {
		t.Error("white's reply was rejected after a redraw")
	}
}

func TestFrontControllerKeepsSessionThroughCleanup(t *testing.T) {
	dir := t.TempDir()
	app, err := NewReversiWeb("../../../public", dir)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.Handler())
	defer server.Close()
	client := newPlayer(t, server)
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") {
		t.Fatal("black's opening move was rejected")
	}
	if removed, err := removeExpiredSessions(dir, time.Now(), sessionTTL); err != nil || removed != 0 {
		t.Fatalf("cleanup removed=%d error=%v, want no recent session removed", removed, err)
	}
	if !play(t, client, "2,5") {
		t.Fatal("white's reply was rejected after cleanup")
	}
}

func TestFrontControllerRecreatesDeletedSession(t *testing.T) {
	dir := t.TempDir()
	app, err := NewReversiWeb("../../../public", dir)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.Handler())
	defer server.Close()
	client := newPlayer(t, server)
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") {
		t.Fatal("black's opening move was rejected")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("read session directory: entries=%d error=%v", len(entries), err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	res, err := client.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET / status=%d, want 200 after session directory deletion", res.StatusCode)
	}
	// White's move is legal only if black's move came back from the game cookie.
	if !play(t, client, "2,5") {
		t.Fatal("the game did not continue after its session was deleted")
	}
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") || !play(t, client, "2,5") {
		t.Fatal("recreated session did not persist moves")
	}
}

func TestFrontControllerInvalidSettingsKeepGameAcrossRequests(t *testing.T) {
	server := newTestServer(t)
	client := newPlayer(t, server)
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") {
		t.Fatal("black's opening move at (2,4) was rejected")
	}
	for _, para := range []string{
		"{", `{"Mode":1,"MasuCnt":21}`, `{"Mode":1,"Player":0,"MasuCnt":8}`,
		`{"Mode":1,"Type":4}`, `{"Mode":1,"Assist":2}`, `{"Mode":1,"GameSpd":3}`, `{"Mode":1,"EndAnim":2}`,
	} {
		for _, command := range []string{"setSetting", "resume"} {
			res, err := client.PostForm(client.url, url.Values{"func": {command}, "para": {para}})
			if err != nil {
				t.Fatal(err)
			}
			body, readErr := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			if res.StatusCode != http.StatusBadRequest || string(body) != `{"Auth":"","Callbacks":{"Funcs":[]}}` {
				t.Errorf("%s with %s: status=%d body=%q", command, para, res.StatusCode, body)
			}
		}
	}
	if !play(t, client, "2,5") {
		t.Fatal("white's reply at (2,5) was rejected after invalid settings")
	}
}

// TestFrontControllerSeparatesSessions is the control: the same reply is illegal in another player's new game.
func TestFrontControllerSeparatesSessions(t *testing.T) {
	server := newTestServer(t)
	first, second := newPlayer(t, server), newPlayer(t, server)
	startTwoPlayerGame(t, first)
	startTwoPlayerGame(t, second)
	if !play(t, first, "2,4") {
		t.Fatal("first player's opening move at (2,4) was rejected, want accepted")
	}
	if play(t, second, "2,5") {
		t.Error("second player's move at (2,5) was accepted, want rejected: sessions are shared")
	}
}

func TestFrontControllerRecreatesSessionAfterSigningKeyChanges(t *testing.T) {
	dir := t.TempDir()
	firstApp, err := NewReversiWeb("../../../public", dir)
	if err != nil {
		t.Fatal(err)
	}
	firstHandler := firstApp.Handler()
	setting := domain.NewReversiSetting()
	setting.Mode = domain.DEF_MODE_TWO
	para, err := json.Marshal(setting)
	if err != nil {
		t.Fatal(err)
	}
	firstResponse := serveForm(t, firstHandler, nil, url.Values{"func": {"setSetting"}, "para": {string(para)}})
	firstCookie := firstResponse.Result().Cookies()
	if len(firstCookie) == 0 {
		t.Fatal("first server did not issue a session cookie")
	}
	firstResponse = serveForm(t, firstHandler, firstCookie, url.Values{"func": {"reversiPlay"}, "y": {"2"}, "x": {"4"}})
	if !strings.Contains(firstResponse.Body.String(), "[SUCCESS]") {
		t.Fatalf("first server response body=%s, want [SUCCESS]", firstResponse.Body.String())
	}
	firstCookie = firstResponse.Result().Cookies()
	if len(firstCookie) == 0 {
		t.Fatal("first server did not issue a session cookie")
	}

	// Without the game cookie the server cannot restore the game.
	firstCookie = slices.DeleteFunc(firstCookie, func(c *http.Cookie) bool { return c.Name == gameCookieName })
	if len(firstCookie) != 1 {
		t.Fatalf("got %d session cookies, want 1", len(firstCookie))
	}

	secondApp, err := NewReversiWeb("../../../public", dir)
	if err != nil {
		t.Fatal(err)
	}
	secondHandler := secondApp.Handler()
	for _, form := range []url.Values{move(2, 5), {"func": {"reset"}}, {"func": {"redraw"}}} {
		lost := serveForm(t, secondHandler, firstCookie, form)
		if lost.Code != http.StatusConflict || lost.Body.String() != emptyResponse {
			t.Fatalf("post %v after a restart: status=%d body=%s, want 409 with no events", form, lost.Code, lost.Body.String())
		}
	}
	secondResponse := serveForm(t, secondHandler, firstCookie, url.Values{"func": {"setSetting"}, "para": {string(para)}})
	if secondResponse.Code != http.StatusOK || !strings.Contains(secondResponse.Body.String(), "[SUCCESS]") {
		t.Fatalf("setSetting after a restart: status=%d body=%s, want 200 with [SUCCESS]", secondResponse.Code, secondResponse.Body.String())
	}
	secondCookie := secondResponse.Result().Cookies()
	if len(secondCookie) == 0 {
		t.Fatal("second server did not issue a replacement session cookie")
	}
	thirdResponse := serveForm(t, secondHandler, secondCookie, url.Values{"func": {"reversiPlay"}, "y": {"2"}, "x": {"4"}})
	if thirdResponse.Code != http.StatusOK || strings.Contains(thirdResponse.Body.String(), illegalMoveMessage) {
		t.Fatalf("second server continuation status=%d body=%s, want accepted move without %q", thirdResponse.Code, thirdResponse.Body.String(), illegalMoveMessage)
	}
}

func serveForm(t *testing.T, handler http.Handler, cookies []*http.Cookie, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/FrontController", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}
