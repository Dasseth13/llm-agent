-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE name = $1;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetFeedFollowsForUser :many
SELECT
    feeds.name as feed_name,
    users.name as user_name
FROM users
LEFT JOIN feed_follows ON feed_follows.user_id = users.id
RIGHT JOIN feeds ON feeds.id = feed_follows.feed_id
WHERE users.name = $1;

-- name: GetUsers :many
SELECT * FROM users;
