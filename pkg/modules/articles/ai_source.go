package articles

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"

	"shanraq.org/pkg/site"
)

//go:generate python3 ../../../tools/course/bundle_ai_source.py

//go:embed ai_source.json
var aiSourceBundle []byte

var aiSources map[string]string

type aiSourcePage struct {
	Base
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

func (m *Module) handleAISource(w http.ResponseWriter, r *http.Request) {
	lang := site.ResolveLang(w, r)
	name := r.URL.Query().Get("file")
	if name == "" {
		name = "main.go"
	}
	source, ok := aiSources[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	files := make([]string, 0, len(aiSources))
	for file := range aiSources {
		files = append(files, file)
	}
	sort.Strings(files)

	lexer := map[string]string{
		".go": "go", ".mod": "go", ".json": "json", ".html": "go-html-template",
		".patch": "diff",
	}[path.Ext(name)]
	base := m.base(r, site.T(lang, "course.source"), lang)
	filter := "file=" + url.QueryEscape(name)
	base.CanonURL = site.CanonURL(r.URL.Path, filter, lang)
	base.LangLinks = site.LangLinks(r.URL.Path, filter)
	page := aiSourcePage{Base: base, Files: files, Name: name}
	if path.Ext(name) == ".tsv" {
		for _, row := range strings.Split(strings.TrimSuffix(source, "\n"), "\n") {
			page.Rows = append(page.Rows, strings.Split(row, "\t"))
		}
	} else {
		page.Code = RenderMarkdown("~~~~" + lexer + "\n" + strings.TrimSuffix(source, "\n") + "\n~~~~")
	}
	m.render(w, "ai_source", page)
}
