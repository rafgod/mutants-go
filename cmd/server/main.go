package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rafgod/mutants-go/internal/app"
)

func main() {
	addr := ":8000"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	application := app.NewApplication()
	log.Printf("mutants-go API listening on %s", addr)
	if err := http.ListenAndServe(addr, application.Handler); err != nil {
		log.Fatal(err)
	}
}
