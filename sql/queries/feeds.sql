-- name: CreateFeed :one
INSERT INTO feeds ("url", "name", "user_id")
VALUES ($1, $2, $3)
RETURNING id, "url", "name", user_id, created_at, updated_at;

-- name: GetFeeds :many
SELECT id, "url", "name", user_id, created_at, updated_at
FROM feeds;

-- name: GetFeedByURL :one
SELECT id, "url", "name", user_id, created_at, updated_at
FROM feeds
WHERE "url" = $1;

-- name: DeleteFeeds :exec
DELETE FROM feeds;

-- name: MarkFeedAsFetched :exec
UPDATE feeds
SET last_fetched_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT id, "url", "name", user_id, created_at, updated_at, last_fetched_at
FROM feeds
WHERE last_fetched_at IS NULL OR last_fetched_at < CURRENT_TIMESTAMP - $1::interval
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;

-- name: CreatePost :one
INSERT INTO posts (feed_id, title, "description", "url", published_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, feed_id, title, "description", "url", published_at, created_at, updated_at;

-- name: GetPostsByUserID :many
SELECT p.id, p.feed_id, p.title, p."description", p."url", p.published_at, p.created_at, p.updated_at
FROM posts p
INNER JOIN feeds f ON p.feed_id = f.id
WHERE f.user_id = $1
ORDER BY p.published_at DESC
LIMIT $2;