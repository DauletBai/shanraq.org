package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The model can propose only this read-only tool. Opening a hit or confirming
// a bookmark belongs to the reader, outside the model response channel.
var archiveTool = json.RawMessage(`{
  "type": "function",
  "function": {
    "name": "archive_search",
    "description": "Find a source in the reader's current archive by keywords.",
    "parameters": {
      "type": "object",
      "properties": {
        "query": {"type": "string", "minLength": 1, "maxLength": 120}
      },
      "required": ["query"],
      "additionalProperties": false
    }
  }
}`)

type toolRequest struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func searchRequest(query string) toolRequest {
	args, _ := json.Marshal(map[string]string{"query": query})
	return toolRequest{Name: "archive_search", Arguments: args}
}

func (r toolRequest) query() (string, error) {
	if r.Name != "archive_search" {
		return "", errors.New("tool unavailable")
	}
	var args map[string]json.RawMessage
	if err := json.Unmarshal(r.Arguments, &args); err != nil || len(args) != 1 {
		return "", errors.New("expected only the query field")
	}
	var query string
	if err := json.Unmarshal(args["query"], &query); err != nil {
		return "", errors.New("query must be a string")
	}
	query = strings.TrimSpace(query)
	if query == "" || utf8.RuneCountInString(query) > 120 {
		return "", errors.New("query must contain 1 to 120 characters after trimming")
	}
	return query, nil
}

func planSearch(ctx context.Context, client *http.Client, endpoint, model, question string) (toolRequest, error) {
	payload, err := json.Marshal(map[string]any{
		"model":   model,
		"options": map[string]int{"temperature": 0},
		"stream":  false,
		"messages": []map[string]string{
			{"role": "system", "content": "For an archive question call archive_search once with concise keywords from the question. Otherwise decline."},
			{"role": "user", "content": question},
		},
		"tools": []json.RawMessage{archiveTool},
	})
	if err != nil {
		return toolRequest{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return toolRequest{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return toolRequest{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return toolRequest{}, fmt.Errorf("planner: %s", resp.Status)
	}
	var reply struct {
		Done    bool
		Message struct {
			ToolCalls []struct {
				Function toolRequest
			} `json:"tool_calls"`
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&reply); err != nil {
		return toolRequest{}, err
	}
	if !reply.Done || len(reply.Message.ToolCalls) != 1 {
		return toolRequest{}, errors.New("no single completed tool proposal")
	}
	return reply.Message.ToolCalls[0].Function, nil
}

type archiveSession struct {
	remaining int
	hits      []Hit
	current   *Document
	pending   string
	bookmark  string
}

func (s *archiveSession) find(docs []Document, settings Settings, request toolRequest) (string, error) {
	q, err := request.query()
	if err != nil {
		return "", err
	}
	s.hits = qualifying(search(docs, settings.Lang, q), settings.Minimum)
	s.current = nil
	s.pending = ""
	if len(s.hits) > 3 {
		s.hits = s.hits[:3]
	}
	if len(s.hits) == 0 {
		return "NO_EVIDENCE", nil
	}
	var lines []string
	for i, h := range s.hits {
		lines = append(lines, fmt.Sprintf("%d %s", i+1, h.Slug))
	}
	return strings.Join(lines, "\n"), nil
}

type proposeSearch func(context.Context, string) (toolRequest, error)

func (s *archiveSession) step(ctx context.Context, line string, docs []Document, settings Settings, plan proposeSearch) (string, error) {
	command, arg, _ := strings.Cut(strings.TrimSpace(line), " ")
	arg = strings.TrimSpace(arg)
	switch command {
	case "state":
		return fmt.Sprintf("steps=%d hits=%d pending=%q bookmark=%q", s.remaining, len(s.hits), s.pending, s.bookmark), nil
	case "confirm":
		if s.pending == "" || arg != s.pending {
			return "", errors.New("no matching pending bookmark")
		}
		s.bookmark = s.pending
		s.pending = ""
		return "bookmarked " + s.bookmark, nil
	case "search", "call", "plan", "open", "mark":
		if s.remaining == 0 {
			return "", errors.New("step budget exhausted")
		}
		s.remaining--
	default:
		return "", errors.New("unknown command")
	}
	switch command {
	case "search":
		return s.find(docs, settings, searchRequest(arg))
	case "call":
		var req toolRequest
		if err := json.Unmarshal([]byte(arg), &req); err != nil {
			return "", err
		}
		return s.find(docs, settings, req)
	case "plan":
		if arg == "" {
			return "", errors.New("supply a question")
		}
		req, err := plan(ctx, arg)
		if err != nil {
			return "", err
		}
		return s.find(docs, settings, req)
	case "open":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 || n > len(s.hits) {
			return "", errors.New("choose a number from the latest search")
		}
		s.current = &s.hits[n-1].Document
		s.pending = ""
		return s.current.Body + "\n" + s.current.URL, nil
	default: // mark
		if s.current == nil {
			return "", errors.New("open a source first")
		}
		s.pending = s.current.Slug
		return "pending " + s.pending, nil
	}
}

func agentLab(ctx context.Context, input io.Reader, output io.Writer, docs []Document, settings Settings, steps int, plan proposeSearch) error {
	if steps < 1 {
		return errors.New("steps must be positive")
	}
	session := archiveSession{remaining: steps}
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "quit" || ctx.Err() != nil {
			break
		}
		if line == "" {
			continue
		}
		result, err := session.step(ctx, line, docs, settings, plan)
		if err != nil {
			fmt.Fprintln(output, "STOP:", err)
			continue
		}
		fmt.Fprintln(output, result)
	}
	return scanner.Err()
}
