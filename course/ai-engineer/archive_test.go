package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func corpus(t *testing.T) []Document {
	t.Helper()
	var docs []Document
	if err := json.Unmarshal(sample, &docs); err != nil {
		t.Fatal(err)
	}
	return docs
}

// Each expected source was labelled before ranking, independently of scores.
func TestRetrieval(t *testing.T) {
	docs := corpus(t)
	for _, c := range []struct{ lang, q, slug string }{
		{"ru", "шестой партии 25 Qxc4", "game-6"},
		{"kz", "Алтыншы партияда", "game-6"},
		{"en", "game six", "game-6"},
		{"ru", "девятая партия", "game-9"},
		{"kz", "Тоғызыншы партия", "game-9"},
		{"en", "game nine 32.Qc4", "game-9"},
		{"ru", "температура", ""},
		{"kz", "температура", ""},
		{"en", "temperature", ""},
	} {
		hits := search(docs, c.lang, c.q)
		got := ""
		if len(hits) > 0 {
			got = hits[0].Slug
		}
		if got != c.slug {
			t.Errorf("%s: got %q want %q", c.q, got, c.slug)
		}
	}
}

func TestEvidence(t *testing.T) {
	hits := search(corpus(t), "en", "game nine")
	exact := hits[0].Body
	invalid := []Choice{
		{7, exact},
		{2, exact},
		{1, "He won by checkmate."},
		{1, ""},
		{0, "invented"},
	}
	for _, c := range invalid {
		if _, err := verify(hits, c); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
	if a, err := verify(hits, Choice{1, exact}); err != nil || a.URL != hits[0].URL {
		t.Fatalf("citation: %+v %v", a, err)
	}
	if a, err := verify(hits, Choice{}); err != nil || a.URL != "" {
		t.Fatal("abstention", a, err)
	}
}

func TestModelRoundTrip(t *testing.T) {
	docs := corpus(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Model, Prompt string
			Stream        bool
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.Model != "demo" || p.Stream {
			t.Error("request", p, err)
		}
		var data struct {
			Sources []struct {
				Number int
				Text   string
			}
		}
		if err := json.Unmarshal([]byte(p.Prompt), &data); err != nil || len(data.Sources) == 0 {
			t.Error("sources", err)
			return
		}
		c, _ := json.Marshal(Choice{data.Sources[0].Number, data.Sources[0].Text})
		json.NewEncoder(w).Encode(map[string]any{"done": true, "response": string(c)})
	}))
	defer server.Close()
	s := Settings{Lang: "en", Model: "demo", Endpoint: server.URL, Minimum: 1}
	a, err := ask(context.Background(), server.Client(), docs, s, "game nine")
	if err != nil || a.Quote != docs[5].Body || a.URL != docs[5].URL {
		t.Fatal(a, err)
	}
	t.Log(a.Quote, a.URL)
}

func TestImport(t *testing.T) {
	withBody := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/articles":
			w.Write([]byte(`{"articles":[{"slug":"first"}]}`))
		case "/api/articles/first":
			d := Document{Slug: "first", Lang: "kz", Title: "One"}
			if withBody {
				d.Body = "Two"
			}
			json.NewEncoder(w).Encode(d)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	docs, err := importBlog(context.Background(), server.Client(), server.URL)
	if err != nil || len(docs) != 1 || docs[0].URL != server.URL+"/read/first" {
		t.Fatal(docs, err)
	}
	withBody = false
	if _, err := importBlog(context.Background(), server.Client(), server.URL); err == nil {
		t.Fatal("metadata accepted as evidence")
	}
}
