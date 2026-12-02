-- +goose Up
CREATE TABLE auto_release (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(96) NOT NULL UNIQUE,
    template_code VARCHAR(96) NOT NULL,
    template_version INTEGER NOT NULL,
    template_name TEXT NOT NULL,
    source TEXT NOT NULL,
    config JSONB NOT NULL,
    rules JSONB NOT NULL,
    original BYTEA NOT NULL,
    window_hours INTEGER NOT NULL CHECK (window_hours > 0),
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name VARCHAR(64) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    version INTEGER NOT NULL DEFAULT 1
);
COMMENT ON COLUMN auto_release.id IS '数据库主键';
COMMENT ON COLUMN auto_release.code IS '不可变发布版本编号';
COMMENT ON COLUMN auto_release.template_code IS '模板编号';
COMMENT ON COLUMN auto_release.template_version IS '冻结的模板版本';
COMMENT ON COLUMN auto_release.template_name IS '冻结的模板名称';
COMMENT ON COLUMN auto_release.source IS '冻结的来源标识';
COMMENT ON COLUMN auto_release.config IS '冻结的模板绑定与布局';
COMMENT ON COLUMN auto_release.rules IS '发布规则';
COMMENT ON COLUMN auto_release.original IS '冻结的原始工作簿';
COMMENT ON COLUMN auto_release.window_hours IS '取数窗口小时数';
COMMENT ON COLUMN auto_release.created_by IS '创建人编号';
COMMENT ON COLUMN auto_release.created_name IS '创建人快照';
COMMENT ON COLUMN auto_release.created_at IS '创建时间';
COMMENT ON COLUMN auto_release.updated_by IS '最近更新人编号';
COMMENT ON COLUMN auto_release.updated_name IS '最近更新人快照';
COMMENT ON COLUMN auto_release.updated_at IS '最近更新时间';
COMMENT ON COLUMN auto_release.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN auto_release.version IS '乐观锁版本号';

-- +goose Down
DROP TABLE auto_release;
