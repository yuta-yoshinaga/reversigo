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

const illegalMoveMessage = "そのマスには置けません。"

// newTestServer serves frontController over plain HTTP, storing sessions in a temporary directory.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(NewReversiWeb("../../../public", t.TempDir()).Handler())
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
	setting.SetmMode(domain.DEF_MODE_TWO)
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

func TestFrontControllerInvalidSettingsKeepGameAcrossRequests(t *testing.T) {
	server := newTestServer(t)
	client := newPlayer(t, server)
	startTwoPlayerGame(t, client)
	if !play(t, client, "2,4") {
		t.Fatal("black's opening move at (2,4) was rejected")
	}
	for _, para := range []string{"{", `{"Mode":1,"MasuCnt":21}`, `{"Mode":1,"Player":0,"MasuCnt":8}`} {
		res, err := client.PostForm(client.url, url.Values{"func": {"setSetting"}, "para": {para}})
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if readErr != nil {
			t.Fatal(readErr)
		}
		if res.StatusCode != http.StatusBadRequest || string(body) != `{"Auth":"","Callbacks":{"Funcs":[]}}` {
			t.Fatalf("invalid setting status=%d body=%q", res.StatusCode, body)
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
	firstHandler := NewReversiWeb("../../../public", dir).Handler()
	setting := domain.NewReversiSetting()
	setting.SetmMode(domain.DEF_MODE_TWO)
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

	secondHandler := NewReversiWeb("../../../public", dir).Handler()
	secondResponse := serveForm(t, secondHandler, firstCookie, url.Values{"func": {"reset"}})
	if secondResponse.Code != http.StatusOK || !strings.Contains(secondResponse.Body.String(), "[SUCCESS]") || strings.Contains(secondResponse.Body.String(), illegalMoveMessage) {
		t.Fatalf("second server response status=%d body=%s, want 200 with [SUCCESS] and accepted move", secondResponse.Code, secondResponse.Body.String())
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
