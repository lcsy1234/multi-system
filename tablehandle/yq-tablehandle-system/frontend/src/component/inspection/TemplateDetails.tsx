import { Descriptions, Tag } from 'antd';
import type { ArchiveRow } from '../../services/reportLedger';
import { comparisons, fills } from '../../utils/reportConditions';
import styles from './ArchiveTable.module.less';

export function FilterStatus({ row }: { row: ArchiveRow }) {
  if (row.filterStatus === 'fixed') return <Tag color="green">已固定</Tag>;
  if (row.filterStatus === 'pending') return <Tag color="gold">待选值</Tag>;
  return <Tag>未配置</Tag>;
}

export function SplitTags({ row }: { row: ArchiveRow }) {
  if (row.classification) return <span>{(row.classification.conditions ?? [row.classification]).map(part=>part.label+'（'+part.value+'）').join(' / ')}</span>;
  if (!row.splitFields?.length) return <span className={styles.muted}>未设置</span>;
  return <div className={styles.tags}>{row.splitFields.map(field =>
    <Tag key={field.key} title={field.key}>{field.label}</Tag>
  )}</div>;
}

export default function TemplateDetails({ row, stamp }: { row: ArchiveRow; stamp: (value?: string) => string }) {
  const config = row.config ?? {};
  const labels = config.fieldLabels ?? {};
  const bindings = Object.entries(config.bindings ?? {}).flatMap(([sheet, cells]) =>
    Object.entries(cells).map(([cell, binding]) => ({
      sheet, cell, value: typeof binding === 'string' ? labels[binding] ?? binding : binding.formula,
    }))
  );
  const conditions = Object.entries(config.conditions ?? {}).flatMap(([sheet, rules]) =>
    rules.map(rule => ({ sheet, ...rule }))
  );
  return <div className={styles.detail}>
    <h3>筛选与拆表</h3>
    <Descriptions column={1} size="small">
      <Descriptions.Item label="固定筛选状态"><FilterStatus row={row}/></Descriptions.Item>
      {!!config.filterFields?.length && <Descriptions.Item label="模板筛选项">
        <div className={styles.tags}>{config.filterFields.map(key =>
          <Tag key={key}>{labels[key] ?? key} · {config.defaults?.[key] || '填报时选择'}</Tag>
        )}</div>
      </Descriptions.Item>}
      <Descriptions.Item label="自动拆表项"><SplitTags row={row}/></Descriptions.Item>
    </Descriptions>
    <h3>模板信息</h3>
    <Descriptions column={1} size="small">
      <Descriptions.Item label="模板版本">V{row.version}</Descriptions.Item>
      <Descriptions.Item label="原文件名">{row.filename}</Descriptions.Item>
      <Descriptions.Item label="数据源">{row.source || '未配置'}</Descriptions.Item>
      <Descriptions.Item label="编号">{row.id}</Descriptions.Item>
      <Descriptions.Item label="创建">{row.creator} · {stamp(row.created)}</Descriptions.Item>
      <Descriptions.Item label="更新">{row.updater} · {stamp(row.updated)}</Descriptions.Item>
      {row.imported && <Descriptions.Item label="导入">{row.importer} · {stamp(row.imported)}</Descriptions.Item>}
    </Descriptions>
    <details><summary>字段绑定（{bindings.length}）</summary>
      {bindings.length ? <table><thead><tr><th>序号</th><th>工作表</th><th>单元格</th><th>字段或公式</th></tr></thead>
        <tbody>{bindings.map(({sheet,cell,value}, index) => <tr key={JSON.stringify([sheet,cell])}><td>{index + 1}</td><td>{sheet}</td><td>{cell}</td><td>{value}</td></tr>)}</tbody></table>
        : <p>暂无字段绑定</p>}
    </details>
    <details><summary>条件格式（{conditions.length}）</summary>
      {conditions.length ? <ol>{conditions.map((rule,index) => <li key={index}>{rule.sheet} · {rule.range}：{comparisons[rule.mode]} {rule.value}，填充{fills[rule.color]}</li>)}</ol>
        : <p>暂无条件格式</p>}
    </details>
  </div>;
}
