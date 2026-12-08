package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestLabDecision(t *testing.T) {
	var docs []Document
	if err := json.Unmarshal(sample, &docs); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		file string
		cut  int
		want string
	}{
		{"development", 1, "correct sources: 2/2\ncorrect refusals: 1/2\n"},
		{"development", 2, "correct sources: 1/2\ncorrect refusals: 2/2\n"},
		{"development", 3, "correct sources: 1/2\ncorrect refusals: 2/2\n"},
		{"holdout", 2, "correct sources: 1/2\ncorrect refusals: 1/2\n"},
	} {
		data, err := os.ReadFile("lab/" + tc.file + ".tsv")
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := evaluate(bytes.NewReader(data), &out, docs, "en", tc.cut); err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(out.String(), tc.want) {
			t.Errorf("%s at %d: %s", tc.file, tc.cut, out.String())
		}
	}
}
