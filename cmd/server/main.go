package main

import (
	"log"
	"net/http"

	"github.com/hsm-gustavo/termo-clone/site"
	"github.com/hsm-gustavo/termo-clone/site/static"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", site.Game)
	mux.HandleFunc("POST /guess", site.Game)
	mux.Handle("GET /static/", http.StripPrefix("/static/", static.Handler()))

	log.Print("Servidor disponível em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
