package web

import (
	"net/http"
	"testing"
)

// TestSecurityHeaders checks the headers of a file, an API reply and an error.
func TestSecurityHeaders(t *testing.T) {
	server := newTestServer(t)
	for _, path := range []string{"/", "/js/func.js", "/version", "/missing"} {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		for name, want := range map[string]string{"X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin"} {
			if got := response.Header.Get(name); got != want {
				t.Errorf("%s of %s = %q, want %q", name, path, got, want)
			}
		}
	}
}
