package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

func TestReversiSessionRoundTrip(t *testing.T) {
	p := newReversiSessionProvider(t.TempDir())
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	s, err := p.Open(w, r)
	if err != nil {
		t.Fatal(err)
	}
	g := s.Game()
	g.Reversi = domain.NewReversi(6, 6)
	g.Setting.SetmMode(domain.DEF_MODE_TWO)
	g.CurColor = domain.REVERSI_STS_WHITE
	g.PassEnaB = 1
	g.PassEnaW = 1
	g.GameEndSts = 1
	g.PlayLock = 1
	g.Cpu[0].SetX(3)
	g.Edge[0].SetY(4)
	g.Events = []domain.ReversiEvent{{Kind: domain.Wait, WaitMs: 2}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("session cookie missing")
	}
	r2 := httptest.NewRequest("GET", "/", nil)
	for _, c := range cookies {
		r2.AddCookie(c)
	}
	s2, err := p.Open(httptest.NewRecorder(), r2)
	if err != nil {
		t.Fatal(err)
	}
	got := s2.Game()
	if !reflect.DeepEqual(*got, *g) {
		t.Fatal("saved game fields differ after restore")
	}
}

func TestReversiSessionSaveReturnsDirectoryRecreationError(t *testing.T) {
	root := t.TempDir()
	blockedPath := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(blockedPath, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := newReversiSessionProvider(blockedPath)
	s, err := p.Open(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(); err == nil {
		t.Fatal("Save() error=nil when session directory cannot be created")
	}
}

func TestReversiSessionCookieAttributes(t *testing.T) {
	provider := newReversiSessionProvider(t.TempDir())
	recorder := httptest.NewRecorder()
	session, err := provider.Open(recorder, httptest.NewRequest("GET", "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Save(); err != nil {
		t.Fatal(err)
	}
	var cookie *http.Cookie
	for _, c := range recorder.Result().Cookies() {
		if c.Name == sessionName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("the session cookie is missing")
	}
	if !cookie.HttpOnly {
		t.Error("cookie is readable from scripts, want HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.Path != "/" || cookie.MaxAge != 30*24*60*60 {
		t.Errorf("path = %q, max age = %d, want / and 30 days", cookie.Path, cookie.MaxAge)
	}
}
