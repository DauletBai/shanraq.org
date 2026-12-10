package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	contextWindow = 2048
	outputReserve = 128
)

func promptSize(hits []Hit, question string) int {
	return len(selectionInstructions) + len(evidencePrompt(hits, question))
}

// Keep the ranked prefix intact and never cut a quotation in the middle.
func fitEvidence(hits []Hit, question string, limit int) ([]Hit, error) {
	if promptSize(nil, question) > limit {
		return nil, errors.New("instructions and question exceed the byte budget")
	}
	for i := range hits {
		if promptSize(hits[:i+1], question) > limit {
			if i == 0 {
				return nil, errors.New("best passage exceeds the remaining byte budget")
			}
			return hits[:i], nil
		}
	}
	return hits, nil
}

type usage struct {
	Input  *int `json:"prompt_eval_count"`
	Output *int `json:"eval_count"`
}

// Lesson rates in USD per million tokens. These are invented for the exercise.
func (u usage) estimate() (float64, bool) {
	if u.Input == nil || u.Output == nil || *u.Input < 0 || *u.Output < 0 {
		return 0, false
	}
	return (2*float64(*u.Input) + 8*float64(*u.Output)) / 1_000_000, true
}

type generation struct {
	Answer Answer
	Usage  usage
}

var errBusy = errors.New("service temporarily unavailable")

func readEvents(body io.Reader, hits []Hit, progress io.Writer) (generation, error) {
	decoder := json.NewDecoder(io.LimitReader(body, 1<<20))
	var text strings.Builder
	for {
		var event struct {
			Response string `json:"response"`
			Done     bool   `json:"done"`
			Reason   string `json:"done_reason"`
			Error    string `json:"error"`
			usage
		}
		err := decoder.Decode(&event)
		if errors.Is(err, io.EOF) {
			return generation{}, io.ErrUnexpectedEOF
		}
		if err != nil {
			return generation{}, err
		}
		if event.Error != "" {
			return generation{}, fmt.Errorf("generation: %s", event.Error)
		}
		if event.Response != "" {
			text.WriteString(event.Response)
			fmt.Fprintf(progress, "fragment bytes=%d\n", len(event.Response))
		}
		if event.Done {
			if event.Reason == "length" {
				return generation{}, errors.New("output reserve exhausted")
			}
			answer, err := decodeChoice(hits, text.String())
			return generation{answer, event.usage}, err
		}
	}
}

func streamAttempt(ctx context.Context, client *http.Client, endpoint string, payload []byte, hits []Hit, log io.Writer) (generation, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return generation{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return generation{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusServiceUnavailable {
		return generation{}, errBusy
	}
	if resp.StatusCode != http.StatusOK {
		return generation{}, fmt.Errorf("model: %s", resp.Status)
	}
	return readEvents(resp.Body, hits, log)
}

func runStreamLab(ctx context.Context, client *http.Client, docs []Document, s Settings, question string, limit int, mode string, out, log io.Writer) error {
	if question == "" {
		return errors.New("supply a question")
	}
	ranked := qualifying(search(docs, s.Lang, question), s.Minimum)
	hits, err := fitEvidence(ranked, question, limit)
	if err != nil {
		return err
	}
	fmt.Fprintf(log, "selected=%d/%d prompt_bytes=%d limit=%d\n", len(hits), len(ranked), promptSize(hits, question), limit)
	if mode == "budget" {
		return nil
	}
	if len(hits) == 0 {
		fmt.Fprintln(out, "NO_EVIDENCE")
		return nil
	}
	payload, err := json.Marshal(map[string]any{
		"model":  s.Model,
		"system": selectionInstructions,
		"prompt": evidencePrompt(hits, question),
		"format": choiceSchema(hits),
		"stream": true,
		"options": map[string]int{
			"num_ctx":     contextWindow,
			"num_predict": outputReserve,
			"temperature": 0,
		},
	})
	if err != nil {
		return err
	}
	for attempt := 1; ; attempt++ {
		result, err := streamAttempt(ctx, client, s.Endpoint, payload, hits, log)
		if err == nil {
			if result.Answer.URL == "" {
				fmt.Fprintln(out, "NO_EVIDENCE")
			} else {
				fmt.Fprintln(out, result.Answer.Quote)
				fmt.Fprintln(out, result.Answer.URL)
			}
			if cost, known := result.Usage.estimate(); known {
				fmt.Fprintf(log, "completed_input=%d completed_output=%d example_usd=%.6f\n",
					*result.Usage.Input, *result.Usage.Output, cost)
			} else {
				fmt.Fprintln(log, "completed_usage=unknown")
			}
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == 2 || !(errors.Is(err, errBusy) || errors.Is(err, io.ErrUnexpectedEOF)) {
			return err
		}
		fmt.Fprintln(log, "retry: previous usage unknown; discarding draft")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
}
