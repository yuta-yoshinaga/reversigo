package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// assertGolden compares got with testdata/name byte for byte. The browser reads these field names
// and this event order, so a difference is a behavior change.
func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got != string(want) {
		t.Errorf("%s: response differs from the golden file\n got: %.300s\nwant: %.300s", name, got, want)
	}
}

func send(t *testing.T, client *player, form url.Values) string {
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
	if got := res.Header.Get("Content-Type"); res.StatusCode != http.StatusOK || got != "application/json" {
		t.Fatalf("post %v: status=%d content-type=%q, want 200 application/json", form, res.StatusCode, got)
	}
	return string(body)
}

func twoPlayerSetting(t *testing.T, size int) url.Values {
	t.Helper()
	setting := domain.NewReversiSetting()
	setting.SetmMode(domain.DEF_MODE_TWO)
	setting.SetmMasuCnt(size)
	para, err := json.Marshal(setting)
	if err != nil {
		t.Fatalf("encode setting: %v", err)
	}
	return url.Values{"func": {"setSetting"}, "para": {string(para)}}
}

func move(y, x int) url.Values {
	return url.Values{"func": {"reversiPlay"}, "y": {fmt.Sprint(y)}, "x": {fmt.Sprint(x)}}
}

// TestFrontControllerGolden pins complete responses of a game without random moves.
func TestFrontControllerGolden(t *testing.T) {
	client := newPlayer(t, newTestServer(t))
	steps := []struct {
		name string
		form url.Values
	}{
		{"no command", url.Values{}},
		{"unknown command", url.Values{"func": {"unknown"}}},
		{"setSetting", twoPlayerSetting(t, 8)},
		{"black 2,4", move(2, 4)},
		{"white 2,5", move(2, 5)},
		{"illegal 0,0", move(0, 0)},
		{"off board 8,0", move(8, 0)},
		{"reset", url.Values{"func": {"reset"}}},
	}
	var transcript strings.Builder
	for _, step := range steps {
		fmt.Fprintf(&transcript, "== %s\n%s\n", step.name, send(t, client, step.form))
	}
	assertGolden(t, "two_player.golden", transcript.String())
}

// TestFrontControllerFullGameGolden plays the first legal square until the game ends, which also
// covers passes and the end animation. The transcript is large, so only its hash is stored.
func TestFrontControllerFullGameGolden(t *testing.T) {
	const size = 6
	client := newPlayer(t, newTestServer(t))
	hash := sha256.New()
	_, _ = io.WriteString(hash, send(t, client, twoPlayerSetting(t, size)))
	moves, ended := 0, false
	for progressed := true; progressed && !ended; {
		progressed = false
		for square := 0; square < size*size && !ended; square++ {
			body := send(t, client, move(square/size, square%size))
			_, _ = io.WriteString(hash, body)
			if !strings.Contains(body, illegalMoveMessage) {
				moves++
				progressed = true
			}
			ended = strings.Contains(body, "ゲーム終了")
		}
	}
	if !ended {
		t.Fatalf("game did not end after %d moves", moves)
	}
	assertGolden(t, "full_game.golden", fmt.Sprintf("moves=%d sha256=%x\n", moves, hash.Sum(nil)))
}

// TestStaticFiles checks that the page and its script are served next to the API.
func TestStaticFiles(t *testing.T) {
	server := newTestServer(t)
	for path, want := range map[string]string{"/": "func.min.js", "/js/func.min.js": "FrontController"} {
		res, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("get %s: %v", path, err)
		}
		body, err := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if err != nil || res.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
			t.Errorf("get %s: status=%d err=%v, want 200 containing %q", path, res.StatusCode, err, want)
		}
	}
}
