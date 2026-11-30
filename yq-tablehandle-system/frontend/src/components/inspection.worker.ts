import { Unzip, UnzipInflate } from "fflate";
import { SaxesParser } from "saxes";
import {
  committed,
  inspectionDB,
  recoverImport,
  sourceRange,
  type InspectionRecord,
  type SourceField,
  type SourceMeta,
} from "./inspectionStore";

const dateFields = new Set([
  "stat_date",
  "pkg_plan_start_time",
  "pkg_push_time",
  "pkg_almost_timeout_time",
  "pkg_timeout_time",
  "pkg_finish_time",
  "task_created_at",
  "task_updated_at",
  "plan_start_time",
  "push_time",
  "almost_timeout_time",
  "timeout_time",
  "finish_time",
  "last_finish_time",
  "item_updated_at",
  "abnormal_order_created_at",
  "abnormal_order_updated_at",
]);
function displayValue(key: string, value: string) {
  if (!dateFields.has(key) || !/^\d+(\.\d+)?$/.test(value)) return value;
  const serial = Number(value);
  if (serial < 1 || serial > 2958465) return value;
  return new Date(Date.UTC(1899, 11, 30) + Math.round(serial * 86400) * 1000)
    .toISOString()
    .replace("T", " ")
    .slice(0, key === "stat_date" ? 10 : 19);
}

async function importInspection(file: File) {
  if (file.size > 100 * 1024 * 1024) throw Error("巡检导出文件超过 100 MB");
  const id = crypto.randomUUID(),
    db = await inspectionDB();
  let fields: SourceField[] = [],
    pending: InspectionRecord[] = [],
    count = 0,
    codeIndex = -1,
    dateIndex = -1;
  let sheetCount = 0,
    sheetName = "",
    expanded = 0,
    workbookDate1904 = false;
  const workbook = new SaxesParser();
  workbook.on("opentag", (tag) => {
    if (tag.name === "sheet") {
      sheetCount++;
      sheetName = tag.attributes.name;
    }
    if (tag.name === "workbookPr")
      workbookDate1904 = ["true", "1"].includes(tag.attributes.date1904);
  });
  let row: string[] = [],
    column = 0,
    reading = false,
    text = "";
  const sheet = new SaxesParser();
  sheet.on("opentag", (tag) => {
    if (tag.name === "row") row = [];
    if (tag.name === "c") {
      const ref = /^([A-Z]{1,3})\d+$/.exec(tag.attributes.r || "");
      if (!ref) throw Error("巡检文件中的列号无效");
      column =
        Array.from(ref[1]).reduce(
          (pos, char) => pos * 26 + char.charCodeAt(0) - 64,
          0,
        ) - 1;
      if (column > 511 || tag.attributes.t === "s")
        throw Error("请选择原始巡检导出文件，不支持重新排版后的字段格式");
      text = "";
    }
    if (tag.name === "t" || tag.name === "v") reading = true;
  });
  sheet.on("text", (value) => {
    if (reading) text += value;
  });
  sheet.on("closetag", (tag) => {
    if (tag.name === "t" || tag.name === "v") reading = false;
    if (tag.name === "c") row[column] = text;
    if (tag.name !== "row") return;
    if (!fields.length) {
      fields = row.map((header) => {
        const match = /^([a-z][a-z0-9_]*)(?:\s+\((.*)\))?$/s.exec(header);
        if (!match) throw Error("巡检字段表头无效");
        return { key: match[1], label: match[2] || match[1] };
      });
      codeIndex = fields.findIndex((field) => field?.key === "task_code");
      dateIndex = fields.findIndex((field) => field?.key === "plan_start_time");
      if (
        codeIndex < 0 ||
        dateIndex < 0 ||
        Array.from(fields).some((field) => !field) ||
        new Set(fields.map((field) => field.key)).size !== fields.length
      )
        throw Error("缺少或重复巡检字段");
    } else if (row.some(Boolean)) {
      const code = row[codeIndex];
      if (!code) throw Error("存在没有任务编码的记录");
      const values = fields.map((field, index) =>
        displayValue(field.key, row[index] || ""),
      );
      const parts = /^(\d{4})[-/](\d{1,2})[-/](\d{1,2})(?:$|[ T])/.exec(
        values[dateIndex],
      );
      if (!parts)
        throw Error(`第 ${count + 2} 行的巡检计划日期无效，未替换原数据`);
      const date = `${parts[1]}-${parts[2].padStart(2, "0")}-${parts[3].padStart(2, "0")}`;
      const day = new Date(date + "T00:00:00Z");
      if (
        !Number.isFinite(day.getTime()) ||
        day.toISOString().slice(0, 10) !== date
      )
        throw Error(`第 ${count + 2} 行的巡检计划日期无效`);
      pending.push({ source: id, code, date, values });
      count++;
    }
  });
  const zip = new Unzip((entry) => {
    const parser =
      entry.name === "xl/workbook.xml"
        ? workbook
        : entry.name === "xl/worksheets/sheet1.xml"
          ? sheet
          : null;
    if (!parser) return;
    const decoder = new TextDecoder();
    entry.ondata = (error, data, final) => {
      if (error) throw error;
      expanded += data.byteLength;
      if (expanded > 1024 ** 3) throw Error("巡检数据展开后超过 1 GB");
      parser.write(decoder.decode(data, { stream: !final }));
      if (final) parser.close();
    };
    entry.start();
  });
  zip.register(UnzipInflate);
  try {
    await recoverImport(db, id);
    const chunk = 64 * 1024;
    for (let offset = 0; offset < file.size; offset += chunk) {
      zip.push(
        new Uint8Array(await file.slice(offset, offset + chunk).arrayBuffer()),
        offset + chunk >= file.size,
      );
      if (pending.length >= 200 || offset + chunk >= file.size) {
        const tx = db.transaction("records", "readwrite"),
          done = committed(tx);
        for (const record of pending) tx.objectStore("records").add(record);
        pending = [];
        await done;
        self.postMessage({ progress: count });
      }
    }
    if (
      sheetCount !== 1 ||
      sheetName !== "ads_inspection_task_detail" ||
      !fields.length ||
      workbookDate1904
    )
      throw Error("请选择指定的原始巡检任务明细导出文件");
    if (!count) throw Error("巡检文件没有明细记录，未替换原数据");
    const meta: SourceMeta = { id, name: file.name, fields, count };
    const tx = db.transaction(["settings", "records"], "readwrite"),
      done = committed(tx);
    const settings = tx.objectStore("settings"),
      previous = settings.get("active");
    previous.onsuccess = () => {
      if (previous.result)
        tx.objectStore("records").delete(sourceRange(previous.result.id));
      settings.put(meta, "active");
      settings.delete("pending");
    };
    await done;
    self.postMessage({ meta });
  } catch (error) {
    await recoverImport(db);
    throw error;
  } finally {
    db.close();
  }
}

self.onmessage = ({ data }: { data: File }) => {
  void navigator.locks
    .request("tablehandle-inspection-import", { ifAvailable: true }, (lock) => {
      if (!lock) throw Error("其他页面正在导入，请稍后重试");
      return importInspection(data);
    })
    .catch((error) =>
      self.postMessage({
        error: error instanceof Error ? error.message : "导入失败",
      }),
    );
};
