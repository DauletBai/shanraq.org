// Package kazakh provides paired dialogues for the Kazakh language course.
package kazakh

import (
	"embed"
	"net/http"
)

//go:embed *.json *.mp3 arman/*.json arman/*.mp3
var tracks embed.FS

// Serve is called only for a published lesson after the access check.
func Serve(w http.ResponseWriter, r *http.Request, name string) {
	http.ServeFileFS(w, r, tracks, name)
}
