package web

import (
	"net/http"
	"strings"
	"testing"
)

// TestFrontControllerRejectsCrossSiteRequests checks that another site can
// neither run a command nor replace the player's session cookie.
func TestFrontControllerRejectsCrossSiteRequests(t *testing.T) {
	server := newTestServer(t)
	const form = "func=reset"
	tests := []struct {
		name, method, target, body string
		header                     map[string]string
		wantStatus                 int
	}{
		{"same origin", http.MethodPost, "/FrontController", form, map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusOK},
		{"same origin in an older browser", http.MethodPost, "/FrontController", form, map[string]string{"Origin": server.URL}, http.StatusOK},
		{"no browser headers", http.MethodPost, "/FrontController", form, nil, http.StatusOK},
		{"form on another site", http.MethodPost, "/FrontController", form, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"form on another site in an older browser", http.MethodPost, "/FrontController", form, map[string]string{"Origin": "https://other.example"}, http.StatusForbidden},
		{"link", http.MethodGet, "/FrontController?" + form, "", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := http.NewRequest(tt.method, server.URL+tt.target, strings.NewReader(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			for name, value := range tt.header {
				request.Header.Set(name, value)
			}
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			if response.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", response.StatusCode, tt.wantStatus)
			}
			if got, want := len(response.Cookies()) > 0, tt.wantStatus == http.StatusOK; got != want {
				t.Errorf("sets a cookie = %v, want %v", got, want)
			}
		})
	}
}
