package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

var archiveCard = Document{
	Slug: "hours", Lang: "en", Title: "Archive", Body: "The archive closes at six.", URL: "https://example.org/archive",
}

const firstEvent = `{"response":"{\"source\":1,","done":false}`
const lastEvent = `{"response":"\"quote\":\"The archive closes at six.\"}","done":true,"done_reason":"stop","prompt_eval_count":120,"eval_count":30}`

func TestBudgetBoundary(t *testing.T) {
	hits := []Hit{{Document: archiveCard}, {Document: archiveCard}}
	limit := promptSize(hits[:1], "archive")
	selected, err := fitEvidence(hits, "archive", limit)
	if err != nil || len(selected) != 1 {
		t.Fatalf("exact fit: %v %v", selected, err)
	}
	if _, err := fitEvidence(hits, "archive", limit-1); err == nil {
		t.Fatal("partial passage accepted")
	}
}

func TestStreamEvents(t *testing.T) {
	hits := []Hit{{Document: archiveCard}}
	for _, tc := range []struct {
		name  string
		last  string
		valid bool
	}{
		{"complete", lastEvent, true},
		{"missing final event", "", false},
		{"altered quote", strings.Replace(lastEvent, "at six", "at ten", 1), false},
		{"output cut short", strings.Replace(lastEvent, "stop", "length", 1), false},
		{"server error", `{"error":"busy"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := readEvents(strings.NewReader(firstEvent+"\n"+tc.last), hits, io.Discard)
			if tc.valid != (err == nil) || (tc.valid && result.Answer.Quote != archiveCard.Body) {
				t.Fatalf("unexpected result: %+v, %v", result, err)
			}
		})
	}
}

func TestRestart(t *testing.T) {
	for _, failure := range []string{"unfinished", "busy", "always unfinished"} {
		t.Run(failure, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				if failure == "busy" && n == 1 {
					http.Error(w, "busy", http.StatusServiceUnavailable)
					return
				}
				fmt.Fprintln(w, firstEvent)
				if n > 1 && failure != "always unfinished" {
					fmt.Fprintln(w, lastEvent)
				}
			}))
			defer server.Close()
			settings := Settings{Lang: "en", Endpoint: server.URL, Minimum: 1}
			var out, log bytes.Buffer
			err := runStreamLab(context.Background(), server.Client(), []Document{archiveCard}, settings, "archive", 1024, "stream", &out, &log)
			if calls.Load() != 2 || !strings.Contains(log.String(), "previous usage unknown") {
				t.Fatalf("calls=%d log=%s", calls.Load(), log.String())
			}
			if failure == "always unfinished" {
				if !errors.Is(err, io.ErrUnexpectedEOF) || out.Len() != 0 {
					t.Fatalf("published incomplete answer: %q, %v", out.String(), err)
				}
				return
			}
			if err != nil || out.String() != archiveCard.Body+"\n"+archiveCard.URL+"\n" {
				t.Fatalf("fresh answer: %q, %v", out.String(), err)
			}
		})
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls atomic.Int32
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprintln(w, firstEvent)
		w.(http.Flusher).Flush()
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	go func() {
		<-started
		cancel()
	}()
	var out bytes.Buffer
	err := runStreamLab(ctx, server.Client(), []Document{archiveCard}, Settings{Lang: "en", Endpoint: server.URL, Minimum: 1}, "archive", 1024, "stream", &out, io.Discard)
	if !errors.Is(err, context.Canceled) || out.Len() != 0 || calls.Load() != 1 {
		t.Fatalf("err=%v output=%q attempts=%d", err, out.String(), calls.Load())
	}
}

func TestMeter(t *testing.T) {
	var totalInput, totalOutput int
	for _, counts := range []string{
		`{"prompt_eval_count":120,"eval_count":30}`,
		`{"prompt_eval_count":80,"eval_count":10}`,
	} {
		var u usage
		if err := json.Unmarshal([]byte(counts), &u); err != nil {
			t.Fatal(err)
		}
		totalInput += *u.Input
		totalOutput += *u.Output
	}
	total := usage{Input: &totalInput, Output: &totalOutput}
	cost, ok := total.estimate()
	if !ok || fmt.Sprintf("%.6f", cost) != "0.000720" {
		t.Fatalf("estimate=%f", cost)
	}
	if _, ok := (usage{}).estimate(); ok {
		t.Fatal("missing usage treated as zero")
	}
	t.Logf("input=%d output=%d example_usd=%.6f", totalInput, totalOutput, cost)
}
