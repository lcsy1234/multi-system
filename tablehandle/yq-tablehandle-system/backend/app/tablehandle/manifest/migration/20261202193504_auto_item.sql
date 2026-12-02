-- +goose Up
CREATE TABLE auto_item (
    id BIGSERIAL PRIMARY KEY,
    job_code VARCHAR(96) NOT NULL,
    group_key VARCHAR(96) NOT NULL,
    factory TEXT NOT NULL,
    dimensions JSONB NOT NULL,
    state VARCHAR(32) NOT NULL CHECK (state <> ''),
    error_message TEXT NOT NULL DEFAULT '',
    workbook BYTEA,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1,
    UNIQUE (job_code, group_key)
);
CREATE INDEX auto_item_factory ON auto_item(factory, created_at DESC, id DESC);
COMMENT ON COLUMN auto_item.id IS '数据库主键';
COMMENT ON COLUMN auto_item.job_code IS '自动任务编号';
COMMENT ON COLUMN auto_item.group_key IS '拆表维度摘要';
COMMENT ON COLUMN auto_item.factory IS '所属工厂编码';
COMMENT ON COLUMN auto_item.dimensions IS '按拆表顺序记录的值';
COMMENT ON COLUMN auto_item.state IS 'PENDING_REVIEW 待核对，FAILED 生成失败';
COMMENT ON COLUMN auto_item.error_message IS '可供配置人员排查的失败提示';
COMMENT ON COLUMN auto_item.workbook IS '成功时保存基准 XLSX';
COMMENT ON COLUMN auto_item.created_by IS '创建人编号';
COMMENT ON COLUMN auto_item.created_name IS '创建人快照';
COMMENT ON COLUMN auto_item.created_at IS '创建时间';
COMMENT ON COLUMN auto_item.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_item.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_item.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_item.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_item.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_item;
