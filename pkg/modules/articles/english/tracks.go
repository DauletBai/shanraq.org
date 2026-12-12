// Package english serves pronunciation recordings and aligned word cues.
package english

import (
	"embed"
	"net/http"
)

//go:embed *.mp3 *.json us/*.mp3 us/*.json
var tracks embed.FS

// Serve sends a bundled recording or transcript after the caller has checked lesson access.
func Serve(w http.ResponseWriter, r *http.Request, name string) {
	http.ServeFileFS(w, r, tracks, name)
}
