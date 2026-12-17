package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "site.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMigrationMatchesSchema(t *testing.T) {
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no migration files found")
	}
	const upMark = "-- +goose Up\n"
	const downMark = "\n-- +goose Down\n"
	var ups []string
	for _, f := range files {
		mig, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(mig)
		start := strings.Index(text, upMark)
		end := strings.Index(text, downMark)
		if start < 0 || end < 0 || end < start {
			t.Fatalf("%s is missing goose Up/Down markers", f)
		}
		ups = append(ups, strings.TrimSpace(text[start+len(upMark):end]))
	}
	combined := strings.Join(ups, "\n\n")
	if combined != strings.TrimSpace(string(schema)) {
		t.Fatal("migrations Up sections drifted from schema.sql")
	}
}

func TestSQLitePragmasAndForeignKeys(t *testing.T) {
	s := testStore(t)
	var mode string
	if err := s.db.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(mode, "wal") {
		t.Fatalf("journal_mode = %s, want wal", mode)
	}
	var fk int
	if err := s.db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys = %d, want 1", fk)
	}
	if _, err := s.db.Exec(`INSERT INTO book_tags (book_id, tag_id) VALUES (99999, 99999)`); err == nil {
		t.Fatal("expected a foreign key error")
	}
}

func TestSplitSQLKeepsSemicolonsInsideStrings(t *testing.T) {
	script := `
-- comment that should be dropped
INSERT INTO books (description) VALUES ('Augusta''s history; still one statement');
INSERT INTO pages (slug, title, body) VALUES ('about', 'About', 'line');
`
	stmts := splitSQL(script)
	if len(stmts) != 2 {
		t.Fatalf("got %d statements: %#v", len(stmts), stmts)
	}
	if !strings.Contains(stmts[0], "Augusta''s history; still one statement") {
		t.Fatalf("first statement was split or unescaped: %s", stmts[0])
	}
	if strings.Contains(stmts[0], "-- comment") {
		t.Fatalf("leading comment leaked into the statement: %s", stmts[0])
	}
}

func TestSeedIsIdempotentAndUsesPublishedCopy(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if err := s.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Seed(ctx); err != nil {
		t.Fatal(err)
	}

	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM books`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 11 {
		t.Fatalf("book count = %d, want 11", n)
	}

	books, err := s.ListBooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 11 {
		t.Fatalf("published books = %d", len(books))
	}
	if books[0].Slug != "all-american" || !books[0].IsFeatured {
		t.Fatalf("first book = %+v, want featured all-american", books[0])
	}
	if books[0].Publisher != "" || books[0].ISBN != "" || books[0].PublicationDate != "" {
		t.Fatalf("seed invented publishing facts: %+v", books[0])
	}
	if !strings.Contains(books[0].AmazonURL, "/dp/0062202812") {
		t.Fatalf("amazon url = %s", books[0].AmazonURL)
	}
	if !strings.Contains(books[0].Description, "Army-Navy") {
		t.Fatal("all american description missing published text")
	}
	if books[0].CoverImageURL != "/static/covers/all-american.jpg" {
		t.Fatalf("cover = %s", books[0].CoverImageURL)
	}

	tags, err := s.ListTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Fatalf("seed should not invent tags, got %v", tags)
	}

	about, err := s.GetPage(ctx, "about")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(about.Body, "New York Times bestselling author") {
		t.Fatal("about page lost the published bio")
	}
	if !strings.Contains(about.Body, "[About bio — to be provided]") {
		t.Fatal("about page missing placeholder")
	}
	contact, err := s.GetPage(ctx, "contact")
	if err != nil {
		t.Fatal(err)
	}
	if contact.Body != "[Contact copy — to be provided]" {
		t.Fatalf("contact body = %q", contact.Body)
	}

	// A later edit survives a second seed.
	if _, err := s.db.Exec(`UPDATE books SET title = 'Edited Title' WHERE slug = 'all-american'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	edited, err := s.GetBook(ctx, "all-american")
	if err != nil {
		t.Fatal(err)
	}
	if edited.Title != "Edited Title" {
		t.Fatalf("seed overwrote an edit: %q", edited.Title)
	}
}

func TestUnpublishedBooksStayHidden(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	draft := "A draft that is not on the public site"
	_, err := s.q.CreateBook(ctx, CreateBookParams{
		Title:       draft,
		Slug:        "hidden-draft",
		IsFeatured:  true,
		IsPublished: false,
		SortOrder:   0,
	})
	if err != nil {
		t.Fatal(err)
	}
	books, err := s.ListBooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 0 {
		t.Fatalf("unpublished book leaked into the list: %+v", books)
	}
	if _, err := s.GetBook(ctx, "hidden-draft"); err != ErrNotFound {
		t.Fatalf("GetBook err = %v, want ErrNotFound", err)
	}
}

func TestTagFilterAndPressMentions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	desc := "A description used only by this test."
	cover := "/static/covers/test.jpg"
	amazon := "https://www.amazon.com/dp/TEST"
	book, err := s.q.CreateBook(ctx, CreateBookParams{
		Title:         "Test Title",
		Slug:          "test-title",
		Description:   &desc,
		CoverImageUrl: &cover,
		AmazonUrl:     &amazon,
		IsFeatured:    true,
		IsPublished:   true,
		SortOrder:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	otherDesc := "Other"
	if _, err := s.q.CreateBook(ctx, CreateBookParams{
		Title:       "Other Title",
		Slug:        "other-title",
		Description: &otherDesc,
		IsPublished: true,
		SortOrder:   2,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetBookTag(ctx, book.ID, "Golf"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetBookTag(ctx, book.ID, "Golf"); err != nil {
		t.Fatal(err)
	}

	tagged, err := s.ListBooksByTag(ctx, "golf")
	if err != nil {
		t.Fatal(err)
	}
	if len(tagged) != 1 || tagged[0].Slug != "test-title" {
		t.Fatalf("tag filter = %+v", tagged)
	}
	if len(tagged[0].Tags) != 1 || tagged[0].Tags[0] != "Golf" {
		t.Fatalf("tags = %v", tagged[0].Tags)
	}
	names, err := s.ListTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "Golf" {
		t.Fatalf("tag names = %v", names)
	}

	if err := s.AddPressMention(ctx, NewPress{
		Outlet:      "Example Review",
		Headline:    "Test headline",
		PullQuote:   "A pull quote written for the test.",
		URL:         "https://example.com/review",
		PublishedOn: "2020-01-02",
		BookID:      book.ID,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetBook(ctx, "test-title")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Press) != 1 || got.Press[0].PullQuote != "A pull quote written for the test." {
		t.Fatalf("press on book = %+v", got.Press)
	}
	if got.Press[0].BookSlug != "test-title" {
		t.Fatalf("press book slug = %s", got.Press[0].BookSlug)
	}
	all, err := s.ListPress(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].BookTitle != "Test Title" {
		t.Fatalf("press list = %+v", all)
	}
}

func TestMissingPage(t *testing.T) {
	s := testStore(t)
	_, err := s.GetPage(context.Background(), "missing")
	if err != ErrNotFound {
		t.Fatalf("err = %v", err)
	}
}
