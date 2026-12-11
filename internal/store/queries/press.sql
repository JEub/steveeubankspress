-- name: ListPressMentions :many
SELECT
    m.id,
    m.outlet,
    m.headline,
    m.pull_quote,
    m.url,
    m.published_on,
    m.book_id,
    b.title AS book_title,
    b.slug AS book_slug
FROM press_mentions m
LEFT JOIN books b ON b.id = m.book_id
ORDER BY COALESCE(m.published_on, '') DESC, m.id DESC;

-- name: ListPressForBook :many
SELECT id, outlet, headline, pull_quote, url, published_on, book_id, created_at
FROM press_mentions
WHERE book_id = ?
ORDER BY COALESCE(published_on, '') DESC, id DESC;

-- name: CreatePressMention :one
INSERT INTO press_mentions (
    outlet, headline, pull_quote, url, published_on, book_id
) VALUES (
    ?, ?, ?, ?, ?, ?
)
RETURNING id, outlet, headline, pull_quote, url, published_on, book_id, created_at;
