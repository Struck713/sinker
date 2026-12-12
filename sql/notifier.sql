
-- name: CreateNotifier :one
INSERT INTO notifier (slug, type, name, color, url) 
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: DeleteNotifier :exec
DELETE FROM notifier WHERE id=?;

-- name: UpdateNotifier :exec
UPDATE notifier SET name=?, color=?, url=? WHERE id=?;

-- name: GetNotifiers :many
SELECT name FROM notifier;

-- name: GetNotifierIdBySlug :one
SELECT * FROM notifier WHERE slug=? LIMIT 1;