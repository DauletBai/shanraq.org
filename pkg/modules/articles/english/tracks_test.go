package english

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEnglishDialogueTracks(t *testing.T) {
	for _, scene := range []string{"01-hello", "02-again", "03-cafe", "04-route", "05-meeting",
		"06-morning", "07-timetable", "08-lunch", "09-borrow", "10-club",
		"11-plans", "12-bus", "13-tickets", "14-rain", "15-interview",
		"16-bag", "17-desk", "18-last", "19-office", "20-found",
		"21-list", "22-fruit", "23-price", "24-swap", "25-change"} {
		for _, prefix := range []string{"", "us/"} {
			name := prefix + scene
			t.Run(name, func(t *testing.T) {
				data, err := tracks.ReadFile(name + ".json")
				if err != nil {
					t.Fatal(err)
				}
				var rows []struct {
					Translation map[string]string
					Role        string
					Start, End  float64
					Words       []struct {
						Text       string
						Start, End float64
					}
				}
				if err := json.Unmarshal(data, &rows); err != nil {
					t.Fatal(err)
				}
				if len(rows) != 4 {
					t.Fatalf("want four turns, got %d", len(rows))
				}
				var end float64
				for i, row := range rows {
					if row.Role != []string{"A", "B"}[i%2] || row.Start < end || row.End <= row.Start || len(row.Words) == 0 {
						t.Fatalf("invalid turn %d", i)
					}
					if row.Translation["kz"] == "" || row.Translation["ru"] == "" {
						t.Fatalf("missing translation in turn %d", i)
					}
					end = row.Start
					for _, word := range row.Words {
						if word.Text == "" || word.Start+.001 < end || word.End <= word.Start || word.End > row.End+.012 {
							t.Errorf("invalid cue for %q in turn %d", word.Text, i)
						}
						end = word.End
					}
					end = row.End
				}
				audio, err := tracks.ReadFile(name + ".mp3")
				if err != nil || len(audio) < 3 || string(audio[:3]) != "ID3" {
					t.Fatal("missing MP3 recording", err)
				}
			})
		}
	}
}

func TestListeningTasks(t *testing.T) {
	files, err := tracks.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		name := file.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			data, err := tracks.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			var rows []struct {
				Listening map[string]struct {
					Question string
					Choices  []string
				}
			}
			if err := json.Unmarshal(data, &rows); err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, row := range rows {
				if row.Listening == nil {
					continue
				}
				found++
				for _, lang := range []string{"ru", "kz", "en"} {
					task := row.Listening[lang]
					if task.Question == "" || len(task.Choices) != 3 {
						t.Fatalf("missing question or choices in %s", lang)
					}
					seen := map[string]bool{}
					for _, choice := range task.Choices {
						if choice == "" || seen[choice] {
							t.Fatalf("missing or repeated %s choice", lang)
						}
						seen[choice] = true
					}
				}
			}
			if found != 1 {
				t.Fatalf("want one listening question, got %d", found)
			}
		})
	}
}
