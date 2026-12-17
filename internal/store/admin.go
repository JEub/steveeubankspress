package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// AdminBook is a book row for the admin portal, including unpublished drafts.
type AdminBook struct {
	CatalogBook
	IsPublished bool
	CreatedAt   string
	UpdatedAt   string
}

// BookInput holds the editable fields for creating or updating a book.
type BookInput struct {
	Title           string
	Subtitle        string
	Slug            string
	Description     string
	CoverImageURL   string
	Publisher       string
	PublicationDate string
	ISBN            string
	PageCount       *int64
	AmazonURL       string
	BarnesNobleURL  string
	BookshopURL     string
	PublisherURL    string
	AudiobookURL    string
	IsFeatured      bool
	IsPublished     bool
	SortOrder       int64
	Tags            []string
}

// TagSummary is a tag with the number of books attached to it.
type TagSummary struct {
	ID        int64
	Name      string
	BookCount int64
}

// AdminStats holds counts for the admin dashboard.
type AdminStats struct {
	TotalBooks     int64
	PublishedBooks int64
	DraftBooks     int64
	TotalPress     int64
	TotalTags      int64
	TotalPages     int64
}

// GetAdminStats returns summary counts for the admin dashboard.
func (s *Store) GetAdminStats(ctx context.Context) (AdminStats, error) {
	var st AdminStats
	err := s.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM books),
			(SELECT COUNT(*) FROM books WHERE is_published = 1),
			(SELECT COUNT(*) FROM books WHERE is_published = 0),
			(SELECT COUNT(*) FROM press_mentions),
			(SELECT COUNT(*) FROM tags),
			(SELECT COUNT(*) FROM pages)
	`).Scan(&st.TotalBooks, &st.PublishedBooks, &st.DraftBooks, &st.TotalPress, &st.TotalTags, &st.TotalPages)
	return st, err
}

// ListAllBooks returns every book (published and draft) ordered by sort_order, title.
func (s *Store) ListAllBooks(ctx context.Context) ([]AdminBook, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, title, subtitle, slug, description, cover_image_url,
			publisher, publication_date, isbn, page_count,
			amazon_url, barnes_noble_url, bookshop_url, publisher_url, audiobook_url,
			is_featured, is_published, sort_order, created_at, updated_at
		FROM books
		ORDER BY sort_order ASC, title ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AdminBook
	for rows.Next() {
		var b Book
		if err := rows.Scan(
			&b.ID, &b.Title, &b.Subtitle, &b.Slug, &b.Description, &b.CoverImageUrl,
			&b.Publisher, &b.PublicationDate, &b.Isbn, &b.PageCount,
			&b.AmazonUrl, &b.BarnesNobleUrl, &b.BookshopUrl, &b.PublisherUrl, &b.AudiobookUrl,
			&b.IsFeatured, &b.IsPublished, &b.SortOrder, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		cb := catalogBook(b)
		if err := s.attachTags(ctx, &cb); err != nil {
			return nil, err
		}
		out = append(out, AdminBook{
			CatalogBook: cb,
			IsPublished: b.IsPublished,
			CreatedAt:   b.CreatedAt,
			UpdatedAt:   b.UpdatedAt,
		})
	}
	return out, rows.Err()
}

// GetBookByID returns a single book (published or draft) by ID.
func (s *Store) GetBookByID(ctx context.Context, id int64) (AdminBook, error) {
	var b Book
	err := s.db.QueryRowContext(ctx, `
		SELECT id, title, subtitle, slug, description, cover_image_url,
			publisher, publication_date, isbn, page_count,
			amazon_url, barnes_noble_url, bookshop_url, publisher_url, audiobook_url,
			is_featured, is_published, sort_order, created_at, updated_at
		FROM books
		WHERE id = ?
	`, id).Scan(
		&b.ID, &b.Title, &b.Subtitle, &b.Slug, &b.Description, &b.CoverImageUrl,
		&b.Publisher, &b.PublicationDate, &b.Isbn, &b.PageCount,
		&b.AmazonUrl, &b.BarnesNobleUrl, &b.BookshopUrl, &b.PublisherUrl, &b.AudiobookUrl,
		&b.IsFeatured, &b.IsPublished, &b.SortOrder, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminBook{}, ErrNotFound
	}
	if err != nil {
		return AdminBook{}, err
	}
	cb := catalogBook(b)
	if err := s.attachTags(ctx, &cb); err != nil {
		return AdminBook{}, err
	}
	return AdminBook{
		CatalogBook: cb,
		IsPublished: b.IsPublished,
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}, nil
}

// CreateBook inserts a new book and attaches its tags in a transaction.
func (s *Store) CreateBook(ctx context.Context, in BookInput) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO books (
			title, subtitle, slug, description, cover_image_url,
			publisher, publication_date, isbn, page_count,
			amazon_url, barnes_noble_url, bookshop_url, publisher_url, audiobook_url,
			is_featured, is_published, sort_order
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id
	`,
		strings.TrimSpace(in.Title),
		strPtr(strings.TrimSpace(in.Subtitle)),
		strings.TrimSpace(in.Slug),
		strPtr(strings.TrimSpace(in.Description)),
		strPtr(strings.TrimSpace(in.CoverImageURL)),
		strPtr(strings.TrimSpace(in.Publisher)),
		strPtr(strings.TrimSpace(in.PublicationDate)),
		strPtr(strings.TrimSpace(in.ISBN)),
		in.PageCount,
		strPtr(strings.TrimSpace(in.AmazonURL)),
		strPtr(strings.TrimSpace(in.BarnesNobleURL)),
		strPtr(strings.TrimSpace(in.BookshopURL)),
		strPtr(strings.TrimSpace(in.PublisherURL)),
		strPtr(strings.TrimSpace(in.AudiobookURL)),
		in.IsFeatured,
		in.IsPublished,
		in.SortOrder,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create book: %w", err)
	}

	if err := replaceBookTagsTx(ctx, tx, id, in.Tags); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateBook updates a book's fields and replaces its tag set in a transaction.
func (s *Store) UpdateBook(ctx context.Context, id int64, in BookInput) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE books SET
			title = ?,
			subtitle = ?,
			slug = ?,
			description = ?,
			cover_image_url = ?,
			publisher = ?,
			publication_date = ?,
			isbn = ?,
			page_count = ?,
			amazon_url = ?,
			barnes_noble_url = ?,
			bookshop_url = ?,
			publisher_url = ?,
			audiobook_url = ?,
			is_featured = ?,
			is_published = ?,
			sort_order = ?,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`,
		strings.TrimSpace(in.Title),
		strPtr(strings.TrimSpace(in.Subtitle)),
		strings.TrimSpace(in.Slug),
		strPtr(strings.TrimSpace(in.Description)),
		strPtr(strings.TrimSpace(in.CoverImageURL)),
		strPtr(strings.TrimSpace(in.Publisher)),
		strPtr(strings.TrimSpace(in.PublicationDate)),
		strPtr(strings.TrimSpace(in.ISBN)),
		in.PageCount,
		strPtr(strings.TrimSpace(in.AmazonURL)),
		strPtr(strings.TrimSpace(in.BarnesNobleURL)),
		strPtr(strings.TrimSpace(in.BookshopURL)),
		strPtr(strings.TrimSpace(in.PublisherURL)),
		strPtr(strings.TrimSpace(in.AudiobookURL)),
		in.IsFeatured,
		in.IsPublished,
		in.SortOrder,
		id,
	)
	if err != nil {
		return fmt.Errorf("update book: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}

	if err := replaceBookTagsTx(ctx, tx, id, in.Tags); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteBook removes a book by ID.
func (s *Store) DeleteBook(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM books WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func replaceBookTagsTx(ctx context.Context, tx *sql.Tx, bookID int64, tags []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM book_tags WHERE book_id = ?`, bookID); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(tags))
	for _, raw := range tags {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		var tagID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM tags WHERE lower(name) = ?`, key).Scan(&tagID)
		if errors.Is(err, sql.ErrNoRows) {
			err = tx.QueryRowContext(ctx, `INSERT INTO tags (name) VALUES (?) RETURNING id`, name).Scan(&tagID)
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO book_tags (book_id, tag_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, bookID, tagID); err != nil {
			return err
		}
	}
	return nil
}

// ListAllTags returns every tag with its book count.
func (s *Store) ListAllTags(ctx context.Context) ([]TagSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, COUNT(bt.book_id) AS book_count
		FROM tags t
		LEFT JOIN book_tags bt ON bt.tag_id = t.id
		GROUP BY t.id, t.name
		ORDER BY t.name COLLATE NOCASE
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TagSummary
	for rows.Next() {
		var ts TagSummary
		if err := rows.Scan(&ts.ID, &ts.Name, &ts.BookCount); err != nil {
			return nil, err
		}
		out = append(out, ts)
	}
	return out, rows.Err()
}

// DeleteTag removes a tag by ID (cascades book_tags).
func (s *Store) DeleteTag(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tags WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// AdminPress is a press mention with its optional book ID for editing.
type AdminPress struct {
	CatalogPress
	BookID int64
}

// GetPressByID returns a single press mention for editing.
func (s *Store) GetPressByID(ctx context.Context, id int64) (AdminPress, error) {
	var p AdminPress
	var pullQuote, rawURL, publishedOn sql.NullString
	var bookID sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT id, outlet, headline, pull_quote, url, published_on, book_id
		FROM press_mentions
		WHERE id = ?
	`, id).Scan(&p.ID, &p.Outlet, &p.Headline, &pullQuote, &rawURL, &publishedOn, &bookID)
	if errors.Is(err, sql.ErrNoRows) {
		return AdminPress{}, ErrNotFound
	}
	if err != nil {
		return AdminPress{}, err
	}
	p.PullQuote = pullQuote.String
	p.URL = rawURL.String
	p.PublishedOn = publishedOn.String
	if bookID.Valid {
		p.BookID = bookID.Int64
	}
	return p, nil
}

// UpdatePressMention updates an existing press mention.
func (s *Store) UpdatePressMention(ctx context.Context, id int64, in NewPress) error {
	var bookID *int64
	if in.BookID != 0 {
		bid := in.BookID
		bookID = &bid
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE press_mentions SET
			outlet = ?,
			headline = ?,
			pull_quote = ?,
			url = ?,
			published_on = ?,
			book_id = ?
		WHERE id = ?
	`,
		strings.TrimSpace(in.Outlet),
		strings.TrimSpace(in.Headline),
		strPtr(strings.TrimSpace(in.PullQuote)),
		strPtr(strings.TrimSpace(in.URL)),
		strPtr(strings.TrimSpace(in.PublishedOn)),
		bookID,
		id,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeletePressMention deletes a press mention by ID.
func (s *Store) DeletePressMention(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM press_mentions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListPages returns all editable pages ordered by slug.
func (s *Store) ListPages(ctx context.Context) ([]Page, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, slug, title, body, updated_at
		FROM pages
		ORDER BY slug ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Page
	for rows.Next() {
		var p Page
		if err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.Body, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpsertPage updates an existing page or creates it if missing.
func (s *Store) UpsertPage(ctx context.Context, slug, title, body string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO pages (slug, title, body)
		VALUES (?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			title = excluded.title,
			body = excluded.body,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
	`, strings.TrimSpace(slug), strings.TrimSpace(title), strings.TrimSpace(body))
	return err
}
