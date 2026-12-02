-- +goose Up
CREATE TABLE report_template (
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
    filename TEXT NOT NULL,
    config JSONB NOT NULL,
    summary TEXT NOT NULL,
    original BYTEA NOT NULL,
    imported_at TIMESTAMPTZ,
    importer TEXT
);
CREATE INDEX idx_report_template_updated_at ON report_template(updated_at DESC, code DESC);
COMMENT ON COLUMN report_template.id IS '数据库主键';
COMMENT ON COLUMN report_template.code IS '台账编号及幂等键';
COMMENT ON COLUMN report_template.name IS '显示名称';
COMMENT ON COLUMN report_template.source IS '数据源名称';
COMMENT ON COLUMN report_template.created_by IS '创建人标识，0 表示未知';
COMMENT ON COLUMN report_template.created_name IS '创建人姓名快照';
COMMENT ON COLUMN report_template.created_at IS '创建时间，旧模板可能未知';
COMMENT ON COLUMN report_template.updated_by IS '更新人标识';
COMMENT ON COLUMN report_template.updated_name IS '更新人姓名快照';
COMMENT ON COLUMN report_template.updated_at IS '更新时间';
COMMENT ON COLUMN report_template.version IS '当前记录版本';
COMMENT ON COLUMN report_template.is_deleted IS '逻辑删除标记';
COMMENT ON COLUMN report_template.filename IS '原始文件名';
COMMENT ON COLUMN report_template.config IS '字段绑定、排版及规则配置';
COMMENT ON COLUMN report_template.summary IS '筛选项与默认值摘要';
COMMENT ON COLUMN report_template.original IS 'Excel 原件';
COMMENT ON COLUMN report_template.imported_at IS '旧模板导入时间';
COMMENT ON COLUMN report_template.importer IS '旧模板导入人';
-- +goose Down
DROP TABLE report_template;
