package site

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// The frame must stand on its own: everything chrome.html calls has to come
// from BaseFuncs, or a module that renders a page without articles registered
// would fail to boot. This is the test that keeps the dependency pointing one
// way -- modules know about the site, the site knows nothing about a module.
func TestFrameParsesWithoutModules(t *testing.T) {
	r := NewRenderer()
	if err := r.Build(); err != nil {
		t.Fatalf("the site frame does not parse on its own: %v", err)
	}
	for _, name := range []string{"site_head", "site_header", "site_footer", "sidebar"} {
		if !r.Lookup(name) {
			t.Errorf("frame partial %q is missing", name)
		}
	}
}

// A page rendered before Build must say so, rather than serving an empty body
// with a 200.
func TestRenderBeforeBuildFails(t *testing.T) {
	r := NewRenderer()
	if err := r.Execute(io.Discard, "site_head", nil); err == nil {
		t.Fatal("execute before Build must fail")
	}
}

// A published course must be reachable from the footer in the reader's language.
func TestRustFooterLinkPreservesLanguage(t *testing.T) {
	r := NewRenderer()
	if err := r.Build(); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"kz", "ru", "en"} {
		t.Run(lang, func(t *testing.T) {
			var body bytes.Buffer
			if err := r.Execute(&body, "site_footer", Base{Lang: lang}); err != nil {
				t.Fatal(err)
			}
			want := `href="/course/rust?lang=` + lang + `"`
			if !strings.Contains(body.String(), want) {
				t.Fatalf("footer missing Rust link %s", want)
			}
			newCourse := `href="/course/kazakh-ai?lang=` + lang + `"`
			if !strings.Contains(body.String(), newCourse) {
				t.Fatalf("footer missing Kazakh AI link %s", newCourse)
			}
			cloudCourse := `href="/course/cloud-devops?lang=` + lang + `"`
			if !strings.Contains(body.String(), cloudCourse) {
				t.Fatalf("footer missing Cloud & DevOps link %s", cloudCourse)
			}
			shortNames := map[string]string{"kz": "ЖИ курсы", "ru": "Курс ИИ", "en": "AI course"}
			if !strings.Contains(body.String(), `/static/brand/brain.svg`) {
				t.Fatal("footer missing brain mark for the AI course")
			}
			if !strings.Contains(body.String(), `/static/brand/cloud.svg`) {
				t.Fatal("footer missing cloud mark for the Cloud & DevOps course")
			}
			mathCourse := `href="/course/mathematics?lang=` + lang + `"`
			if !strings.Contains(body.String(), mathCourse) {
				t.Fatalf("footer missing mathematics link %s", mathCourse)
			}
			if !strings.Contains(body.String(), `/static/brand/math.svg`) {
				t.Fatal("footer missing mathematics mark")
			}
			physicsCourse := `href="/course/physics?lang=` + lang + `"`
			if !strings.Contains(body.String(), physicsCourse) {
				t.Fatalf("footer missing Physics link %s", physicsCourse)
			}
			if !strings.Contains(body.String(), `/static/brand/physics.svg`) {
				t.Fatal("footer missing Physics mark")
			}
			chemistryCourse := `href="/course/chemistry?lang=` + lang + `"`
			if !strings.Contains(body.String(), chemistryCourse) {
				t.Fatalf("footer missing Chemistry link %s", chemistryCourse)
			}
			if !strings.Contains(body.String(), `/static/brand/chemistry.svg`) {
				t.Fatal("footer missing Chemistry mark")
			}
			informaticsCourse := `href="/course/informatics?lang=` + lang + `"`
			if !strings.Contains(body.String(), informaticsCourse) {
				t.Fatalf("footer missing Informatics link %s", informaticsCourse)
			}
			if !strings.Contains(body.String(), `/static/brand/informatics.svg`) {
				t.Fatal("footer missing Informatics mark")
			}
			kazakhCourse := `href="/course/kazakh-language?lang=` + lang + `"`
			if !strings.Contains(body.String(), kazakhCourse) {
				t.Fatalf("footer missing Kazakh course link %s", kazakhCourse)
			}
			if !strings.Contains(body.String(), "/static/brand/flags/kz.svg") || !strings.Contains(body.String(), "/static/brand/flags/gb.svg") || !strings.Contains(body.String(), `href="/course/english-language?lang=`+lang+`"`) {
				t.Fatal("footer missing Kazakh course mark")
			}
			if !strings.Contains(body.String(), shortNames[lang]) {
				t.Fatalf("footer missing short course name %q", shortNames[lang])
			}
			if strings.Contains(body.String(), `class="foot-course--soon"`) {
				t.Fatal("published courses still marked as coming soon")
			}
		})
	}
}

func TestKazakhAudioAssetSurvivesSafeMarkdown(t *testing.T) {
	out := string(RenderMarkdown(`[Слушать: Сәлем!](/static/course/kazakh-language/audio/kz-001.wav)`))
	if !strings.Contains(out, `href="/static/course/kazakh-language/audio/kz-001.wav"`) {
		t.Fatalf("Kazakh audio action lost its safe asset URL: %s", out)
	}
	if strings.Contains(out, "<button") {
		t.Fatalf("audio action must not require unsafe raw HTML: %s", out)
	}
}
