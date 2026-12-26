// Package main starts the Reversigo HTTP server.
package main

import (
	"log"

	"github.com/yuta-yoshinaga/reversigo/internal/infrastructure/web"
)

func main() { log.Fatal(web.NewReversiWeb("public", "").Exec()) }
