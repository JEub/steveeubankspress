-- name: GetPage :one
SELECT id, slug, title, body, updated_at
FROM pages
WHERE slug = ?;
