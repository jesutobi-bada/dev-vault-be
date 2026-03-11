-- name: ListLinks :many
SELECT * FROM links WHERE user_id = $1;
