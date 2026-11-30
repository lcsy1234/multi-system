-- +goose Up
-- demo_item 补齐通用列（rules/03：created_by/created_name/updated_by/updated_name + is_deleted + version）。
-- 代码侧 baseDao.active() 会给所有读取加 is_deleted 条件，缺列会让列表接口直接报错。
ALTER TABLE demo_item
    ADD COLUMN IF NOT EXISTS created_by   BIGINT      NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS created_name VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS updated_by   BIGINT      NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS updated_name VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS version      INT         NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS is_deleted   BOOLEAN     NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN demo_item.id           IS '主键';
COMMENT ON COLUMN demo_item.name         IS '名称';
COMMENT ON COLUMN demo_item.remark       IS '备注';
COMMENT ON COLUMN demo_item.created_at   IS '创建时间';
COMMENT ON COLUMN demo_item.updated_at   IS '更新时间';
COMMENT ON COLUMN demo_item.created_by   IS '创建人 id';
COMMENT ON COLUMN demo_item.created_name IS '创建人姓名快照';
COMMENT ON COLUMN demo_item.updated_by   IS '最近更新人 id';
COMMENT ON COLUMN demo_item.updated_name IS '最近更新人姓名快照';
COMMENT ON COLUMN demo_item.version      IS '乐观锁版本号';
COMMENT ON COLUMN demo_item.is_deleted   IS '是否逻辑删除';

-- +goose Down
ALTER TABLE demo_item
    DROP COLUMN IF EXISTS is_deleted,
    DROP COLUMN IF EXISTS version,
    DROP COLUMN IF EXISTS updated_name,
    DROP COLUMN IF EXISTS updated_by,
    DROP COLUMN IF EXISTS created_name,
    DROP COLUMN IF EXISTS created_by;
