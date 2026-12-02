-- +goose Up
CREATE TABLE auto_job (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(96) NOT NULL UNIQUE,
    release_code VARCHAR(96) NOT NULL,
    scheduled_at TIMESTAMPTZ NOT NULL,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    generation INTEGER NOT NULL,
    state VARCHAR(32) NOT NULL CHECK (state <> ''),
    lease_until TIMESTAMPTZ,
    fence BIGINT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1,
    UNIQUE (release_code, scheduled_at, generation)
);
CREATE INDEX auto_job_waiting ON auto_job(state, scheduled_at, id);
COMMENT ON COLUMN auto_job.id IS '数据库主键';
COMMENT ON COLUMN auto_job.code IS '任务编号';
COMMENT ON COLUMN auto_job.release_code IS '使用的发布版本编号';
COMMENT ON COLUMN auto_job.scheduled_at IS '决定取数窗口的计划时点';
COMMENT ON COLUMN auto_job.start_at IS '取数起点，包含';
COMMENT ON COLUMN auto_job.end_at IS '取数终点，不包含';
COMMENT ON COLUMN auto_job.generation IS '初始任务为零，重算逐次递增';
COMMENT ON COLUMN auto_job.state IS 'PENDING 待执行，READING 读取中，READY 快照已冻结';
COMMENT ON COLUMN auto_job.lease_until IS '读取租约截止，待执行时为空';
COMMENT ON COLUMN auto_job.fence IS '任务领取凭证，单调递增';
COMMENT ON COLUMN auto_job.created_by IS '创建人编号';
COMMENT ON COLUMN auto_job.created_name IS '创建人快照';
COMMENT ON COLUMN auto_job.created_at IS '创建时间';
COMMENT ON COLUMN auto_job.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_job.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_job.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_job.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_job.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_job;
