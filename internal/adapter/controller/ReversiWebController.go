// Package controller handles web form commands and invokes use cases.
package controller

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/yuta-yoshinaga/reversigo/internal/adapter/presenter"
	"github.com/yuta-yoshinaga/reversigo/internal/domain"
	"github.com/yuta-yoshinaga/reversigo/internal/usecase"
)

// ReversiSession provides the game stored for a web request.
type ReversiSession interface {
	// Game returns the session game and never returns nil.
	Game() *domain.ReversiPlay
	// Save persists the session state.
	Save() error
}

// ReversiSessionProvider opens or creates the request session.
type ReversiSessionProvider interface {
	// Open loads or creates a session for the request.
	Open(w http.ResponseWriter, r *http.Request) (ReversiSession, error)
}

// ReversiWebController handles web form commands.
type ReversiWebController struct {
	sessions  ReversiSessionProvider
	presenter *presenter.ReversiWebPresenter
}

// NewReversiWebController creates a controller using the supplied session provider.
func NewReversiWebController(s ReversiSessionProvider) *ReversiWebController {
	if s == nil {
		panic("nil session provider")
	}
	return &ReversiWebController{sessions: s, presenter: presenter.NewReversiWebPresenter()}
}

// Exec executes a FrontController request and writes its JSON response.
func (c *ReversiWebController) Exec(w http.ResponseWriter, r *http.Request) {
	session, err := c.sessions.Open(w, r)
	if err != nil {
		panic(err)
	}
	game := session.Game()
	if err := r.ParseForm(); err != nil {
		log.Printf("parse form: %v", err)
	}
	fmt.Println(r.Form)
	interactor := usecase.NewReversiInteractor(game, c.presenter)
	var response string
	status := http.StatusOK
	switch r.FormValue("func") {
	case "setSetting":
		s := domain.NewReversiSetting()
		if err := json.Unmarshal([]byte(r.FormValue("para")), s); err != nil {
			log.Printf("parse setting: %v", err)
			response = interactor.Unknown()
			status = http.StatusBadRequest
			break
		}
		var err error
		response, err = interactor.SetSetting(s)
		if err != nil {
			log.Printf("set setting: %v", err)
			response = interactor.Unknown()
			status = http.StatusBadRequest
		}
	case "reset":
		response = interactor.Reset()
	case "reversiPlay":
		y, _ := strconv.Atoi(r.FormValue("y"))
		x, _ := strconv.Atoi(r.FormValue("x"))
		response = interactor.Play(y, x)
	default:
		response = interactor.Unknown()
	}
	if err := session.Save(); err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write([]byte(response)); err != nil {
		log.Printf("write response: %v", err)
	}
}
