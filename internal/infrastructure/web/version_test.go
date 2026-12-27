package web

import (
	"io"
	"net/http"
	"runtime/debug"
	"testing"
)

func TestRevision(t *testing.T) {
	tests := []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{"built from a checkout", []debug.BuildSetting{{Key: "vcs", Value: "git"}, {Key: "vcs.revision", Value: "abc123"}}, "abc123"},
		{"built without git", []debug.BuildSetting{{Key: "GOOS", Value: "linux"}}, "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := revision(tt.settings); got != tt.want {
				t.Errorf("revision() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVersionEndpoint(t *testing.T) {
	response, err := http.Get(newTestServer(t).URL + "/version")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	// Test binaries carry no commit.
	if response.StatusCode != http.StatusOK || string(body) != "unknown\n" {
		t.Errorf("GET /version = %d %q, want 200 %q", response.StatusCode, body, "unknown\n")
	}
	if got := response.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}
