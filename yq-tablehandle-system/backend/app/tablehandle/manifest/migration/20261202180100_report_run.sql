-- +goose Up
CREATE TABLE report_run (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(96) NOT NULL UNIQUE,
    name TEXT NOT NULL,
    source TEXT NOT NULL,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_name TEXT NOT NULL DEFAULT '未识别',
    created_at TIMESTAMPTZ,
    updated_by BIGINT NOT NULL DEFAULT 0,
    updated_name TEXT NOT NULL DEFAULT '未识别',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version INTEGER NOT NULL DEFAULT 1,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    template_code VARCHAR(96) NOT NULL,
    template_name TEXT NOT NULL,
    template_version INTEGER NOT NULL,
    filters JSONB NOT NULL,
    take_count INTEGER,
    filled INTEGER NOT NULL,
    workbook JSONB
);
CREATE INDEX idx_report_run_created_at ON report_run(created_at DESC, code DESC);
COMMENT ON COLUMN report_run.id IS '数据库主键';
COMMENT ON COLUMN report_run.code IS '台账编号及幂等键';
COMMENT ON COLUMN report_run.name IS '显示名称';
COMMENT ON COLUMN report_run.source IS '数据源名称';
COMMENT ON COLUMN report_run.created_by IS '创建人标识，0 表示未知';
COMMENT ON COLUMN report_run.created_name IS '创建人姓名快照';
COMMENT ON COLUMN report_run.created_at IS '创建时间，旧模板可能未知';
COMMENT ON COLUMN report_run.updated_by IS '更新人标识';
COMMENT ON COLUMN report_run.updated_name IS '更新人姓名快照';
COMMENT ON COLUMN report_run.updated_at IS '更新时间';
COMMENT ON COLUMN report_run.version IS '当前记录版本';
COMMENT ON COLUMN report_run.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN report_run.template_code IS '来源模板编号';
COMMENT ON COLUMN report_run.template_name IS '来源模板名称快照';
COMMENT ON COLUMN report_run.template_version IS '取数时模板版本';
COMMENT ON COLUMN report_run.filters IS '本次取数条件';
COMMENT ON COLUMN report_run.take_count IS '截取上限';
COMMENT ON COLUMN report_run.filled IS '实际填入记录数';
COMMENT ON COLUMN report_run.workbook IS '已保存的工作簿快照';
-- +goose Down
DROP TABLE report_run;
