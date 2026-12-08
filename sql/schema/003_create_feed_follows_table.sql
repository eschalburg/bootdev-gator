-- +goose Up
CREATE TABLE feed_follows (
	id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT unique_user_feed UNIQUE(user_id, feed_id)
);

-- +goose Down
DROP TABLE feed_follows;