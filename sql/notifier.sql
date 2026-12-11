
-- name: CreateNotifier :one
INSERT INTO notifier (slug, name, color, url) 
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: DeleteNotifier :exec
DELETE FROM notifier WHERE id=?;

-- name: UpdateNotifier :exec
UPDATE notifier SET name=?, color=?, url=? WHERE id=?;

-- name: GetNotifierIdBySlug :one
SELECT * FROM notifier WHERE slug=? LIMIT 1;