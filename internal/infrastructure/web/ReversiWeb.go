// Package web wires the HTTP server, static files, and session storage.
package web

import (
	"log"
	"net/http"
	"os"

	"github.com/yuta-yoshinaga/reversigo/internal/adapter/controller"
)

// ReversiWeb configures and runs the HTTP application.
type ReversiWeb struct{ handler http.Handler }

// NewReversiWeb builds routes for the public files and game controller.
func NewReversiWeb(publicDir, sessionDir string) *ReversiWeb {
	mux := http.NewServeMux()
	c := controller.NewReversiWebController(newReversiSessionProvider(sessionDir))
	mux.Handle("/", http.FileServer(http.Dir(publicDir)))
	mux.HandleFunc("/FrontController", c.Exec)
	return &ReversiWeb{handler: mux}
}

// Handler returns the configured HTTP handler.
func (w *ReversiWeb) Handler() http.Handler { return w.handler }

// Exec starts the HTTP server on PORT or port 80.
func (w *ReversiWeb) Exec() error {
	log.Println("Listening...")
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	return http.ListenAndServe(":"+port, w.handler)
}
