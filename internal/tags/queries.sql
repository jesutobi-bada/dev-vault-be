-- name: ListTags :many
SELECT * FROM tags WHERE user_id = $1;
