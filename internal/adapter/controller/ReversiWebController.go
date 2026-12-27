// Package controller handles web form commands and invokes use cases.
package controller

import (
	"encoding/json"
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
	// Lost reports whether the player had a game that is no longer stored.
	// Game then returns a new game with the default settings.
	Lost() bool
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
	interactor := usecase.NewReversiInteractor(game, c.presenter)
	var response string
	status := http.StatusOK
	command := r.FormValue("func")
	if session.Lost() && (command == "reset" || command == "redraw" || command == "reversiPlay" || command == "undo") {
		// The page still shows the lost game, so let it start a new one with its own settings.
		writeResponse(w, http.StatusConflict, interactor.Unknown())
		return
	}
	switch command {
	case "setSetting", "resume":
		s := domain.NewReversiSetting()
		if err := json.Unmarshal([]byte(r.FormValue("para")), s); err != nil {
			log.Printf("parse setting: %v", err)
			response = interactor.Unknown()
			status = http.StatusBadRequest
			break
		}
		apply := interactor.SetSetting
		if command == "resume" {
			apply = interactor.Resume
		}
		var err error
		response, err = apply(s)
		if err != nil {
			log.Printf("set setting: %v", err)
			response = interactor.Unknown()
			status = http.StatusBadRequest
		}
	case "reset":
		response = interactor.Reset()
	case "redraw":
		response = interactor.Redraw()
	case "reversiPlay":
		y, _ := strconv.Atoi(r.FormValue("y"))
		x, _ := strconv.Atoi(r.FormValue("x"))
		response = interactor.Play(y, x)
	case "undo":
		response = interactor.Undo()
	default:
		response = interactor.Unknown()
	}
	if err := session.Save(); err != nil {
		panic(err)
	}
	writeResponse(w, status, response)
}

func writeResponse(w http.ResponseWriter, status int, response string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write([]byte(response)); err != nil {
		log.Printf("write response: %v", err)
	}
}
