package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// TestHealthCheck checks that Render can ask for the page every few seconds
// without filling the session directory.
func TestHealthCheck(t *testing.T) {
	sessions := t.TempDir()
	app, err := NewReversiWeb("../../../public", sessions)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		response := httptest.NewRecorder()
		app.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
		if response.Code != http.StatusOK {
			t.Errorf("GET / = %d, want 200", response.Code)
		}
		if got := response.Header().Values("Set-Cookie"); len(got) > 0 {
			t.Errorf("GET / sets cookies: %q", got)
		}
	}
	files, err := os.ReadDir(sessions)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) > 0 {
		t.Errorf("GET / stored %d sessions, want none", len(files))
	}
}
