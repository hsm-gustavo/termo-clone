package static

import (
	"embed"
	"net/http"
)

//go:embed js css
var StaticFiles embed.FS

func Handler() http.Handler {
	return http.FileServer(http.FS(StaticFiles))
}
