package main

import (
	"reflect"
	"testing"
)

func TestParagraphsPreserveEvidence(t *testing.T) {
	doc := Document{
		Slug: "bulletin", Lang: "kz", Title: "Хабар",
		Body: " Бірінші жол.\r\nКелесі жол.\r\n \t\r\n\r\nЕкінші абзац. ",
		URL:  "https://example.org/bulletin",
	}
	got := paragraphs([]Document{{Body: " \n\n "}, doc})
	first, second := doc, doc
	first.Body = "Бірінші жол.\r\nКелесі жол."
	second.Body = "Екінші абзац."
	if !reflect.DeepEqual(got, []Document{first, second}) {
		t.Fatalf("unexpected passages: %+v", got)
	}
	hits := search(got, "kz", "Хабар")
	if len(hits) != 2 || hits[0].Body != first.Body {
		t.Fatalf("equal scores must retain paragraph order: %+v", hits)
	}
	if _, err := verify(hits, Choice{1, second.Body}); err == nil {
		t.Fatal("accepted text belonging to a different paragraph")
	}
}
