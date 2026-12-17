package web

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

var csrfRE = regexp.MustCompile(`name="csrf_token"\s+value="([^"]+)"`)

func extractCSRF(t *testing.T, body string) string {
	t.Helper()
	m := csrfRE.FindStringSubmatch(body)
	if len(m) < 2 {
		t.Fatalf("missing csrf_token in HTML")
	}
	return m[1]
}

func noRedirectClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func TestAdminRoutesRequireAuth(t *testing.T) {
	ts, _ := newServer(t, true)
	client := noRedirectClient()

	getPaths := []string{
		"/admin",
		"/admin/",
		"/admin/books",
		"/admin/books/new",
		"/admin/books/1",
		"/admin/press",
		"/admin/press/new",
		"/admin/press/1",
		"/admin/pages",
		"/admin/pages/about",
		"/admin/tags",
		"/admin/users",
		"/admin/users/new",
		"/admin/unknown-route",
	}
	for _, p := range getPaths {
		res, err := client.Get(ts.URL + p)
		if err != nil {
			t.Fatalf("GET %s: %v", p, err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("GET %s status = %d, want 303 redirect to login", p, res.StatusCode)
		}
		loc := res.Header.Get("Location")
		if !strings.HasPrefix(loc, "/admin/login") {
			t.Fatalf("GET %s redirected to %q, want /admin/login", p, loc)
		}
	}

	postPaths := []string{
		"/admin/logout",
		"/admin/books/new",
		"/admin/books/1",
		"/admin/books/1/delete",
		"/admin/press/new",
		"/admin/press/1",
		"/admin/press/1/delete",
		"/admin/pages/about",
		"/admin/tags/1/delete",
		"/admin/users/new",
		"/admin/users/1/toggle-active",
	}
	for _, p := range postPaths {
		res, err := client.PostForm(ts.URL+p, url.Values{"title": {"x"}})
		if err != nil {
			t.Fatalf("POST %s: %v", p, err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("POST %s status = %d, want 401", p, res.StatusCode)
		}
	}
}

func TestAdminLoginCSRFAndCRUD(t *testing.T) {
	ts, st := newServer(t, true)
	ctx := context.Background()

	if _, err := st.UpsertAdmin(ctx, "steve@example.com", "Steve Eubanks", "correct-horse-battery"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateUser(ctx, "editor@example.com", "Editor", "editor-pass-123", false); err != nil {
		t.Fatal(err)
	}

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	// Bad login returns 401.
	res, err := client.PostForm(ts.URL+"/admin/login", url.Values{
		"email":    {"steve@example.com"},
		"password": {"wrong-password"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad login status = %d, want 401", res.StatusCode)
	}

	// Valid login lands on dashboard.
	res, err = client.PostForm(ts.URL+"/admin/login", url.Values{
		"email":    {"steve@example.com"},
		"password": {"correct-horse-battery"},
	})
	if err != nil {
		t.Fatal(err)
	}
	bodyBytes, _ := io.ReadAll(res.Body)
	res.Body.Close()
	body := string(bodyBytes)
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Dashboard") {
		t.Fatalf("login failed: status=%d", res.StatusCode)
	}
	csrf := extractCSRF(t, body)

	// POST without CSRF token must be rejected with 403.
	res, err = client.PostForm(ts.URL+"/admin/pages/about", url.Values{
		"title": {"About"},
		"body":  {"Hacked"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("POST without CSRF status = %d, want 403", res.StatusCode)
	}

	// POST with valid CSRF token updates About page, visible on public /about.
	res, err = client.PostForm(ts.URL+"/admin/pages/about", url.Values{
		"csrf_token": {csrf},
		"title":      {"About"},
		"body":       {"Freshly updated author biography."},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update about status = %d", res.StatusCode)
	}
	_, pubAbout := get(t, ts.URL+"/about")
	if !strings.Contains(pubAbout, "Freshly updated author biography.") {
		t.Fatal("public /about did not reflect admin edit")
	}

	// Create a new book via admin.
	res, err = client.PostForm(ts.URL+"/admin/books/new", url.Values{
		"csrf_token":   {csrf},
		"title":        {"New Golf Classic"},
		"slug":         {"new-golf-classic"},
		"description":  {"A new story."},
		"is_published": {"on"},
		"tags":         {"Golf, Masters"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("create book status = %d", res.StatusCode)
	}
	status, pubBook := get(t, ts.URL+"/books/new-golf-classic")
	if status != http.StatusOK || !strings.Contains(pubBook, "New Golf Classic") {
		t.Fatalf("created book not live: status=%d", status)
	}

	// Logout invalidates the session.
	res, err = client.PostForm(ts.URL+"/admin/logout", url.Values{"csrf_token": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	noRedir := noRedirectClient()
	noRedir.Jar = jar
	res, err = noRedir.Get(ts.URL + "/admin")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected 303 after logout, got %d", res.StatusCode)
	}

	// Non-superuser editor cannot access /admin/users.
	editorJar, _ := cookiejar.New(nil)
	editorClient := &http.Client{Jar: editorJar}
	res, err = editorClient.PostForm(ts.URL+"/admin/login", url.Values{
		"email":    {"editor@example.com"},
		"password": {"editor-pass-123"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	res, err = editorClient.Get(ts.URL + "/admin/users")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("editor accessing /admin/users status = %d, want 403", res.StatusCode)
	}
}
