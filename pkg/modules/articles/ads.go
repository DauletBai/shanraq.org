package articles

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"shanraq.org/pkg/site"
)

// houseAds fills the sidebar slot when nothing is sold for this surface. It
// introduces our own books and product before offering the advertising space.
//
// It replaced three invented car adverts with prices attached. Those implied
// advertisers who do not exist, and a made-up price beside a made-up car is the
// kind of prop that stops being obviously a prop the moment somebody screenshots
// it. A slot that says "this space is free" is worth more than one pretending to
// be sold.
//
// Each claim here is one the site can actually stand behind: the aside is
// sticky and never covers the text, no third-party ad network is loaded on any
// page, and /advertise really does show a rate card and a live availability
// calendar. Deliberately absent: audience figures. Most recorded traffic is
// crawlers and datacenter addresses, so any number quoted here would flatter.
func houseAds(lang string) []Ad {
	slides := []struct{ key, cta string }{
		// Keep the two book previews together.
		{"tartar", tartarSampleURL},
		// The Go book remains available on the next slide.
		{"book", "/shop/go-book"},
		{"adam", "/adam"},
		{"free", "/advertise"},   // the direct offer
		{"beside", "/advertise"}, // the format: beside the text, never over it
		{"notrack", "/privacy"},  // no third-party tracking — a real difference
		{"price", "/advertise"},  // open rate card, no agency in between
		{"realty", "/advertise"}, // the audience nearest to a buying decision
	}
	out := make([]Ad, 0, len(slides))
	for _, s := range slides {
		if s.key == "tartar" {
			out = append(out, tartarSlide(lang))
			continue
		}
		if s.key == "book" {
			out = append(out, bookSlide(lang))
			continue
		}
		out = append(out, houseSlide(lang, s.key, s.cta))
	}
	return out
}

const tartarSampleURL = "/book/tartar-i-ya"
const tartarCoverURL = "/static/shop/tartar-i-ya-sample/cover.jpg"

func tartarSlide(lang string) Ad {
	ad := houseSlide(lang, "tartar", tartarSampleURL)
	ad.Image = tartarCoverURL
	return ad
}

// bookSlide shows the Go book cover as the whole slide.
func bookSlide(lang string) Ad {
	ad := houseSlide(lang, "book", "/shop/go-book")
	ad.Image = bookCoverURL
	if lang == LangEN {
		ad.URL = englishBookSample + "/index.html"
		ad.Image = englishBookSample + "/cover.jpg"
	}
	return ad
}

// bookCoverURL is the cover the book slide shows. It is the product's own
// cover file; the product row may point somewhere else once the owner replaces
// it in the panel, and then this is the one line to follow.
const englishBookSample = "/static/shop/go-book-sample/en-2026-11-25"

const bookCoverURL = "/static/shop/go-book-sample/0.21.0-sample/read/cover/go-book-dmk.jpg"

// houseSlide builds one house slide from its string key and where it leads.
func houseSlide(lang, key, cta string) Ad {
	return Ad{
		AnalyticsID: "house-" + key,
		URL:         cta,
		Title:       site.T(lang, "house."+key+"_title"),
		Desc:        site.T(lang, "house."+key+"_desc"),
		Price:       site.T(lang, "house."+key+"_cta"),
		House:       true,
	}
}

// ownAds is what a page outside the sold surfaces carries.
//
// Only three surfaces are sold -- listings, articles, the home page -- so every
// other address returned no ads at all: no card in the aside, and a footer
// falling through to the generic "your ad could be here". That is most of the
// site by count. The thousand forecast pages alone carried nothing, and they
// are the pages a stranger arrives on.
//
// Nothing is sold there, so nothing is displaced: the space shows our books
// and product as rotating slides.
//
// A product is left out on its own pages, where the slide would point at the
// page the reader is already on: Adam on /adam, the Go book under /shop.
// /advertise keeps the slot empty -- its whole subject is selling the space
// rather than filling it.
func ownAds(r *http.Request, lang string) []Ad {
	p := r.URL.Path
	if strings.HasPrefix(p, "/advertise") {
		return nil
	}
	out := make([]Ad, 0, 3)
	if !strings.HasPrefix(p, tartarSampleURL) {
		out = append(out, tartarSlide(lang))
	}
	if !strings.HasPrefix(p, "/shop") {
		out = append(out, bookSlide(lang))
	}
	if p != "/adam" {
		out = append(out, houseSlide(lang, "adam", "/adam"))
	}
	return out
}

// adSurfaceFor maps a request to the surface it belongs to, mirroring the
// surfaces sold in the advertiser cabinet.
func adSurfaceFor(r *http.Request) string {
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/listings"):
		return surfaceRealestate
	case strings.HasPrefix(p, "/read/"):
		return surfaceArticles
	case p == "/":
		if cat := r.URL.Query().Get("cat"); cat != "" && site.IsCategory(cat) {
			return adRubricSurface(cat)
		}
		return surfaceHome
	}
	return ""
}

// The framework campaign only leads the unsold home sidebar.
func sidebarHouseAds(surface, lang string) []Ad {
	slides := houseAds(lang)
	if surface != surfaceHome {
		return slides
	}
	framework := houseSlide(lang, "framework", "https://shanraq.com/")
	framework.Image = "/static/ads/shanraq-framework-home.png"
	return append([]Ad{framework}, slides...)
}

// sidebarAds serves the paid placements booked for this page's zone, falling
// back to the house slides when none are running. It used to return nil on an
// unsold surface, which is why the slot never appeared at all and the sidebar
// filled the space with a carousel repeating the page's own headlines.
//
// A page with no surface at all -- a forecast, the rates, a static page -- gets
// our own product rather than nothing; see ownAds.
func (m *Module) sidebarAds(r *http.Request, lang string) []Ad {
	surface := adSurfaceFor(r)
	if surface == "" || (m.ads == nil && surface != surfaceHome) {
		return ownAds(r, lang)
	}
	if m.ads == nil {
		return sidebarHouseAds(surface, lang)
	}
	orders, err := m.ads.ActiveBySurface(r.Context(), surface, lang, m.adPageGeo(r), 12)
	if err != nil {
		m.rt.Logger.Warn("sidebar ads", zap.Error(err))
	}
	if err != nil || len(orders) == 0 {
		return sidebarHouseAds(surface, lang)
	}
	out := make([]Ad, 0, len(orders))
	for _, o := range orders {
		url := o.TargetURL
		if url == "" {
			url = "#"
		}
		// Price doubles as the button label. An order booked without one would
		// otherwise render a button reading just "→".
		cta := strings.TrimSpace(o.CTA)
		if cta == "" {
			cta = site.T(lang, "ad.learn_more")
		}
		out = append(out, Ad{AnalyticsID: "order-" + o.ID, Image: o.ImageURL, Title: o.Title, Desc: o.Body, Price: cta, URL: url})
	}
	return out
}

// adPageGeo is the page's own geography, used to decide which geo-targeted
// bookings belong on it.
//
// Only two kinds of page carry a place: the page of a place, and an article
// written for one. Everything else — the front page, a rubric, a listing —
// belongs to no particular geography and therefore carries only the bookings
// that were bought for none.
func (m *Module) adPageGeo(r *http.Request) uuid.UUID {
	if m.store == nil {
		return uuid.Nil
	}
	p := r.URL.Path
	var id uuid.UUID
	var err error
	switch {
	case strings.HasPrefix(p, "/place/"):
		slug := strings.Trim(strings.TrimPrefix(p, "/place/"), "/")
		if slug == "" || strings.Contains(slug, "/") {
			return uuid.Nil
		}
		id, err = m.store.PlaceIDBySlug(r.Context(), slug)
	case strings.HasPrefix(p, "/read/"):
		slug := strings.Trim(strings.TrimPrefix(p, "/read/"), "/")
		if slug == "" || strings.Contains(slug, "/") {
			return uuid.Nil
		}
		id, err = m.store.ArticlePlaceBySlug(r.Context(), slug)
	default:
		return uuid.Nil
	}
	if err != nil {
		m.rt.Logger.Warn("ad page geo", zap.Error(err))
		return uuid.Nil
	}
	return id
}
