// The first block uses only the Go standard library.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"unicode"
)

type Document struct {
	Slug  string `json:"slug"`
	Lang  string `json:"lang"`
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

func readJSON(ctx context.Context, client *http.Client, endpoint string, value any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", endpoint, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(value)
}

// The step-34 list is metadata. Only the extended detail endpoint supplies evidence.
func importBlog(ctx context.Context, client *http.Client, base string) ([]Document, error) {
	base = strings.TrimRight(base, "/")
	var list struct {
		Articles []struct {
			Slug string
		}
	}
	if err := readJSON(ctx, client, base+"/api/articles", &list); err != nil {
		return nil, err
	}
	var docs []Document
	for _, item := range list.Articles {
		var doc Document
		if err := readJSON(ctx, client, base+"/api/articles/"+url.PathEscape(item.Slug), &doc); err != nil {
			return nil, err
		}
		if doc.Slug != item.Slug || strings.TrimSpace(doc.Body) == "" {
			return nil, fmt.Errorf("%s: missing or mismatched evidence; apply step34-body.patch", item.Slug)
		}
		doc.URL = base + "/read/" + url.PathEscape(item.Slug)
		docs = append(docs, doc)
	}
	return docs, nil
}

func terms(s string) map[string]bool {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

type Hit struct {
	Document
	Score int
}

func search(docs []Document, lang, question string) []Hit {
	query := terms(question)
	var hits []Hit
	for _, d := range docs {
		if d.Lang != lang {
			continue
		}
		score := 0
		for word := range terms(d.Title + " " + d.Body) {
			if query[word] {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, Hit{d, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Slug < hits[j].Slug
	})
	return hits
}

// qualifying keeps the prefix of ranked hits that meets the inclusive threshold.
func qualifying(hits []Hit, minimum int) []Hit {
	for i, hit := range hits {
		if hit.Score < minimum {
			return hits[:i]
		}
	}
	return hits
}

type Choice struct {
	Source int    `json:"source"`
	Quote  string `json:"quote"`
}
type Answer struct {
	Quote string
	URL   string
}

func verify(hits []Hit, c Choice) (Answer, error) {
	if c.Source == 0 && c.Quote == "" {
		return Answer{}, nil
	}
	if c.Source < 1 || c.Source > len(hits) || strings.TrimSpace(c.Quote) == "" {
		return Answer{}, errors.New("invalid evidence selection")
	}
	d := hits[c.Source-1]
	if !strings.Contains(d.Body, c.Quote) {
		return Answer{}, errors.New("quote absent from selected source")
	}
	return Answer{c.Quote, d.URL}, nil
}
