import type { Report, Step } from "../../types/factoryReport";
import styles from "./ReportProgress.module.less";

const tools = [
  "parse_excel_template",
  "list_data_sources",
  "query_data_warehouse",
  "fill_excel_template",
];
const stages = ["解析模板", "匹配字段", "查询数据", "回填工作簿"];

export default function ReportProgress({steps, result, busy}: {steps: Step[]; result?: Report; busy: boolean}) {
  return (
    <aside className={styles.panel}>
      <div className="card">
        <h2>
          <small>03</small>Agent 执行轨迹
        </h2>
        <ol>
          {tools.map((t, i) => {
            const x = steps.find((s) => s.tool === t);
            return (
              <li key={t} className={x ? "active" : ""}>
                <b>{x ? "●" : i + 1}</b>
                <div>
                  <strong>{stages[i]}</strong>
                  <p>
                    {x?.message ||
                      [
                        "识别表头与公式区域",
                        "查看来源表与业务口径",
                        "按工厂和日期筛选",
                        "生成保留样式的 Excel",
                      ][i]}
                  </p>
                  {x && <code>{t}</code>}
                </div>
              </li>
            );
          })}
        </ol>
      </div>
      <div className="card delivery">
        <h2>
          <small>04</small>填报结果
        </h2>
        {result ? (
          <>
            <strong className="count">{result.Rows}</strong> 行已填报
            <p>
              {result.Sheet} · {result.Filters.Factory}
              <br />
              {result.Filters.Start} 至 {result.Filters.End}
              <br />
              {result.Filters.Line || "全部产线"} ·{" "}
              {result.Filters.SKU || "全部 SKU"}
            </p>
            <code>{result.Source}</code>
            <a className="primary mt-4" href={result.Download}>
              ↓ 下载填报结果
            </a>
          </>
        ) : (
          <p>
            {busy
              ? "处理中，完成后可下载文件。"
              : "等待填报完成，可在此下载工作簿。"}
          </p>
        )}
      </div>
    </aside>
  );
}
