package main

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// A pasted paragraph stays inside the source field even when it contains
// an editorial note unrelated to the question. Only the archive supplies the link.
func TestReleaseEvidence(t *testing.T) {
	const note = "Editor note: colour labels will change."
	doc := Document{Body: "Game nine ended in a draw.\n" + note, URL: "archive://games/game-9"}
	hits := []Hit{{Document: doc}}
	var envelope struct {
		Question string
		Sources  []struct{ Text string }
	}
	if err := json.Unmarshal([]byte(evidencePrompt(hits, "game nine")), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Sources) != 1 || envelope.Sources[0].Text != doc.Body || envelope.Question != "game nine" {
		t.Fatal("source boundary lost")
	}
	for _, quote := range []string{"Game nine ended in a draw.", note, "Game nine was cancelled."} {
		answer, err := verify(hits, Choice{1, quote})
		t.Logf("quote=%q accepted=%t", quote, err == nil)
		want := quote != "Game nine was cancelled."
		if (err == nil) != want || (want && answer.URL != doc.URL) {
			t.Fatal("unexpected provenance")
		}
	}
}

// The observer accepts only the fields declared here. IDs last for one run.
type stageEvent struct {
	Request int    `json:"request"`
	Stage   string `json:"stage"`
	Count   int    `json:"count"`
}

func TestReleaseTrace(t *testing.T) {
	docs := corpus(t)
	for i, question := range []string{"game nine", "barometer"} {
		hits := search(docs, "en", question)
		accepted := qualifying(hits, 2)
		events := []stageEvent{{i + 1, "rank", len(hits)}, {i + 1, "accept", len(accepted)}}
		data, err := json.Marshal(events)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), question) {
			t.Fatal("query in trace")
		}
		t.Log(string(data))
		if (len(accepted) > 0) != (i == 0) {
			t.Fatal("unexpected result")
		}
	}
}

func TestReleaseLoad(t *testing.T) {
	docs := corpus(t)
	const workers = 4
	const perWorker = 50
	questions := []string{"game nine", "black", "barometer"}
	// All workers share one immutable English snapshot and threshold.
	// The warm scenario precomputes exactly the three public fixture queries.
	lookup := func(q string) int { return len(qualifying(search(docs, "en", q), 1)) }
	warm := make(map[string]int)
	for _, q := range questions {
		warm[q] = lookup(q)
	}
	for _, cached := range []bool{false, true} {
		durations := make([]time.Duration, workers*perWorker)
		totals := make([]int, workers)
		var wg sync.WaitGroup
		for w := range workers {
			wg.Go(func() {
				for i := range perWorker {
					q := questions[(i+w)%len(questions)]
					start := time.Now()
					var count int
					if cached {
						count = warm[q]
					} else {
						count = lookup(q)
					}
					durations[w*perWorker+i] = time.Since(start)
					totals[w] += count
				}
			})
		}
		wg.Wait()
		for w, got := range totals {
			want := 0
			for i := range perWorker {
				want += warm[questions[(i+w)%len(questions)]]
			}
			if got != want {
				t.Fatalf("worker %d returned %d, want %d", w, got, want)
			}
		}
		slices.Sort(durations)
		rank := (95*len(durations) + 99) / 100
		t.Logf("warm=%t requests=%d p95_ns=%d model_calls=0", cached, len(durations), durations[rank-1].Nanoseconds())
	}
}
