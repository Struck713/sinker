-- name: CreateNotification :one
INSERT INTO notifications (notifier_id, message) 
VALUES (?, ?)
RETURNING *;

-- name: GetNotifications :many
SELECT * FROM notifications WHERE notifier_id=?;