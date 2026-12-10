package main

import (
	"regexp"
	"strings"
)

// A blank line separates paragraphs; a single line break belongs to the text.
var paragraphBreak = regexp.MustCompile(`\r?\n[\t ]*\r?\n`)

func paragraphs(docs []Document) []Document {
	var passages []Document
	for _, doc := range docs {
		for _, section := range paragraphBreak.Split(doc.Body, -1) {
			body := strings.TrimSpace(section)
			if body == "" {
				continue
			}
			passage := doc
			passage.Body = body
			passages = append(passages, passage)
		}
	}
	return passages
}
