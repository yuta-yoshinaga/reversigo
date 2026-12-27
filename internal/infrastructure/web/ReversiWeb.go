// Package web wires the HTTP server, static files, and session storage.
package web

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/yuta-yoshinaga/reversigo/internal/adapter/controller"
)

// ReversiWeb configures and runs the HTTP application.
type ReversiWeb struct {
	handler    http.Handler
	sessionDir string
}

// NewReversiWeb builds routes for the public files and game controller.
func NewReversiWeb(publicDir, sessionDir string) (*ReversiWeb, error) {
	if sessionDir == "" {
		sessionDir = filepath.Join(os.TempDir(), "reversigo-sessions")
	}
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		return nil, err
	}
	probe, err := os.CreateTemp(sessionDir, "probe-*")
	if err != nil {
		return nil, err
	}
	closeErr := probe.Close()
	removeErr := os.Remove(probe.Name())
	if closeErr != nil {
		return nil, closeErr
	}
	if removeErr != nil {
		return nil, removeErr
	}
	mux := http.NewServeMux()
	c := controller.NewReversiWebController(newReversiSessionProvider(sessionDir))
	mux.Handle("/", http.FileServer(http.Dir(publicDir)))
	mux.HandleFunc("GET /version", serveVersion)
	// Commands change the game, so accept only POST requests from the page itself.
	mux.Handle("POST /FrontController", http.NewCrossOriginProtection().Handler(http.HandlerFunc(c.Exec)))
	return &ReversiWeb{handler: mux, sessionDir: sessionDir}, nil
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
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	return w.serve(ln)
}

func (w *ReversiWeb) serve(ln net.Listener) error {
	done := make(chan struct{})
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		w.cleanupSessions(done)
	}()
	err := w.newServer(ln.Addr().String()).Serve(ln)
	close(done)
	<-cleanupDone
	return err
}

func (w *ReversiWeb) newServer(addr string) *http.Server {
	return &http.Server{Addr: addr, Handler: w.handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 180 * time.Second}
}

func (w *ReversiWeb) cleanupSessions(done <-chan struct{}) {
	cleanup := func() {
		removed, err := removeExpiredSessions(w.sessionDir, time.Now(), sessionTTL)
		if err != nil {
			log.Printf("clean expired sessions: %v", err)
		}
		if removed > 0 {
			log.Printf("removed %d expired sessions", removed)
		}
	}
	cleanup()
	ticker := time.NewTicker(sessionCleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			cleanup()
		case <-done:
			return
		}
	}
}
