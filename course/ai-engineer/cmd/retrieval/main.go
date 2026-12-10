// Compare candidate lists before passing a passage to the archive assistant.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"
)

type passage struct {
	id, text string
	vector   []float64
}

// The two coordinates are hand-assigned for arithmetic practice.
var corpus = []passage{
	{"archive", "The archive closes at noon.", []float64{3, 0}},
	{"pool", "The pool opens on Sunday.", []float64{0, 2}},
	{"seminar", "The seminar begins at noon in Room B.", []float64{1, 1}},
}

func cosine(a, b []float64) (float64, error) {
	if len(a) == 0 || len(a) != len(b) {
		return 0, errors.New("embedding dimensions differ or are empty")
	}
	var dot, aa, bb float64
	for i := range a {
		dot += a[i] * b[i]
		aa += a[i] * a[i]
		bb += b[i] * b[i]
	}
	if aa == 0 || bb == 0 {
		return 0, errors.New("zero vector has no direction")
	}
	return dot / (math.Sqrt(aa) * math.Sqrt(bb)), nil
}

type candidate struct {
	id    string
	score float64
}

func rank(list []candidate) []candidate {
	sort.Slice(list, func(i, j int) bool {
		if list[i].score == list[j].score {
			return list[i].id < list[j].id
		}
		return list[i].score > list[j].score
	})
	return list
}

func words(s string) map[string]bool {
	set := make(map[string]bool)
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		set[w] = true
	}
	return set
}

func lexical(query string) []candidate {
	var hits []candidate
	terms := words(query)
	for _, p := range corpus {
		score := 0
		for term := range words(p.text) {
			if terms[term] {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, candidate{p.id, float64(score)})
		}
	}
	return rank(hits)
}

func fuse(lists ...[]candidate) []candidate {
	scores := make(map[string]float64)
	for _, list := range lists {
		for i, c := range list {
			scores[c.id] += 1 / float64(60+i+1)
		}
	}
	var result []candidate
	for id, score := range scores {
		result = append(result, candidate{id, score})
	}
	return rank(result)
}

func embed(model string, inputs []string) ([][]float64, error) {
	request := struct {
		Model string   `json:"model"`
		Input []string `json:"input"`
	}{model, inputs}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 90 * time.Second}
	resp, err := client.Post("http://127.0.0.1:11434/api/embed", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embed: %s (is %s installed?)", resp.Status, model)
	}
	var result struct {
		Embeddings [][]float64 `json:"embeddings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Embeddings) != len(inputs) {
		return nil, errors.New("expected one vector per input")
	}
	return result.Embeddings, nil
}

func run(query, model string) error {
	var vectors [][]float64
	if model == "" {
		queries := map[string][]float64{
			"records shut": {2, 0}, "pool": {0, 1}, "meeting": {1, 1}, "ticket price": {0, 1},
		}
		q, ok := queries[query]
		if !ok {
			return errors.New("use records shut, pool, meeting or ticket price in fixture mode; use -model for other questions")
		}
		vectors = append(vectors, q)
		for _, p := range corpus {
			vectors = append(vectors, p.vector)
		}
	} else {
		inputs := []string{query}
		for _, p := range corpus {
			inputs = append(inputs, p.text)
		}
		var err error
		vectors, err = embed(model, inputs)
		if err != nil {
			return err
		}
	}
	var dense []candidate
	for i, p := range corpus {
		score, err := cosine(vectors[0], vectors[i+1])
		if err != nil {
			return err
		}
		dense = append(dense, candidate{p.id, score})
	}
	rank(dense)
	sparse := lexical(query)
	printList("lexical", sparse)
	printList("vector", dense)
	printList("fusion", fuse(sparse, dense))
	return nil
}

func printList(label string, list []candidate) {
	fmt.Printf("%s:", label)
	for _, c := range list {
		fmt.Printf(" %s=%.4f", c.id, c.score)
	}
	fmt.Println()
}

func main() {
	query := flag.String("q", "records shut", "question")
	model := flag.String("model", "", "local Ollama embedding model; empty uses the hand-built vectors")
	flag.Parse()
	if err := run(*query, *model); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
