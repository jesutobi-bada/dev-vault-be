-- name: FindUserByGithubID :one
SELECT * FROM users WHERE github_id = $1 LIMIT 1;

-- name: FindUserByGoogleID :one
SELECT * FROM users WHERE google_id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (
    email, github_id, google_id, first_name, last_name, avatar_url
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: UpdateUserAPIKey :exec
UPDATE users SET 
    api_key_hash = $2, 
    api_key_prefix = $3, 
    api_key_name = $4,
    api_key_last_used = NULL
WHERE id = $1;

-- name: FindUserByAPIKeyHash :one
SELECT * FROM users WHERE api_key_hash = $1 LIMIT 1;

-- name: UpdateUserAPIKeyLastUsed :exec
UPDATE users SET api_key_last_used = NOW() WHERE id = $1;

-- name: FindUserByID :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: FindUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: UpdateUser :one
UPDATE users SET 
    first_name = $2, 
    last_name = $3, 
    avatar_url = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteUserAPIKey :exec
UPDATE users SET 
    api_key_hash = NULL, 
    api_key_prefix = NULL, 
    api_key_name = NULL,
    api_key_last_used = NULL
WHERE id = $1;
