package web

import (
	"strings"
	"time"

	"github.com/JEub/steveeubankspress/internal/store"
)

// bookView is the template shape of a book. Strings are already filled in;
// the template does not see database NULL.
type bookView struct {
	Title       string
	Subtitle    string
	Slug        string
	Description string
	Cover       string
	TagLine     string
	Buy         []buyLink
	Publisher   string
	Published   string
	ISBN        string
	PageCount   int64
	Press       []pressView
}

type buyLink struct {
	Label string
	URL   string
}

type pressView struct {
	Outlet    string
	Headline  string
	PullQuote string
	URL       string
	Published string
	BookTitle string
	BookSlug  string
}

func toBookView(b store.CatalogBook) bookView {
	v := bookView{
		Title:       b.Title,
		Subtitle:    b.Subtitle,
		Slug:        b.Slug,
		Description: b.Description,
		Cover:       b.CoverImageURL,
		Publisher:   b.Publisher,
		Published:   longDate(b.PublicationDate),
		ISBN:        b.ISBN,
		PageCount:   b.PageCount,
	}
	if len(b.Tags) > 0 {
		v.TagLine = strings.Join(b.Tags, ", ")
	}
	add := func(label, url string) {
		if strings.TrimSpace(url) == "" {
			return
		}
		v.Buy = append(v.Buy, buyLink{Label: label, URL: url})
	}
	add("Amazon", b.AmazonURL)
	add("Barnes & Noble", b.BarnesNobleURL)
	add("Bookshop.org", b.BookshopURL)
	add("Publisher", b.PublisherURL)
	add("Audiobook", b.AudiobookURL)
	for _, p := range b.Press {
		v.Press = append(v.Press, toPressView(p))
	}
	return v
}

func toPressView(p store.CatalogPress) pressView {
	return pressView{
		Outlet:    p.Outlet,
		Headline:  p.Headline,
		PullQuote: p.PullQuote,
		URL:       p.URL,
		Published: longDate(p.PublishedOn),
		BookTitle: p.BookTitle,
		BookSlug:  p.BookSlug,
	}
}

func toBookViews(books []store.CatalogBook) []bookView {
	out := make([]bookView, 0, len(books))
	for _, b := range books {
		out = append(out, toBookView(b))
	}
	return out
}

// longDate formats an ISO date (YYYY-MM-DD) for display.
// An empty or unparseable value is returned unchanged so a bad row is visible.
func longDate(iso string) string {
	iso = strings.TrimSpace(iso)
	if iso == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return t.Format("January 2, 2006")
}

// splitFeatured picks the first featured book. ListBooks already orders by
// sort_order, so this is the title the old home page listed first.
func splitFeatured(books []store.CatalogBook) (*store.CatalogBook, []store.CatalogBook) {
	var featured *store.CatalogBook
	rest := make([]store.CatalogBook, 0, len(books))
	for i := range books {
		if featured == nil && books[i].IsFeatured {
			b := books[i]
			featured = &b
			continue
		}
		rest = append(rest, books[i])
	}
	return featured, rest
}
