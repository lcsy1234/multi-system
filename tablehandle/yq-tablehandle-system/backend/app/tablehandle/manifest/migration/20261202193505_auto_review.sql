-- +goose Up
CREATE TABLE auto_review (
    id BIGSERIAL PRIMARY KEY,
    job_code VARCHAR(96) NOT NULL,
    group_key VARCHAR(96) NOT NULL,
    revision INTEGER NOT NULL CHECK (revision > 0),
    state VARCHAR(32) NOT NULL CHECK (state <> ''),
    workbook BYTEA NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    confirmed_name TEXT NOT NULL DEFAULT '',
    confirmed_at TIMESTAMPTZ,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1,
    UNIQUE (job_code, group_key, revision)
);
COMMENT ON COLUMN auto_review.id IS '数据库主键';
COMMENT ON COLUMN auto_review.job_code IS '自动任务编号';
COMMENT ON COLUMN auto_review.group_key IS '拆表组合编号';
COMMENT ON COLUMN auto_review.revision IS '核对及人工订正版本，从一开始';
COMMENT ON COLUMN auto_review.state IS 'PENDING_REVIEW 待核对，CONFIRMED 已确认';
COMMENT ON COLUMN auto_review.workbook IS '当前版本的真实 XLSX';
COMMENT ON COLUMN auto_review.reason IS '该版本的人工订正说明';
COMMENT ON COLUMN auto_review.confirmed_name IS '确认人名称快照';
COMMENT ON COLUMN auto_review.confirmed_at IS '确认时间，待核对时为空';
COMMENT ON COLUMN auto_review.created_by IS '创建人编号';
COMMENT ON COLUMN auto_review.created_name IS '创建人快照';
COMMENT ON COLUMN auto_review.created_at IS '创建时间';
COMMENT ON COLUMN auto_review.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_review.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_review.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_review.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_review.version IS '版本内乐观锁';

-- +goose Down
DROP TABLE auto_review;
