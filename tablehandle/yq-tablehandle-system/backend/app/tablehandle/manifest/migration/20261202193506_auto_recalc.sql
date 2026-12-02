-- +goose Up
CREATE TABLE auto_recalc (
    id BIGSERIAL PRIMARY KEY,
    job_code VARCHAR(96) NOT NULL UNIQUE,
    parent_code VARCHAR(96) NOT NULL,
    request_key VARCHAR(96) NOT NULL,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1,
    UNIQUE (parent_code, request_key)
);
COMMENT ON COLUMN auto_recalc.id IS '数据库主键';
COMMENT ON COLUMN auto_recalc.job_code IS '重算产生的子任务编号';
COMMENT ON COLUMN auto_recalc.parent_code IS '对照的原任务编号';
COMMENT ON COLUMN auto_recalc.request_key IS '重算操作的幂等键';
COMMENT ON COLUMN auto_recalc.created_by IS '创建人编号';
COMMENT ON COLUMN auto_recalc.created_name IS '创建人快照';
COMMENT ON COLUMN auto_recalc.created_at IS '创建时间';
COMMENT ON COLUMN auto_recalc.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_recalc.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_recalc.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_recalc.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_recalc.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_recalc;
