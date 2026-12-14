-- +goose Up
CREATE TABLE feed_follows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
    CONSTRAINT feed_follows_user_id_feed_id_key UNIQUE (user_id, feed_id)
);

CREATE INDEX feed_follows_feed_id_idx ON feed_follows (feed_id);

-- +goose Down
DROP TABLE feed_follows;