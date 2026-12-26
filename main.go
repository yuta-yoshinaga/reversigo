package main

import (
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/yuta-yoshinaga/reversigo/internal/domain"

	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
)

var (
	store       *sessions.FilesystemStore = newSessionStore("")
	sessionName                           = "cookie-name"
)

func newSessionStore(path string) *sessions.FilesystemStore {
	return sessions.NewFilesystemStore(path, securecookie.GenerateRandomKey(64))
}

// newHandler はルーティングを設定する。"/" は static ディレクトリのコンテンツを返す
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("static")))
	mux.HandleFunc("/FrontController", frontController)
	return mux
}

func main() {
	handler := newHandler()
	log.Println("Listening...")
	// サーバーを立ち上げる
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func frontController(w http.ResponseWriter, r *http.Request) {
	store.MaxLength(4 * 1024 * 1024)
	gob.Register(domain.ReversiPlay{})
	gob.Register(domain.ReversiSetting{})
	gob.Register(domain.ReversiPlayInterfaceImpl{})
	session, err := store.Get(r, sessionName)
	if err != nil {
		// 不正なセッションだった場合は作り直す
		var newErr error
		session, newErr = store.New(r, sessionName)
		if newErr != nil {
			log.Printf("create session: %v", newErr)
		}
	}
	rpi, ok := session.Values["reversiplay"].(domain.ReversiPlay)
	fmt.Println(ok)
	if !ok {
		rpi = *domain.NewReversiPlay()
		session.Values["reversiplay"] = rpi
		err = session.Save(r, w)
		if err != nil {
			panic(err)
		}
	}
	rpi.SetmCallbacks(domain.NewCallbacksJson())
	rpi.SetmDelegate(domain.NewReversiPlayDelegate(domain.NewReversiPlayInterfaceImpl()))

	if err := r.ParseForm(); err != nil {
		log.Printf("parse form: %v", err)
	}
	fmt.Println(r.Form)
	function := r.FormValue("func")
	res := domain.NewResJson()
	switch function {
	case "setSetting":
		s := domain.NewReversiSetting()
		jsonText := r.FormValue("para")
		if err := json.Unmarshal([]byte(jsonText), &s); err != nil {
			log.Fatal(err)
		}
		rpi.GetmSetting().Copy(s)
		rpi.Reset()
		res.SetAuth("[SUCCESS]")
	case "reset":
		rpi.Reset()
		res.SetAuth("[SUCCESS]")
	case "reversiPlay":
		y, _ := strconv.Atoi(r.FormValue("y"))
		x, _ := strconv.Atoi(r.FormValue("x"))
		rpi.ReversiPlay(y, x)
		res.SetAuth("[SUCCESS]")
	}
	// rpi はコピーなので、手番などの変更を書き戻す。リクエストごとに作り直すものは保存しない
	saved := rpi
	saved.SetmCallbacks(nil)
	saved.SetmDelegate(nil)
	session.Values["reversiplay"] = saved
	err = session.Save(r, w)
	if err != nil {
		panic(err)
	}
	// jsonヘッダーを出力
	w.Header().Set("Content-Type", "application/json")
	// jsonエンコード
	res.SetCallbacks(rpi.GetmCallbacks())
	outputJSONgo, err := json.Marshal(res)
	if err != nil {
		panic(err)
	}
	// jsonデータを出力
	if _, err := w.Write(outputJSONgo); err != nil {
		log.Printf("write response: %v", err)
	}
}
