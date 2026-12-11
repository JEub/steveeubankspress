-- Public catalog. Unpublished rows stay out of every query below.

-- name: ListPublishedBooks :many
SELECT * FROM books
WHERE is_published = 1
ORDER BY sort_order ASC, title ASC;

-- name: ListPublishedBooksByTag :many
SELECT b.*
FROM books b
JOIN book_tags bt ON bt.book_id = b.id
JOIN tags t ON t.id = bt.tag_id
WHERE b.is_published = 1
  AND lower(t.name) = lower(sqlc.arg(tag))
ORDER BY b.sort_order ASC, b.title ASC;

-- name: GetPublishedBookBySlug :one
SELECT * FROM books
WHERE slug = ? AND is_published = 1;

-- name: ListPublishedTags :many
SELECT DISTINCT t.id, t.name
FROM tags t
JOIN book_tags bt ON bt.tag_id = t.id
JOIN books b ON b.id = bt.book_id
WHERE b.is_published = 1
ORDER BY t.name COLLATE NOCASE;

-- name: ListTagsForBook :many
SELECT t.id, t.name
FROM tags t
JOIN book_tags bt ON bt.tag_id = t.id
WHERE bt.book_id = ?
ORDER BY t.name COLLATE NOCASE;

-- name: CreateBook :one
INSERT INTO books (
    title, subtitle, slug, description, cover_image_url,
    publisher, publication_date, isbn, page_count,
    amazon_url, barnes_noble_url, bookshop_url, publisher_url, audiobook_url,
    is_featured, is_published, sort_order
) VALUES (
    ?, ?, ?, ?, ?,
    ?, ?, ?, ?,
    ?, ?, ?, ?, ?,
    ?, ?, ?
)
RETURNING *;

-- name: GetTagByName :one
SELECT id, name FROM tags WHERE name = ?;

-- name: CreateTag :one
INSERT INTO tags (name) VALUES (?)
RETURNING id, name;

-- name: AttachBookTag :exec
INSERT INTO book_tags (book_id, tag_id) VALUES (?, ?)
ON CONFLICT DO NOTHING;
