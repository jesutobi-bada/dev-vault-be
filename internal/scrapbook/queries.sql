-- name: ListScrapbooks :many
SELECT * FROM scrapbooks WHERE user_id = $1;
