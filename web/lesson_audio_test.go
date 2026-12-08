package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLessonAudioNavigationAndRange(t *testing.T) {
	const path = "/course/ai-engineer/6-en.mp3"
	for _, tc := range []struct {
		name, url, dest, accept string
		status                  int
	}{
		{"document", path, "document", "*/*", 302},
		{"html fallback", path, "", "text/html", 302},
		{"media", path, "audio", "*/*", 206},
		{"download", path, "", "*/*", 206},
		{"explicit raw", path + "?raw=1", "document", "text/html", 206},
		{"missing", "/course/ai-engineer/999-en.mp3", "document", "text/html", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			req.Header.Set("Sec-Fetch-Dest", tc.dest)
			req.Header.Set("Accept", tc.accept)
			req.Header.Set("Range", "bytes=0-15")
			response := httptest.NewRecorder()
			StaticHandler().ServeHTTP(response, req)
			if response.Code != tc.status {
				t.Fatalf("status %d, want %d", response.Code, tc.status)
			}
			if tc.status == 302 && response.Header().Get("Location") != "/course/ai-engineer?audio=6&lang=en" {
				t.Fatalf("wrong redirect %q", response.Header().Get("Location"))
			}
			if tc.status == 206 && (response.Body.Len() != 16 || response.Header().Get("Content-Type") != "audio/mpeg") {
				t.Fatal("expected a 16-byte MP3 range")
			}
		})
	}
}
