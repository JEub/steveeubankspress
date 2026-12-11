package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// CatalogBook is a published book with its tags and, on the detail read,
// its press mentions. Empty strings stand in for NULL so templates do not
// have to check pointers.
type CatalogBook struct {
	ID              int64
	Title           string
	Subtitle        string
	Slug            string
	Description     string
	CoverImageURL   string
	Publisher       string
	PublicationDate string
	ISBN            string
	PageCount       int64
	AmazonURL       string
	BarnesNobleURL  string
	BookshopURL     string
	PublisherURL    string
	AudiobookURL    string
	IsFeatured      bool
	SortOrder       int64
	Tags            []string
	Press           []CatalogPress
}

// CatalogPress is one press mention. BookTitle and BookSlug are set when
// the mention was loaded from the site-wide list and the row is linked.
type CatalogPress struct {
	ID          int64
	Outlet      string
	Headline    string
	PullQuote   string
	URL         string
	PublishedOn string
	BookTitle   string
	BookSlug    string
}

// ListBooks returns every published book, featured titles first by sort_order.
func (s *Store) ListBooks(ctx context.Context) ([]CatalogBook, error) {
	rows, err := s.q.ListPublishedBooks(ctx)
	if err != nil {
		return nil, err
	}
	return s.withTags(ctx, rows)
}

// ListBooksByTag returns published books that carry this tag.
// Matching ignores case, so ?tag=golf and ?tag=Golf hit the same rows.
func (s *Store) ListBooksByTag(ctx context.Context, tag string) ([]CatalogBook, error) {
	rows, err := s.q.ListPublishedBooksByTag(ctx, tag)
	if err != nil {
		return nil, err
	}
	return s.withTags(ctx, rows)
}

// ListTags returns the tag names that are actually attached to a published book.
func (s *Store) ListTags(ctx context.Context) ([]string, error) {
	rows, err := s.q.ListPublishedTags(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	return names, nil
}

// GetBook returns one published book, including its press mentions.
func (s *Store) GetBook(ctx context.Context, slug string) (CatalogBook, error) {
	row, err := s.q.GetPublishedBookBySlug(ctx, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return CatalogBook{}, ErrNotFound
	}
	if err != nil {
		return CatalogBook{}, err
	}
	book := catalogBook(row)
	if err := s.attachTags(ctx, &book); err != nil {
		return CatalogBook{}, err
	}
	mentions, err := s.q.ListPressForBook(ctx, &book.ID)
	if err != nil {
		return CatalogBook{}, err
	}
	for _, m := range mentions {
		item := catalogPress(m)
		item.BookTitle = book.Title
		item.BookSlug = book.Slug
		book.Press = append(book.Press, item)
	}
	return book, nil
}

// ListPress returns every mention, newest published_on first.
func (s *Store) ListPress(ctx context.Context) ([]CatalogPress, error) {
	rows, err := s.q.ListPressMentions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]CatalogPress, 0, len(rows))
	for _, row := range rows {
		out = append(out, CatalogPress{
			ID:          row.ID,
			Outlet:      row.Outlet,
			Headline:    row.Headline,
			PullQuote:   deref(row.PullQuote),
			URL:         deref(row.Url),
			PublishedOn: deref(row.PublishedOn),
			BookTitle:   deref(row.BookTitle),
			BookSlug:    deref(row.BookSlug),
		})
	}
	return out, nil
}

// GetPage returns About or Contact copy. ErrNotFound means the row was
// never seeded; the handler then shows the placeholder text.
func (s *Store) GetPage(ctx context.Context, slug string) (Page, error) {
	page, err := s.q.GetPage(ctx, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return Page{}, ErrNotFound
	}
	if err != nil {
		return Page{}, err
	}
	return page, nil
}

// SetBookTag creates the tag if needed and attaches it to the book.
// The public site only reads tags. This exists for tests and the future admin UI.
func (s *Store) SetBookTag(ctx context.Context, bookID int64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("empty tag name")
	}
	tag, err := s.q.GetTagByName(ctx, name)
	if errors.Is(err, sql.ErrNoRows) {
		tag, err = s.q.CreateTag(ctx, name)
	}
	if err != nil {
		return err
	}
	return s.q.AttachBookTag(ctx, AttachBookTagParams{BookID: bookID, TagID: tag.ID})
}

// NewPress is the input for AddPressMention.
type NewPress struct {
	Outlet      string
	Headline    string
	PullQuote   string
	URL         string
	PublishedOn string
	BookID      int64
}

// AddPressMention inserts one mention. BookID 0 stores a mention with no book.
// Like SetBookTag, this is for tests and the future admin UI, not a public route.
func (s *Store) AddPressMention(ctx context.Context, in NewPress) error {
	var bookID *int64
	if in.BookID != 0 {
		id := in.BookID
		bookID = &id
	}
	_, err := s.q.CreatePressMention(ctx, CreatePressMentionParams{
		Outlet:      in.Outlet,
		Headline:    in.Headline,
		PullQuote:   strPtr(in.PullQuote),
		Url:         strPtr(in.URL),
		PublishedOn: strPtr(in.PublishedOn),
		BookID:      bookID,
	})
	if err != nil {
		return fmt.Errorf("insert press mention: %w", err)
	}
	return nil
}

func (s *Store) withTags(ctx context.Context, rows []Book) ([]CatalogBook, error) {
	out := make([]CatalogBook, 0, len(rows))
	for _, row := range rows {
		book := catalogBook(row)
		if err := s.attachTags(ctx, &book); err != nil {
			return nil, err
		}
		out = append(out, book)
	}
	return out, nil
}

// attachTags runs one query per book. The catalog is a handful of titles,
// so the extra queries are easier to read than a hand-joined scan.
func (s *Store) attachTags(ctx context.Context, book *CatalogBook) error {
	tags, err := s.q.ListTagsForBook(ctx, book.ID)
	if err != nil {
		return err
	}
	book.Tags = make([]string, 0, len(tags))
	for _, tag := range tags {
		book.Tags = append(book.Tags, tag.Name)
	}
	return nil
}

func catalogBook(b Book) CatalogBook {
	var pages int64
	if b.PageCount != nil {
		pages = *b.PageCount
	}
	return CatalogBook{
		ID:              b.ID,
		Title:           b.Title,
		Subtitle:        deref(b.Subtitle),
		Slug:            b.Slug,
		Description:     deref(b.Description),
		CoverImageURL:   deref(b.CoverImageUrl),
		Publisher:       deref(b.Publisher),
		PublicationDate: deref(b.PublicationDate),
		ISBN:            deref(b.Isbn),
		PageCount:       pages,
		AmazonURL:       deref(b.AmazonUrl),
		BarnesNobleURL:  deref(b.BarnesNobleUrl),
		BookshopURL:     deref(b.BookshopUrl),
		PublisherURL:    deref(b.PublisherUrl),
		AudiobookURL:    deref(b.AudiobookUrl),
		IsFeatured:      b.IsFeatured,
		SortOrder:       b.SortOrder,
	}
}

func catalogPress(m PressMention) CatalogPress {
	return CatalogPress{
		ID:          m.ID,
		Outlet:      m.Outlet,
		Headline:    m.Headline,
		PullQuote:   deref(m.PullQuote),
		URL:         deref(m.Url),
		PublishedOn: deref(m.PublishedOn),
	}
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
