package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// evaluate scores the retrieval step only. Each row contains a source slug
// (or "-" when the archive lacks the answer), a tab and the reader's query.
func evaluate(input io.Reader, output io.Writer, docs []Document, lang string, minimum int) error {
	if minimum < 1 {
		return fmt.Errorf("minimum score must be positive")
	}
	known := make(map[string]bool)
	for _, doc := range docs {
		if doc.Lang == lang {
			known[doc.Slug] = true
		}
	}
	var answered, correct, absent, rejected int
	scanner := bufio.NewScanner(input)
	for line := 1; scanner.Scan(); line++ {
		want, question, ok := strings.Cut(scanner.Text(), "\t")
		question = strings.TrimSpace(question)
		if !ok || question == "" || strings.Contains(question, "\t") {
			return fmt.Errorf("line %d: expected slug, tab and question", line)
		}
		if want != "-" && !known[want] {
			return fmt.Errorf("line %d: unknown source %q for %s", line, want, lang)
		}
		got, score := "-", 0
		hits := search(docs, lang, question)
		if len(hits) > 0 {
			score = hits[0].Score
		}
		if accepted := qualifying(hits, minimum); len(accepted) > 0 {
			got = accepted[0].Slug
		}
		if want == "-" {
			absent++
			if got == "-" {
				rejected++
			}
		} else {
			answered++
			if want == got {
				correct++
			}
		}
		fmt.Fprintf(output, "%s\twant=%s\tgot=%s\tscore=%d\n", question, want, got, score)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if answered+absent == 0 {
		return fmt.Errorf("empty evaluation set")
	}
	_, err := fmt.Fprintf(output, "correct sources: %d/%d\ncorrect refusals: %d/%d\n", correct, answered, rejected, absent)
	return err
}
