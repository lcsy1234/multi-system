-- +goose Up
CREATE TABLE IF NOT EXISTS demo_item (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(128) NOT NULL,
    remark     TEXT         NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_demo_item_created_at ON demo_item (created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS demo_item;
