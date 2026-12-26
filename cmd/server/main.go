// Package main starts the Reversigo HTTP server.
package main

import (
	"log"

	"github.com/yuta-yoshinaga/reversigo/internal/infrastructure/web"
)

func main() {
	app, err := web.NewReversiWeb("public", "")
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(app.Exec())
}
