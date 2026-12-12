package english

import (
	"encoding/json"
	"testing"
)

func TestEnglishDialogueTracks(t *testing.T) {
	for _, scene := range []string{"01-hello", "02-again", "03-cafe", "04-route", "05-meeting",
		"06-morning", "07-timetable", "08-lunch", "09-borrow", "10-club",
		"11-plans", "12-bus", "13-tickets", "14-rain", "15-interview",
		"16-bag", "17-desk", "18-last", "19-office", "20-found"} {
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
