package web

import (
	"io"
	"log"
	"net/http"
	"runtime/debug"
)

// revision returns the commit recorded in the binary, or "unknown".
func revision(settings []debug.BuildSetting) string {
	for _, setting := range settings {
		if setting.Key == "vcs.revision" {
			return setting.Value
		}
	}
	return "unknown"
}

// serveVersion reports which commit the running binary was built from, so that
// a deploy can be checked against the branch it should serve.
func serveVersion(w http.ResponseWriter, _ *http.Request) {
	var settings []debug.BuildSetting
	if info, ok := debug.ReadBuildInfo(); ok {
		settings = info.Settings
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if _, err := io.WriteString(w, revision(settings)+"\n"); err != nil {
		log.Printf("write version: %v", err)
	}
}
