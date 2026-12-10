package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestToolArguments(t *testing.T) {
	for _, args := range []string{
		`{}`, `{"query":42}`, `{"query":" "}`, `{"query":"nine","lang":"ru"}`,
	} {
		if _, err := (toolRequest{"archive_search", json.RawMessage(args)}).query(); err == nil {
			t.Errorf("accepted %s", args)
		}
	}
	for _, n := range []int{120, 121} {
		_, err := searchRequest(strings.Repeat("ә", n)).query()
		if (err == nil) != (n == 120) {
			t.Errorf("length %d: %v", n, err)
		}
	}
}

func TestArchiveSession(t *testing.T) {
	var docs []Document
	if err := json.Unmarshal(sample, &docs); err != nil {
		t.Fatal(err)
	}
	run := func(lines string, steps int) string {
		t.Helper()
		var out bytes.Buffer
		err := agentLab(context.Background(), strings.NewReader(lines), &out, docs, Settings{Lang: "en", Minimum: 1}, steps, nil)
		if err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	const prepare = "search nine\nopen 1\nmark\n"
	got := run(prepare+"search six\nconfirm game-6\nconfirm game-9\nconfirm game-9\nstate", 3)
	want := []string{"1 game-9", "Game nine ended in a draw.", "pending game-9", "STOP: step budget exhausted",
		"STOP: no matching pending bookmark", "bookmarked game-9", "STOP: no matching pending bookmark",
		`steps=0 hits=1 pending="" bookmark="game-9"`}
	remainder := got
	for _, part := range want {
		_, after, found := strings.Cut(remainder, part)
		if !found {
			t.Fatalf("missing %q: %s", part, got)
		}
		remainder = after
	}
	got = run(prepare+"search lactose\nopen 1\nconfirm game-9\nstate", 5)
	if !strings.Contains(got, "NO_EVIDENCE") || !strings.Contains(got, `hits=0 pending="" bookmark=""`) {
		t.Fatal(got)
	}
	if got := run("state\nopen 1", 2); !strings.Contains(got, `hits=0 pending="" bookmark=""`) || !strings.Contains(got, "choose a number") {
		t.Fatal(got)
	}
}

func TestArchivePlanner(t *testing.T) {
	var docs []Document
	if err := json.Unmarshal(sample, &docs); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, response, want string }{
		{"search", `{"done":true,"message":{"tool_calls":[{"function":{"name":"archive_search","arguments":{"query":"nine"}}}]}}`, "1 game-9"},
		{"no proposal", `{"done":true,"message":{"content":"guess"}}`, "no single completed tool proposal"},
		{"two proposals", `{"done":true,"message":{"tool_calls":[{},{}]}}`, "no single completed tool proposal"},
		{"incomplete", `{"done":false,"message":{"tool_calls":[{}]}}`, "no single completed tool proposal"},
		{"confirmation is human", `{"done":true,"message":{"tool_calls":[{"function":{"name":"confirm","arguments":{}}}]}}`, "tool unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Tools    []json.RawMessage
					Messages []map[string]string
				}
				if r.URL.Path != "/api/chat" || json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Tools) != 1 || len(req.Messages) != 2 {
					t.Error("unexpected planner request")
				}
				_, _ = w.Write([]byte(tc.response))
			}))
			defer server.Close()
			plan := func(ctx context.Context, q string) (toolRequest, error) {
				return planSearch(ctx, server.Client(), server.URL+"/api/chat", "fixture", q)
			}
			var out bytes.Buffer
			err := agentLab(context.Background(), strings.NewReader("plan game nine\nstate"), &out, docs, Settings{Lang: "en", Minimum: 1}, 1, plan)
			if err != nil || !strings.Contains(out.String(), tc.want) || !strings.Contains(out.String(), "steps=0") {
				t.Fatalf("%s: %v", out.String(), err)
			}
		})
	}
}
