-- +goose Up
CREATE TABLE auto_item_tag (
    id BIGSERIAL PRIMARY KEY,
    job_code VARCHAR(96) NOT NULL,
    group_key VARCHAR(96) NOT NULL,
    kind VARCHAR(16) NOT NULL,
    value TEXT NOT NULL,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1,
    UNIQUE (job_code, group_key, kind, value)
);
CREATE INDEX auto_item_tag_value ON auto_item_tag(kind, value, job_code, group_key);
COMMENT ON COLUMN auto_item_tag.id IS '数据库主键';
COMMENT ON COLUMN auto_item_tag.job_code IS '自动任务编号';
COMMENT ON COLUMN auto_item_tag.group_key IS '拆表维度摘要';
COMMENT ON COLUMN auto_item_tag.kind IS '产线、产品或筛选规则';
COMMENT ON COLUMN auto_item_tag.value IS '冻结检索值';
COMMENT ON COLUMN auto_item_tag.created_by IS '创建人编号';
COMMENT ON COLUMN auto_item_tag.created_name IS '创建人快照';
COMMENT ON COLUMN auto_item_tag.created_at IS '创建时间';
COMMENT ON COLUMN auto_item_tag.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_item_tag.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_item_tag.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_item_tag.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_item_tag.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_item_tag;
