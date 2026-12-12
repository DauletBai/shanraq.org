package kazakh

import (
	"encoding/json"
	"io/fs"
	"maps"
	"strings"
	"testing"
)

type turn struct {
	Translation map[string]string
	Role        string
	Start, End  float64
	Words       []struct {
		Text       string
		Start, End float64
	}
	Listening map[string]struct {
		Question string
		Choices  []string
	}
}

func readScene(t *testing.T, name string) []turn {
	t.Helper()
	data, err := tracks.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var rows []turn
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) != 4 {
		t.Fatalf("%s: expected four turns, got %d: %v", name, len(rows), err)
	}
	audio, err := tracks.ReadFile(strings.TrimSuffix(name, ".json") + ".mp3")
	if err != nil || len(audio) < 3 || string(audio[:3]) != "ID3" {
		t.Fatalf("%s: missing MP3: %v", name, err)
	}
	var end float64
	for i, row := range rows {
		if row.Role != []string{"A", "B"}[i%2] || row.Start < end || row.End <= row.Start || len(row.Words) == 0 {
			t.Fatalf("%s: invalid turn %d", name, i)
		}
		if row.Translation["ru"] == "" || row.Translation["en"] == "" {
			t.Fatalf("%s: missing translation in turn %d", name, i)
		}
		end = row.Start
		for _, word := range row.Words {
			if word.Text == "" || word.Start+.001 < end || word.End <= word.Start || word.End > row.End+.001 {
				t.Errorf("%s: invalid timing for %q", name, word.Text)
			}
			end = word.End
		}
		end = row.End
	}
	return rows
}

func TestKazakhDialogues(t *testing.T) {
	files, err := fs.Glob(tracks, "*.json")
	if err != nil || len(files) != 80 {
		t.Fatalf("expected 80 lessons, got %d: %v", len(files), err)
	}
	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			first := readScene(t, name)
			second := readScene(t, "arman/"+name)
			questions := 0
			for i, row := range first {
				if !maps.Equal(row.Translation, second[i].Translation) || len(row.Words) != len(second[i].Words) {
					t.Fatalf("voice changes content in turn %d", i)
				}
				for j, word := range row.Words {
					if word.Text != second[i].Words[j].Text {
						t.Fatalf("voice changes word %d in turn %d", j, i)
					}
				}
				if row.Listening == nil {
					continue
				}
				questions++
				for _, lang := range []string{"kz", "ru", "en"} {
					task := row.Listening[lang]
					if task.Question == "" || len(task.Choices) != 3 {
						t.Fatalf("missing question or choices for %s", lang)
					}
					seen := map[string]bool{}
					for _, choice := range task.Choices {
						if choice == "" || seen[choice] {
							t.Fatalf("invalid choice %q for %s", choice, lang)
						}
						seen[choice] = true
					}
				}
			}
			if questions != 1 {
				t.Fatalf("want one listening question, got %d", questions)
			}
		})
	}
}
