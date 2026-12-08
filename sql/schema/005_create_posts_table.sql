-- +goose up
CREATE TABLE posts (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    feed_id UUID NOT NULL REFERENCES feeds(id),
    title TEXT NOT NULL,
    "description" TEXT,
    "url" TEXT NOT NULL UNIQUE,
    published_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- +goose down
DROP TABLE posts;