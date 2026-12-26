package shop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"shanraq.org/pkg/site"
)

// renderer builds the shop's pages in the site's template set, exactly as the
// module does at boot: the frame from pkg/site, the shop's own pages on top.
func renderer(t *testing.T) *site.Renderer {
	t.Helper()
	r := site.NewRenderer()
	r.Add(nil, templateFiles, "templates/*.html")
	if err := r.Build(); err != nil {
		t.Fatalf("parse shop templates: %v", err)
	}
	return r
}

// Every page, in every language: a missing translation key or a helper the shop
// forgot to register shows up here rather than as a 500 on a live page.
func TestShopTemplatesExecute(t *testing.T) {
	r := renderer(t)
	for _, lang := range site.Langs {
		base := site.Base{Title: "T", Lang: lang, ShowLangs: true, LangLinks: site.LangLinks("/shop", "")}
		p := Product{
			Slug: "go-book", Status: StatusAnnounced, Edition: "0.4",
			Title:   map[string]string{lang: "Книга"},
			Summary: map[string]string{lang: "Кратко"},
			Body:    map[string]string{lang: "# Заголовок\n\nтекст"},
			Plans: []Plan{
				{Code: "book", Title: map[string]string{lang: "Книга"},
					Includes: map[string]string{lang: "- PDF и EPUB"}},
				{Code: "kit", Price: 19900, Title: map[string]string{lang: "Книга и код"},
					Includes: map[string]string{lang: "- PDF, EPUB, HTML\n- код магазина"}},
			},
		}
		cases := []struct {
			name string
			data any
		}{
			{"shop_index", indexPage{Base: base, Products: []productCard{{
				Slug: "go-book", Title: "Книга", Summary: "Кратко", Edition: "0.4", Status: StatusAnnounced, From: 9900, OnSale: true,
			}}}},
			{"shop_index", indexPage{Base: base}}, // nothing published yet
			{"shop_product", productPage{Base: base, P: p, Title: "Книга", Summary: "Кратко",
				Body: site.RenderMarkdown(p.BodyIn(lang)), Notice: "ok", Packages: []packageView{
					{Code: "book", Title: "Книга", Includes: site.RenderMarkdown("- PDF и EPUB")},
					{Code: "kit", Title: "Книга и код", Price: 12900, Buyable: true,
						Includes: site.RenderMarkdown("- PDF, EPUB, HTML")},
				}}},
			{"shop_admin", adminPage{Base: base, Statuses: Statuses, Items: []adminItem{{P: p, Leads: 3, URL: "/shop/go-book"}}}},
		}
		for _, c := range cases {
			if err := r.Execute(io.Discard, c.name, c.data); err != nil {
				t.Errorf("execute %q (lang %s): %v", c.name, lang, err)
			}
		}
	}
}

// A product that is not on sale must not show a price, and one that is must not
// hide it. The two are decided in one place so a page and a checkout cannot
// disagree about whether something can be bought.
func TestOnSale(t *testing.T) {
	cases := []struct {
		name   string
		status string
		prices []int64
		want   bool
	}{
		{"selling, both packages priced", StatusSelling, []int64{9900, 19900}, true},
		{"selling, one package priced", StatusSelling, []int64{0, 19900}, true},
		{"selling, nothing priced", StatusSelling, []int64{0, 0}, false},
		{"selling, no packages at all", StatusSelling, nil, false},
		{"announced", StatusAnnounced, []int64{9900}, false},
		{"paused", StatusPaused, []int64{9900}, false},
		{"draft", StatusDraft, []int64{9900}, false},
	}
	for _, c := range cases {
		p := Product{Status: c.status}
		for i, price := range c.prices {
			p.Plans = append(p.Plans, Plan{Code: fmt.Sprintf("p%d", i), Price: price})
		}
		if got := p.OnSale(); got != c.want {
			t.Errorf("%s: OnSale = %v, want %v", c.name, got, c.want)
		}
	}
}

// The card in the list quotes the cheapest package that has a price.
func TestFrom(t *testing.T) {
	p := Product{Status: StatusSelling, Plans: []Plan{
		{Code: "kit", Price: 19900}, {Code: "book", Price: 9900}, {Code: "unpriced"},
	}}
	if got := p.From(); got != 9900 {
		t.Errorf("From = %d, want the cheapest priced package, 9900", got)
	}
	if got := (Product{}).From(); got != 0 {
		t.Errorf("with nothing priced From = %d, want 0", got)
	}
}

// The page copy falls back the way the rest of the site does: the reader's
// language, then Russian, then whatever is filled in — never an empty page.
func TestTextFallback(t *testing.T) {
	p := Product{Title: map[string]string{site.LangRU: "Книга"}}
	if got := p.TitleIn(site.LangKZ); got != "Книга" {
		t.Errorf("missing Kazakh title fell back to %q, want the Russian one", got)
	}
	p = Product{Title: map[string]string{site.LangEN: "Book"}}
	if got := p.TitleIn(site.LangKZ); got != "Book" {
		t.Errorf("with only English filled in, got %q", got)
	}
	if got := (Product{}).TitleIn(site.LangRU); got != "" {
		t.Errorf("an empty product must give an empty title, got %q", got)
	}
}

func TestValidEmail(t *testing.T) {
	for _, ok := range []string{"a@b.kz", "reader.name@mail.example.com", "x+tag@shanraq.org"} {
		if !validEmail(ok) {
			t.Errorf("validEmail(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "reader", "reader@", "@shanraq.org", "a@b", "a b@c.kz", "a@b.kz\nBcc: x@y.kz", "two@at@kz.kz"} {
		if validEmail(bad) {
			t.Errorf("validEmail(%q) = true, want false", bad)
		}
	}
}

// Nobody but leadership may change what the site sells or for how much. The
// pages are registered behind the session loader, so a request with no session
// is the ordinary case here.
func TestAdminNeedsLeadership(t *testing.T) {
	m := &Module{}
	r := chi.NewRouter()
	r.Get("/admin/shop", m.handleAdmin)
	r.Post("/admin/shop/{slug}", m.handleAdminSave)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/admin/shop"},
		{http.MethodPost, "/admin/shop/go-book"},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s without a session = %d, want 403", c.method, c.path, rec.Code)
		}
	}
}

func TestProductLD(t *testing.T) {
	const origin = "https://shanraq.org"
	for _, tc := range []struct {
		name, kind, status string
		price              int64
		wantType           string
	}{
		{"announced", "book", StatusAnnounced, 9900, "Book"},
		{"paused", "book", StatusPaused, 9900, "Book"},
		{"draft", "book", StatusDraft, 9900, "Book"},
		{"unpriced", "book", StatusSelling, 0, "Book"},
		{"other announcement", "bundle", StatusAnnounced, 9900, "WebPage"},
		{"on sale", "book", StatusSelling, 9900, "Product"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := Product{
				Slug: "other", Kind: tc.kind, Status: tc.status, CoverURL: "/static/shop/c.jpg",
				Title:   map[string]string{"ru": "Книга", "kz": "Кітап", "en": "Book"},
				Summary: map[string]string{"ru": "Кратко", "kz": "Қысқаша", "en": "Summary"},
				Plans:   []Plan{{Code: "extra"}, {Code: "book", Price: tc.price}},
			}
			for _, lang := range site.Langs {
				script := string(productLD("n0nce", origin, p, lang))
				start, data, ok := strings.Cut(script, ">")
				if !ok || !strings.Contains(start, `nonce="n0nce"`) ||
					!strings.Contains(start, "application/ld+json") {
					t.Fatalf("missing JSON-LD script or nonce: %s", script)
				}
				var ld map[string]any
				if err := json.Unmarshal([]byte(strings.TrimSuffix(data, "</script>")), &ld); err != nil {
					t.Fatal(err)
				}
				if ld["@type"] != tc.wantType || ld["name"] != p.Title[lang] ||
					ld["description"] != p.Summary[lang] || ld["url"] != origin+"/shop/other?lang="+lang ||
					ld["image"] != origin+p.CoverURL {
					t.Fatalf("wrong %s markup: %s", lang, script)
				}
				if tc.wantType != "Product" {
					for _, key := range []string{"offers", "review", "aggregateRating", "price", "brand", "category"} {
						if _, found := ld[key]; found {
							t.Errorf("unexpected %s in %s", key, script)
						}
					}
					continue
				}
				offers, ok := ld["offers"].([]any)
				if !ok || len(offers) != 1 {
					t.Fatalf("expected only the priced plan: %s", script)
				}
				offer, ok := offers[0].(map[string]any)
				if !ok || offer["@type"] != "Offer" || offer["price"] != float64(tc.price) ||
					offer["priceCurrency"] != "KZT" || offer["availability"] != "https://schema.org/InStock" ||
					offer["url"] != ld["url"] {
					t.Errorf("invalid offer: %s", script)
				}
			}
		})
	}
}

// The sample is accessible independently of the product's sale state.
func TestBookPublisherAndSampleLinks(t *testing.T) {
	r := renderer(t)
	for _, lang := range site.Langs {
		p := Product{Slug: "go-book", Kind: "book", Status: StatusSelling, Plans: []Plan{{Price: 9900}}}
		ld := string(productLD("n", "https://shanraq.org", p, lang))
		if !strings.Contains(ld, "978-5-93700-544-1") || strings.Contains(ld, "InStock") || strings.Contains(ld, "offers") {
			t.Error("expected publisher metadata without local prices")
		}
		page := productPage{Base: site.Base{Lang: lang}, P: p, Packages: []packageView{{Price: 9900, Buyable: true}}}
		var output bytes.Buffer
		if err := r.Execute(&output, "shop_product", page); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), site.T(lang, "shop.language_note")) || !strings.Contains(output.String(), "https://support.google.com/chrome/answer/173424") {
			t.Errorf("%s: missing HTML translation guidance", lang)
		}
		if !strings.Contains(output.String(), "/course/go?lang="+lang) || !strings.Contains(output.String(), site.T(lang, "shop.start_growth")) {
			t.Errorf("%s: missing translated free-course recommendation", lang)
		}
		if strings.Count(output.String(), `href="https://www.dmkpress.com/catalog/computer/programming/978-5-93700-544-1/"`) != 1 ||
			!strings.Contains(output.String(), site.T(lang, "shop.dmk_order")) ||
			strings.Contains(output.String(), `id="shop-notify"`) || strings.Contains(output.String(), `id="shop-plans-h"`) || !strings.Contains(output.String(), site.T(lang, "shop.dmk_summary")) {
			t.Errorf("%s: expected publisher order link without a waitlist", lang)
		}
		for _, stale := range []string{"предзаказ", "pre-order", "алдын ала тапсырыс", "февраль 2027", "february 2027", "2027 жылғы ақпан", site.T(lang, "shop.notify_title")} {
			if stale != "" && strings.Contains(strings.ToLower(output.String()), strings.ToLower(stale)) {
				t.Errorf("%s: outdated sale information: %s", lang, stale)
			}
		}
		for _, name := range []string{"read/toc.html", "go-book-preview.pdf", "go-book-preview.epub", "go-book-preview-html.zip", "go-book-preview-code.zip"} {
			if !strings.Contains(output.String(), "/static/shop/go-book-sample/0.21.0-sample/"+name) {
				t.Errorf("%s: missing sample link %s", lang, name)
			}
		}
	}
}
