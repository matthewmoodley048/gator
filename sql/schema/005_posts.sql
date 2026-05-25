-- +goose Up
CREATE TABLE posts(
  id UUID PRIMARY KEY NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  title TEXT NOT NULL,
  url TEXT UNIQUE NOT NULL,
  description TEXT,
  published_at TEXT,
  feed_id UUID NOT NULL
);

-- +goose Down
DROP TABLE posts;
