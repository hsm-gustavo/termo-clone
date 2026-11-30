package main

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
	"github.com/hsm-gustavo/termo-clone/site/static"
	"github.com/hsm-gustavo/termo-clone/site/views"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", templ.Handler(views.Index()))
	mux.Handle("GET /static/", http.StripPrefix("/static/", static.Handler()))

	log.Print("Servidor disponível em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
