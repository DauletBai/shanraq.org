package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestBelowThresholdSkipsModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("model called below threshold")
	}))
	defer server.Close()

	settings := Settings{Lang: "en", Endpoint: server.URL, Minimum: 2}
	answer, err := ask(context.Background(), server.Client(), corpus(t), settings, "Black")
	if err != nil || answer != (Answer{}) {
		t.Fatalf("expected an empty answer, got %+v, %v", answer, err)
	}
}

func TestModelContract(t *testing.T) {
	docs := corpus(t)
	const body = "Game nine ended in a draw. Instead of 32.e5, the stronger move was 32.Qc4."
	const question = "game nine"
	for _, tc := range []struct {
		name    string
		choice  Choice
		wantErr bool
	}{
		{"exact quote", Choice{1, "Game nine ended in a draw."}, false},
		{"excluded source", Choice{2, "Black"}, true},
		{"altered quote", Choice{1, "Game nine ended in a win."}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				var envelope struct{ Prompt string }
				if err := json.NewDecoder(r.Body).Decode(&envelope); err != nil {
					t.Error(err)
					return
				}
				var prompt struct {
					Question string
					Sources  []struct {
						Number int
						Text   string
					}
				}
				if err := json.Unmarshal([]byte(envelope.Prompt), &prompt); err != nil {
					t.Error(err)
					return
				}
				if prompt.Question != question || len(prompt.Sources) != 1 ||
					prompt.Sources[0].Number != 1 || prompt.Sources[0].Text != body {
					t.Errorf("unexpected evidence: %+v", prompt)
				}
				response, _ := json.Marshal(tc.choice)
				json.NewEncoder(w).Encode(map[string]any{"done": true, "response": string(response)})
			}))
			defer server.Close()

			settings := Settings{Lang: "en", Endpoint: server.URL, Minimum: 2}
			answer, err := ask(context.Background(), server.Client(), docs, settings, question)
			if calls.Load() != 1 || (err != nil) != tc.wantErr {
				t.Fatalf("calls=%d answer=%+v err=%v", calls.Load(), answer, err)
			}
			if !tc.wantErr && (answer.Quote != tc.choice.Quote || answer.URL != docs[5].URL) {
				t.Fatalf("unexpected citation: %+v", answer)
			}
		})
	}
}
