package web

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/JEub/steveeubankspress/internal/store"
)

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	books, err := s.store.ListBooks(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	featured, rest := splitFeatured(books)
	about, err := s.pageBody(r, "about", aboutFallback)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	data := s.base("", "Official site of Steve Eubanks, New York Times bestselling author and award-winning journalist.", "/", "home")
	if featured != nil {
		view := toBookView(*featured)
		data.Featured = &view
		if view.Cover != "" {
			data.OGImage = s.absolute(view.Cover)
		}
	}
	data.Books = toBookViews(rest)
	data.Lead = firstParagraph(about)
	s.render(w, "home", data)
}

func (s *Server) handleBooks(w http.ResponseWriter, r *http.Request) {
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	featuredOnly := r.URL.Query().Get("featured") == "1"

	var (
		books []store.CatalogBook
		err   error
	)
	if tag == "" {
		books, err = s.store.ListBooks(r.Context())
	} else {
		books, err = s.store.ListBooksByTag(r.Context(), tag)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if featuredOnly || query != "" {
		books = filterBooks(books, featuredOnly, query)
	}
	tags, err := s.store.ListTags(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}

	data := s.base("Books", "Books by Steve Eubanks.", "/books", "books")
	data.Books = toBookViews(books)
	data.Tags = tags
	data.TagQuery = tag
	data.SearchQuery = query
	data.FeaturedOnly = featuredOnly
	for _, name := range tags {
		if strings.EqualFold(name, tag) {
			data.ActiveTag = name
			break
		}
	}
	qParams := url.Values{}
	if tag != "" {
		qParams.Set("tag", tag)
	}
	if featuredOnly {
		qParams.Set("featured", "1")
	}
	if query != "" {
		qParams.Set("q", query)
	}
	if len(qParams) > 0 {
		data.Canonical = s.canonical("/books?" + qParams.Encode())
	}
	s.render(w, "books", data)
}

func filterBooks(books []store.CatalogBook, featuredOnly bool, query string) []store.CatalogBook {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]store.CatalogBook, 0, len(books))
	for _, b := range books {
		if featuredOnly && !b.IsFeatured {
			continue
		}
		if q != "" && !bookMatchesQuery(b, q) {
			continue
		}
		out = append(out, b)
	}
	return out
}

func bookMatchesQuery(b store.CatalogBook, q string) bool {
	if strings.Contains(strings.ToLower(b.Title), q) ||
		strings.Contains(strings.ToLower(b.Subtitle), q) ||
		strings.Contains(strings.ToLower(b.Description), q) ||
		strings.Contains(strings.ToLower(b.Publisher), q) {
		return true
	}
	for _, t := range b.Tags {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	return false
}

func (s *Server) handleBook(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	book, err := s.store.GetBook(r.Context(), slug)
	if errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	view := toBookView(book)
	desc := truncate(plain(book.Description), 160)
	if desc == "" {
		desc = book.Title + " by Steve Eubanks."
	}
	data := s.base(book.Title, desc, "/books/"+url.PathEscape(book.Slug), "books")
	data.OGType = "book"
	if view.Cover != "" {
		data.OGImage = s.absolute(view.Cover)
	}
	data.Book = &view
	s.render(w, "book", data)
}

func (s *Server) handlePress(w http.ResponseWriter, r *http.Request) {
	mentions, err := s.store.ListPress(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.base("Press", "Press mentions for Steve Eubanks and his books.", "/press", "press")
	for _, m := range mentions {
		data.Mentions = append(data.Mentions, toPressView(m))
	}
	s.render(w, "press", data)
}

func (s *Server) handleAbout(w http.ResponseWriter, r *http.Request) {
	body, err := s.pageBody(r, "about", aboutFallback)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	desc := truncate(plain(body), 160)
	if desc == "" || strings.HasPrefix(desc, "[") {
		desc = "Steve Eubanks, New York Times bestselling author and award-winning journalist."
	}
	data := s.base("About", desc, "/about", "about")
	data.Body = body
	s.render(w, "about", data)
}

func (s *Server) handleContact(w http.ResponseWriter, r *http.Request) {
	body, err := s.pageBody(r, "contact", contactFallback)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.base("Contact", "Contact Steve Eubanks.", "/contact", "contact")
	data.Lead = firstParagraph(body)
	data.Rest = restParagraphs(body)
	data.Email = contactEmail
	s.render(w, "contact", data)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	data := s.base("Page not found", "That page is not on this site.", r.URL.Path, "")
	w.WriteHeader(http.StatusNotFound)
	s.render(w, "notfound", data)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		http.Error(w, "db unavailable\n", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	body := "User-agent: *\nAllow: /\n\nSitemap: " + s.canonical("/sitemap.xml") + "\n"
	_, _ = w.Write([]byte(body))
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	books, err := s.store.ListBooks(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	paths := []string{"/", "/books", "/about", "/press", "/contact"}
	for _, b := range books {
		paths = append(paths, "/books/"+url.PathEscape(b.Slug))
	}

	type urlEntry struct {
		Loc string `xml:"loc"`
	}
	type urlset struct {
		XMLName xml.Name   `xml:"urlset"`
		Xmlns   string     `xml:"xmlns,attr"`
		URLs    []urlEntry `xml:"url"`
	}
	set := urlset{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range paths {
		set.URLs = append(set.URLs, urlEntry{Loc: s.canonical(p)})
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if _, err := w.Write([]byte(xml.Header)); err != nil {
		return
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(set); err != nil {
		slog.Error("sitemap", "err", err, "path", r.URL.Path)
	}
}

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	b, err := staticFS.ReadFile("static/img/favicon.svg")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(b)
}

// pageBody reads an editable page. A missing row is the placeholder, not an error.
func (s *Server) pageBody(r *http.Request, slug, fallback string) (string, error) {
	page, err := s.store.GetPage(r.Context(), slug)
	if errors.Is(err, store.ErrNotFound) {
		return fallback, nil
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(page.Body) == "" {
		return fallback, nil
	}
	return page.Body, nil
}
