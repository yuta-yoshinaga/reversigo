// Package web wires the HTTP server, static files, and session storage.
package web

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path"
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
	mux.Handle("/", serveAssets(http.Dir(publicDir)))
	mux.HandleFunc("GET /version", serveVersion)
	// Commands change the game, so accept only POST requests from the page itself.
	mux.Handle("POST /FrontController", http.NewCrossOriginProtection().Handler(http.HandlerFunc(c.Exec)))
	return &ReversiWeb{handler: secureHeaders(mux), sessionDir: sessionDir}, nil
}

// secureHeaders keeps browsers from guessing file types, and from telling other
// sites which page the player came from.
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// serveAssets serves the files in dir and makes browsers ask whether their copy
// is still current. Otherwise a page could run with scripts of another deploy.
// The tag also changes when a rollback brings back an older file, for which the
// modification time alone would tell the browser to keep its newer copy.
func serveAssets(dir http.Dir) http.Handler {
	files := http.FileServer(dir)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		name := path.Clean("/" + r.URL.Path)
		if name == "/" {
			name = "/index.html"
		}
		if file, err := dir.Open(name); err == nil {
			if info, err := file.Stat(); err == nil && !info.IsDir() {
				w.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, info.ModTime().UnixNano(), info.Size()))
			}
			_ = file.Close()
		}
		files.ServeHTTP(w, r)
	})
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
