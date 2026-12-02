import { Table } from "antd";
import type { Report } from "../../types/factoryReport";
import styles from "./ReportPreview.module.less";

export default function ReportPreview({ result }: { result: Report }) {
  const rows = result.Preview?.map((values, index) => ({ key: index, values }));
  const mapping = Object.entries(result.Mapping).map(([header, field]) => ({ header, field }));
  return (
    <section className={`card ${styles.preview}`}>
      <h2>数据预览 <span>前 20 行</span></h2>
      {rows?.length ? <Table<(typeof rows)[number]> size="small" pagination={false} scroll={{ x: "max-content" }} dataSource={rows}
        columns={result.Headers.map((header, index) => ({ key: index, title: header, render: (_, row) => row.values[header] || "—" }))} />
        : <p>没有可回填的数据行。</p>}
      <details className="mapping">
        <summary>查看字段映射</summary>
        <Table size="small" pagination={false} rowKey="header" dataSource={mapping} columns={[
          { title: "模板表头", dataIndex: "header" }, { title: "来源字段", dataIndex: "field" },
        ]} />
      </details>
      {!!result.Warnings?.length && <details open>
        <summary>缺失与填报说明（{result.Warnings.length}）</summary>
        {result.Warnings.map((warning, index) => <p key={index}>{warning}</p>)}
      </details>}
    </section>
  );
}
