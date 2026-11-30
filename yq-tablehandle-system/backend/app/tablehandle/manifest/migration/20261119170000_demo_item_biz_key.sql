-- +goose Up
-- demo_item 增加幂等键：业务方传入，唯一索引兜底重复提交。
ALTER TABLE demo_item
    ADD COLUMN IF NOT EXISTS biz_key VARCHAR(64) NOT NULL DEFAULT '';

COMMENT ON COLUMN demo_item.biz_key IS '幂等键：业务方传入，唯一；空串表示不使用幂等';

CREATE UNIQUE INDEX IF NOT EXISTS uk_demo_item_biz_key
    ON demo_item (biz_key)
    WHERE biz_key <> '';

-- +goose Down
DROP INDEX IF EXISTS uk_demo_item_biz_key;
ALTER TABLE demo_item DROP COLUMN IF EXISTS biz_key;
