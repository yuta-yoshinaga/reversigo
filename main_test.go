package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/model"
)

const illegalMoveMessage = "そのマスには置けません。"

// newTestServer serves frontController over plain HTTP, storing sessions in a temporary directory.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	original := store
	store = newSessionStore(t.TempDir())
	t.Cleanup(func() { store = original })
	server := httptest.NewServer(http.HandlerFunc(frontController))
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
	setting := model.NewReversiSetting()
	setting.SetmMode(model.DEF_MODE_TWO)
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
