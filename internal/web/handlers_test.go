package web

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JEub/steveeubankspress/internal/config"
	"github.com/JEub/steveeubankspress/internal/store"
)

func newServer(t *testing.T, seed bool) (*httptest.Server, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "site.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if seed {
		if err := st.Seed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	site, err := New(config.Config{SiteURL: "https://jseubanks.com"}, st)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(site.Handler())
	t.Cleanup(ts.Close)
	return ts, st
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

func assertSEO(t *testing.T, body, title, canonical string) {
	t.Helper()
	checks := []string{
		"<title>" + title + "</title>",
		`<meta name="description" content="`,
		`<meta property="og:title" content="` + title + `">`,
		`<meta property="og:description" content="`,
		`<link rel="canonical" href="` + canonical + `">`,
		`<meta property="og:url" content="` + canonical + `">`,
	}
	for _, want := range checks {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %s", want)
		}
	}
}

func TestPublicPages(t *testing.T) {
	ts, st := newServer(t, true)
	ctx := context.Background()

	status, body := get(t, ts.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("home status %d", status)
	}
	assertSEO(t, body, "Steve Eubanks · New York Times Bestselling Author", "https://jseubanks.com/")
	if !strings.Contains(body, "All American") || !strings.Contains(body, "Going Down to the River") {
		t.Fatal("home missing seeded books")
	}
	if !strings.Contains(body, "New York Times bestselling author") {
		t.Fatal("home missing published bio line")
	}
	for _, invented := range []string{"Sports Emmy", "National Magazine Award", "lives in the American South"} {
		if strings.Contains(body, invented) {
			t.Fatalf("home contains invented copy %q", invented)
		}
	}
	if !strings.Contains(body, `aria-label="Primary"`) || !strings.Contains(body, ">Facebook<") || !strings.Contains(body, ">Twitter<") {
		t.Fatal("home missing labeled navigation or social links")
	}

	status, body = get(t, ts.URL+"/books")
	if status != http.StatusOK {
		t.Fatalf("books status %d", status)
	}
	assertSEO(t, body, "Books · Steve Eubanks", "https://jseubanks.com/books")
	for _, title := range []string{"All American", "King of the Cowboys", "Mr. Hogan, the Man I Knew", "Ride of Your Life"} {
		if !strings.Contains(body, title) {
			t.Fatalf("books page missing %s", title)
		}
	}

	status, body = get(t, ts.URL+"/books/all-american")
	if status != http.StatusOK {
		t.Fatalf("detail status %d", status)
	}
	assertSEO(t, body, "All American · Steve Eubanks", "https://jseubanks.com/books/all-american")
	if !strings.Contains(body, "Army-Navy") || !strings.Contains(body, "https://www.amazon.com/All-American-Young-Army-Navy-Fought/dp/0062202812") {
		t.Fatal("detail missing description or amazon link")
	}
	if !strings.Contains(body, "Amazon") {
		t.Fatal("amazon link is not labeled")
	}
	if !strings.Contains(body, `property="og:image" content="https://jseubanks.com/static/covers/all-american.jpg"`) {
		t.Fatal("detail missing cover open graph image")
	}

	status, body = get(t, ts.URL+"/books/not-a-book")
	if status != http.StatusNotFound {
		t.Fatalf("missing book status %d, want 404", status)
	}
	if !strings.Contains(body, "Page <em>misplaced</em>") {
		t.Fatal("missing book did not render the 404 page")
	}

	status, body = get(t, ts.URL+"/press")
	if status != http.StatusOK || !strings.Contains(body, "No press mentions are on file yet.") {
		t.Fatalf("press status %d body missing empty state", status)
	}
	assertSEO(t, body, "Press · Steve Eubanks", "https://jseubanks.com/press")

	books, err := st.ListBooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var allAmericanID int64
	for _, b := range books {
		if b.Slug == "all-american" {
			allAmericanID = b.ID
		}
	}
	if err := st.AddPressMention(ctx, store.NewPress{
		Outlet:      "Example Review",
		Headline:    "Test headline only",
		PullQuote:   "A pull quote written for the test.",
		URL:         "https://example.com/review",
		PublishedOn: "2020-01-02",
		BookID:      allAmericanID,
	}); err != nil {
		t.Fatal(err)
	}
	status, body = get(t, ts.URL+"/press")
	if status != http.StatusOK || !strings.Contains(body, "A pull quote written for the test.") || !strings.Contains(body, "/books/all-american") {
		t.Fatal("press page did not show the linked mention")
	}
	_, body = get(t, ts.URL+"/books/all-american")
	if !strings.Contains(body, "A pull quote written for the test.") {
		t.Fatal("book page did not show its press mention")
	}

	if err := st.SetBookTag(ctx, allAmericanID, "Golf"); err != nil {
		t.Fatal(err)
	}
	status, body = get(t, ts.URL+"/books?tag=golf")
	if status != http.StatusOK {
		t.Fatalf("tag status %d", status)
	}
	if !strings.Contains(body, "All American") || strings.Contains(body, "Ride of Your Life") {
		t.Fatal("tag filter did not limit the catalog")
	}
	assertSEO(t, body, "Books · Steve Eubanks", "https://jseubanks.com/books?tag=golf")

	status, body = get(t, ts.URL+"/books?tag=%3Cscript%3Ealert(1)%3C/script%3E")
	if status != http.StatusOK {
		t.Fatalf("xss tag status %d", status)
	}
	if strings.Contains(body, "<script>alert") {
		t.Fatal("tag query was not escaped")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Fatal("escaped tag query not rendered")
	}

	status, body = get(t, ts.URL+"/about")
	if status != http.StatusOK {
		t.Fatalf("about status %d", status)
	}
	assertSEO(t, body, "About · Steve Eubanks", "https://jseubanks.com/about")
	if !strings.Contains(body, "Joint Forces Reserve Orientation Course") || !strings.Contains(body, "[About bio — to be provided]") {
		t.Fatal("about page missing published bio or placeholder")
	}

	status, body = get(t, ts.URL+"/contact")
	if status != http.StatusOK {
		t.Fatalf("contact status %d", status)
	}
	assertSEO(t, body, "Contact · Steve Eubanks", "https://jseubanks.com/contact")
	if !strings.Contains(body, "[Contact copy — to be provided]") || !strings.Contains(body, "mailto:jseubanks@comcast.net") {
		t.Fatal("contact page missing placeholder or published email")
	}
	if !strings.Contains(body, `for="`) && !strings.Contains(body, "<label>") {
		t.Fatal("contact form inputs are not labeled")
	}

	status, body = get(t, ts.URL+"/does-not-exist")
	if status != http.StatusNotFound {
		t.Fatalf("404 status %d", status)
	}
	assertSEO(t, body, "Page not found · Steve Eubanks", "https://jseubanks.com/does-not-exist")
	if !strings.Contains(body, "Page <em>misplaced</em>") {
		t.Fatal("404 body")
	}

	status, body = get(t, ts.URL+"/healthz")
	if status != http.StatusOK || strings.TrimSpace(body) != "ok" {
		t.Fatalf("healthz %d %q", status, body)
	}

	status, body = get(t, ts.URL+"/robots.txt")
	if status != http.StatusOK || !strings.Contains(body, "Sitemap: https://jseubanks.com/sitemap.xml") {
		t.Fatalf("robots %d %q", status, body)
	}

	status, body = get(t, ts.URL+"/sitemap.xml")
	if status != http.StatusOK {
		t.Fatalf("sitemap %d", status)
	}
	for _, loc := range []string{
		"https://jseubanks.com/",
		"https://jseubanks.com/books",
		"https://jseubanks.com/books/all-american",
		"https://jseubanks.com/about",
		"https://jseubanks.com/press",
		"https://jseubanks.com/contact",
	} {
		if !strings.Contains(body, "<loc>"+loc+"</loc>") {
			t.Errorf("sitemap missing %s", loc)
		}
	}
	if strings.Contains(body, "healthz") {
		t.Fatal("sitemap includes healthz")
	}

	status, _ = get(t, ts.URL+"/static/covers/all-american.jpg")
	if status != http.StatusOK {
		t.Fatalf("cover status %d", status)
	}
}

func TestEmptyHome(t *testing.T) {
	ts, _ := newServer(t, false)
	status, body := get(t, ts.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	if !strings.Contains(body, "No featured title yet.") || !strings.Contains(body, "No books have been published here yet.") {
		t.Fatal("empty home missing empty states")
	}
	if !strings.Contains(body, "[About bio — to be provided]") {
		t.Fatal("empty home should show the about placeholder")
	}
}

func TestRichTextEscapesScripts(t *testing.T) {
	got := string(rich(`Hello <em>there</em> <script>alert(1)</script>`))
	if !strings.Contains(got, "<em>there</em>") {
		t.Fatalf("em tag stripped: %s", got)
	}
	if strings.Contains(got, "<script>") {
		t.Fatalf("script tag survived: %s", got)
	}
}

func TestBooksSearchAndFeaturedFilter(t *testing.T) {
	ts, _ := newServer(t, true)

	// Featured filter shows All American (featured) and hides The Pro (non-featured).
	status, body := get(t, ts.URL+"/books?featured=1")
	if status != http.StatusOK {
		t.Fatalf("featured filter status %d", status)
	}
	if !strings.Contains(body, "All American") || strings.Contains(body, "The Pro") {
		t.Fatal("featured filter did not narrow catalog")
	}

	// Search query matches title/description case-insensitively.
	status, body = get(t, ts.URL+"/books?q=augusta")
	if status != http.StatusOK {
		t.Fatalf("search status %d", status)
	}
	if !strings.Contains(body, "Augusta") || strings.Contains(body, "All American") {
		t.Fatal("search query did not filter books")
	}

	// Book detail has the clickable Back to all books link.
	status, body = get(t, ts.URL+"/books/all-american")
	if status != http.StatusOK {
		t.Fatalf("book detail status %d", status)
	}
	if !strings.Contains(body, `<a class="bd__back" href="/books">`) {
		t.Fatal("book detail missing bd__back link")
	}
}
