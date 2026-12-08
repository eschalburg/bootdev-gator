-- name: CreateFeedFollow :one
WITH iff AS (
  INSERT INTO feed_follows (user_id, feed_id) VALUES ($1, $2) 
  RETURNING *
)
SELECT iff.*, f."name" AS feed_name,
u."name" AS user_name
FROM iff
INNER JOIN feeds f ON iff.feed_id = f.id
INNER JOIN users u ON iff.user_id = u.id;

-- name: GetFeedFollow :one
SELECT id, user_id, feed_id, created_at, updated_at FROM feed_follows WHERE user_id = $1 AND feed_id = $2;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;

-- name: ListFeedFollows :many
SELECT id, user_id, feed_id, created_at, updated_at FROM feed_follows;

-- name: GetFeedFollowsByUser :many
SELECT f.id, f."name", f.url, f.created_at, f.updated_at
FROM feed_follows ff
INNER JOIN feeds f ON ff.feed_id = f.id
WHERE ff.user_id = $1;