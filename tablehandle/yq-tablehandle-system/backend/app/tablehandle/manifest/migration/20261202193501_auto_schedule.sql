-- +goose Up
CREATE TABLE auto_schedule (
    id BIGSERIAL PRIMARY KEY,
    template_code VARCHAR(96) NOT NULL UNIQUE,
    release_code VARCHAR(96) NOT NULL,
    enabled BOOLEAN NOT NULL,
    next_at TIMESTAMPTZ NOT NULL,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX auto_due ON auto_schedule(next_at) WHERE enabled;
COMMENT ON COLUMN auto_schedule.id IS '数据库主键';
COMMENT ON COLUMN auto_schedule.template_code IS '模板编号与计划业务键';
COMMENT ON COLUMN auto_schedule.release_code IS '当前发布版本编号';
COMMENT ON COLUMN auto_schedule.enabled IS '计划是否启用';
COMMENT ON COLUMN auto_schedule.next_at IS '下一次计划执行时点';
COMMENT ON COLUMN auto_schedule.created_by IS '创建人编号';
COMMENT ON COLUMN auto_schedule.created_name IS '创建人快照';
COMMENT ON COLUMN auto_schedule.created_at IS '创建时间';
COMMENT ON COLUMN auto_schedule.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_schedule.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_schedule.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_schedule.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_schedule.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_schedule;
