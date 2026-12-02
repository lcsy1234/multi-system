-- +goose Up
CREATE TABLE auto_input (
    id BIGSERIAL PRIMARY KEY,
    job_code VARCHAR(96) NOT NULL,
    seq BIGINT NOT NULL CHECK (seq >= 0),
    payload JSONB NOT NULL,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1,
    UNIQUE (job_code, seq)
);
COMMENT ON COLUMN auto_input.id IS '数据库主键';
COMMENT ON COLUMN auto_input.job_code IS '任务编号';
COMMENT ON COLUMN auto_input.seq IS '零为元数据，其余为从一开始的来源记录顺序';
COMMENT ON COLUMN auto_input.payload IS '来源冻结数据，零号记录含字段及覆盖摘要';
COMMENT ON COLUMN auto_input.created_by IS '创建人编号';
COMMENT ON COLUMN auto_input.created_name IS '创建人快照';
COMMENT ON COLUMN auto_input.created_at IS '创建时间';
COMMENT ON COLUMN auto_input.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_input.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_input.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_input.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_input.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_input;
