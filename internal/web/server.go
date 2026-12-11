package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/JEub/steveeubankspress/internal/config"
	"github.com/JEub/steveeubankspress/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// contactEmail is the address published in the previous site's README.
// It is not a new contact. The rest of the contact page is a placeholder
// until real copy is provided.
const contactEmail = "jseubanks@comcast.net"

const (
	aboutFallback   = "[About bio — to be provided]"
	contactFallback = "[Contact copy — to be provided]"
)

// Server serves the public site. Templates and static files are compiled
// into the binary with embed, so the droplet only needs the binary and the
// SQLite file.
type Server struct {
	cfg   config.Config
	store *store.Store
	pages map[string]*template.Template
	mux   *http.ServeMux
}

// pageData is the value every template executes with. Page handlers fill
// the fields they use and leave the rest at zero.
type pageData struct {
	Title       string
	Description string
	Canonical   string
	OGType      string
	OGImage     string
	Active      string
	SiteURL     string
	MastDate    string
	MastISO     string
	Year        int

	Featured  *bookView
	Books     []bookView
	Book      *bookView
	Tags      []string
	TagQuery  string
	ActiveTag string
	Mentions  []pressView
	Lead      string
	Rest      string
	Body      string
	Email     string
}

// New parses templates and registers routes. A bad template fails startup
// rather than the first request.
func New(cfg config.Config, st *store.Store) (*Server, error) {
	pages, err := parseTemplates()
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, store: st, pages: pages}
	s.mux = s.routes()
	return s, nil
}

// Handler is the full middleware stack.
func (s *Server) Handler() http.Handler {
	return recoverPanics(logRequests(securityHeaders(s.mux)))
}

func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /books", s.handleBooks)
	mux.HandleFunc("GET /books/{slug}", s.handleBook)
	mux.HandleFunc("GET /press", s.handlePress)
	mux.HandleFunc("GET /about", s.handleAbout)
	mux.HandleFunc("GET /contact", s.handleContact)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /favicon.ico", s.handleFavicon)

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		// embed of "static" is fixed at compile time; a failure here is a bug.
		panic("static embed: " + err.Error())
	}
	fileServer := http.FileServer(http.FS(static))
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheStatic(fileServer)))

	// "/" matches every path the patterns above did not. That is the 404 page.
	mux.HandleFunc("/", s.handleNotFound)
	return mux
}

func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		next.ServeHTTP(w, r)
	})
}

// parseTemplates clones one base set per page. html/template resolves
// {{template "content"}} by name, and a name can be defined only once in a
// set, so each page gets its own set that shares the layout and partials.
func parseTemplates() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"paragraphs": paragraphs,
		"rich":       rich,
	}
	base, err := template.New("layout").Funcs(funcs).ParseFS(
		templateFS,
		"templates/layout.html",
		"templates/partials.html",
	)
	if err != nil {
		return nil, fmt.Errorf("parse layout: %w", err)
	}

	names := []string{"home", "books", "book", "press", "about", "contact", "notfound"}
	pages := make(map[string]*template.Template, len(names))
	for _, name := range names {
		clone, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if _, err := clone.ParseFS(templateFS, "templates/"+name+".html"); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		pages[name] = clone
	}
	return pages, nil
}

func (s *Server) render(w http.ResponseWriter, name string, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t, ok := s.pages[name]
	if !ok {
		slog.Error("missing template", "name", name)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		// The status line may already be written. Log it; don't write a second body.
		slog.Error("render", "template", name, "err", err)
	}
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("handler", "method", r.Method, "path", r.URL.Path, "err", err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

func (s *Server) canonical(path string) string {
	return s.cfg.SiteURL + path
}

func (s *Server) absolute(path string) string {
	if path == "" {
		return ""
	}
	if len(path) >= 4 && path[:4] == "http" {
		return path
	}
	return s.cfg.SiteURL + path
}

// base fills the fields every page shares: title suffix, canonical URL,
// masthead date, and a default social image.
func (s *Server) base(title, description, path, active string) pageData {
	now := time.Now()
	fullTitle := title
	if title == "" {
		fullTitle = "Steve Eubanks · New York Times Bestselling Author"
	} else {
		fullTitle = title + " · Steve Eubanks"
	}
	return pageData{
		Title:       fullTitle,
		Description: description,
		Canonical:   s.canonical(path),
		OGType:      "website",
		OGImage:     s.absolute("/static/img/steve-eubanks.jpg"),
		Active:      active,
		SiteURL:     s.cfg.SiteURL,
		MastDate:    now.Format("Monday, January 2, 2006"),
		MastISO:     now.Format("2006-01-02"),
		Year:        now.Year(),
	}
}
