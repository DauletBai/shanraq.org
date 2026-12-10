// Package aisource supplies the highlighted files of the AI Engineer teaching project.
package aisource

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"path"
	"sort"
	"strings"

	"shanraq.org/pkg/site"
)

//go:generate python3 ../../../../tools/course/bundle_ai_source.py

//go:embed ai_source.json
var aiSourceBundle []byte

var aiSources map[string]string

type File struct {
	Files []string
	Name  string
	Code  template.HTML
	Rows  [][]string
}

func init() {
	if err := json.Unmarshal(aiSourceBundle, &aiSources); err != nil {
		panic(err)
	}
}

// Open looks up a bundled file. Only tracked teaching files are addressable.
func Open(name string) (File, bool) {
	source, ok := aiSources[name]
	if !ok {
		return File{}, false
	}
	files := make([]string, 0, len(aiSources))
	for file := range aiSources {
		files = append(files, file)
	}
	sort.Strings(files)

	lexer := map[string]string{
		".go": "go", ".mod": "go", ".json": "json", ".html": "go-html-template",
		".patch": "diff", ".sql": "sql", ".yaml": "yaml", ".csv": "csv",
	}[path.Ext(name)]
	page := File{Files: files, Name: name}
	if path.Ext(name) == ".tsv" {
		for _, row := range strings.Split(strings.TrimSuffix(source, "\n"), "\n") {
			page.Rows = append(page.Rows, strings.Split(row, "\t"))
		}
	} else {
		page.Code = site.RenderMarkdown("~~~~" + lexer + "\n" + strings.TrimSuffix(source, "\n") + "\n~~~~")
	}
	return page, true
}
