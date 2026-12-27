package web

import (
	"encoding/gob"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"

	"github.com/yuta-yoshinaga/reversigo/internal/adapter/controller"
	"github.com/yuta-yoshinaga/reversigo/internal/domain"
)

const sessionName = "cookie-name"

type reversiSessionProvider struct {
	store *sessions.FilesystemStore
	dir   string
}
type reversiSession struct {
	w        http.ResponseWriter
	r        *http.Request
	session  *sessions.Session
	game     *domain.ReversiPlay
	lost     bool
	provider *reversiSessionProvider
}

func newReversiSessionProvider(path string) *reversiSessionProvider {
	s := sessions.NewFilesystemStore(path, securecookie.GenerateRandomKey(64))
	s.MaxLength(4 * 1024 * 1024)
	s.Options.HttpOnly = true
	s.Options.SameSite = http.SameSiteLaxMode
	return &reversiSessionProvider{store: s, dir: path}
}
func (p *reversiSessionProvider) Open(w http.ResponseWriter, r *http.Request) (controller.ReversiSession, error) {
	gob.Register(domain.ReversiPlay{})
	gob.Register(domain.ReversiSetting{})
	s, err := p.store.Get(r, sessionName)
	if err != nil {
		s, err = p.store.New(r, sessionName)
		if err != nil {
			log.Printf("create session: %v", err)
		}
	}
	if s == nil {
		if err == nil {
			err = fmt.Errorf("session store returned a nil session")
		}
		return nil, err
	}
	game, ok := s.Values["reversiplay"].(domain.ReversiPlay)
	if !ok {
		game = *domain.NewReversiPlay()
	}
	// The cookie outlives the game when the server restarts or removes an idle session.
	_, cookieErr := r.Cookie(sessionName)
	g := game
	return &reversiSession{w: w, r: r, session: s, game: &g, lost: !ok && cookieErr == nil, provider: p}, nil
}

// Game returns the game stored in this session. It never returns nil.
func (s *reversiSession) Game() *domain.ReversiPlay { return s.game }

func (s *reversiSession) Lost() bool { return s.lost }

func (s *reversiSession) Save() error {
	if err := os.MkdirAll(s.provider.dir, 0o700); err != nil {
		return err
	}
	s.session.Values["reversiplay"] = *s.game
	return s.session.Save(s.r, s.w)
}

var _ controller.ReversiSessionProvider = (*reversiSessionProvider)(nil)
