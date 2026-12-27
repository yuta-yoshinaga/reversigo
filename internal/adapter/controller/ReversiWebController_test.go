package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

type testSession struct {
	game    *domain.ReversiPlay
	lost    bool
	saves   int
	saveErr error
}

func (s *testSession) Game() *domain.ReversiPlay { return s.game }

func (s *testSession) Lost() bool { return s.lost }

func (s *testSession) Save() error { s.saves++; return s.saveErr }

type testProvider struct{ s *testSession }

func (p testProvider) Open(_ http.ResponseWriter, _ *http.Request) (ReversiSession, error) {
	return p.s, nil
}

type orderedWriter struct {
	*httptest.ResponseRecorder
	saved          *int
	wroteAfterSave bool
}

func (w *orderedWriter) Write(b []byte) (int, error) {
	w.wroteAfterSave = *w.saved > 0
	return w.ResponseRecorder.Write(b)
}
func TestControllerCommandsAndSaveBeforeWrite(t *testing.T) {
	for _, tc := range []struct{ name, command, want string }{{"reset", "reset", "[SUCCESS]"}, {"play", "reversiPlay", "[SUCCESS]"}, {"redraw", "redraw", "[SUCCESS]"}, {"setting", "setSetting", "[SUCCESS]"}, {"unknown", "what", "\"Auth\":\"\""}} {
		t.Run(tc.name, func(t *testing.T) {
			s := &testSession{game: domain.NewReversiPlay()}
			c := NewReversiWebController(testProvider{s})
			form := url.Values{"func": {tc.command}, "y": {"2"}, "x": {"4"}, "para": {`{"Mode":1}`}}
			r := httptest.NewRequest("POST", "/FrontController", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			w := &orderedWriter{ResponseRecorder: rec, saved: &s.saves}
			c.Exec(w, r)
			if !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("body %s", rec.Body.String())
			}
			if s.saves != 1 || !w.wroteAfterSave {
				t.Fatalf("save/write order saves=%d writeAfterSave=%v", s.saves, w.wroteAfterSave)
			}
			if rec.Header().Get("Content-Type") != "application/json" {
				t.Fatal("missing content type")
			}
		})
	}
}

func TestControllerInvalidSettingsReturnBadRequestAndSaveBeforeWrite(t *testing.T) {
	for _, tc := range []struct{ name, para string }{
		{"broken JSON", "{"}, {"empty", ""}, {"wrong type", `{"MasuCnt":"8"}`}, {"zero", `{"MasuCnt":0}`}, {"too large", `{"MasuCnt":21}`},
		{"black player out of range", `{"Player":0}`}, {"player too large", `{"Player":3}`}, {"mode out of range", `{"Mode":2}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &testSession{game: domain.NewReversiPlay()}
			before := *s.game.GetmSetting()
			c := NewReversiWebController(testProvider{s})
			form := url.Values{"func": {"setSetting"}, "para": {tc.para}}
			r := httptest.NewRequest("POST", "/FrontController", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			w := &orderedWriter{ResponseRecorder: rec, saved: &s.saves}
			c.Exec(w, r)
			if rec.Code != http.StatusBadRequest || rec.Body.String() != `{"Auth":"","Callbacks":{"Funcs":[]}}` {
				t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Content-Type") != "application/json" || s.saves != 1 || !w.wroteAfterSave {
				t.Fatalf("content-type=%q saves=%d writeAfterSave=%v", rec.Header().Get("Content-Type"), s.saves, w.wroteAfterSave)
			}
			if *s.game.GetmSetting() != before {
				t.Fatal("invalid setting changed game")
			}
		})
	}
}

func TestControllerNullSettingResetsToDefaults(t *testing.T) {
	s := &testSession{game: domain.NewReversiPlay()}
	c := NewReversiWebController(testProvider{s})
	form := url.Values{"func": {"setSetting"}, "para": {"null"}}
	r := httptest.NewRequest("POST", "/FrontController", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	c.Exec(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "[SUCCESS]") {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if s.game.GetmSetting().MasuCnt != domain.DEF_MASU_CNT_8_VAL {
		t.Fatalf("MasuCnt=%d, want default %d", s.game.GetmSetting().MasuCnt, domain.DEF_MASU_CNT_8_VAL)
	}
}

func TestControllerLostGame(t *testing.T) {
	for _, tc := range []struct {
		command    string
		wantStatus int
		wantSaves  int
	}{{"reversiPlay", http.StatusConflict, 0}, {"reset", http.StatusConflict, 0}, {"redraw", http.StatusConflict, 0}, {"undo", http.StatusConflict, 0}, {"setSetting", http.StatusOK, 1}, {"what", http.StatusOK, 1}} {
		t.Run(tc.command, func(t *testing.T) {
			s := &testSession{game: domain.NewReversiPlay(), lost: true}
			form := url.Values{"func": {tc.command}, "y": {"2"}, "x": {"4"}, "para": {`{"Mode":1}`}}
			r := httptest.NewRequest("POST", "/FrontController", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			NewReversiWebController(testProvider{s}).Exec(w, r)
			if w.Code != tc.wantStatus || s.saves != tc.wantSaves {
				t.Fatalf("status=%d saves=%d, want %d and %d", w.Code, s.saves, tc.wantStatus, tc.wantSaves)
			}
			if tc.wantStatus == http.StatusConflict && w.Body.String() != `{"Auth":"","Callbacks":{"Funcs":[]}}` {
				t.Fatalf("body=%q, want no events", w.Body.String())
			}
		})
	}
}

type failingProvider struct{ err error }

func (p failingProvider) Open(http.ResponseWriter, *http.Request) (ReversiSession, error) {
	return nil, p.err
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, fmt.Errorf("read failed") }
func (brokenBody) Close() error             { return nil }
func TestControllerErrorPaths(t *testing.T) {
	t.Run("open error panics", func(t *testing.T) {
		c := NewReversiWebController(failingProvider{err: fmt.Errorf("open")})
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		c.Exec(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	})
	t.Run("save error panics", func(t *testing.T) {
		s := &testSession{game: domain.NewReversiPlay(), saveErr: fmt.Errorf("save")}
		c := NewReversiWebController(testProvider{s})
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		c.Exec(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	})
	t.Run("form parse error still responds", func(t *testing.T) {
		s := &testSession{game: domain.NewReversiPlay()}
		c := NewReversiWebController(testProvider{s})
		r := httptest.NewRequest("POST", "/", nil)
		r.Body = brokenBody{}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		c.Exec(w, r)
		if w.Code != 200 || s.saves != 1 {
			t.Fatalf("status=%d saves=%d", w.Code, s.saves)
		}
	})
}
