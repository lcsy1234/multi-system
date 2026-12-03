import { inspectionApiOrigin, openInspectionFile } from "./inspectionFile";
let fileSource: Awaited<ReturnType<typeof openInspectionFile>> | undefined;
export async function selectInspectionFile(file: File) {
  fileSource = await openInspectionFile(file);
  return fileSource.meta;
}
export type SourceField = { key: string; label: string };
export type SourceMeta = {
  id: string;
  name: string;
  fields: SourceField[];
  count: number;
};
export type InspectionRecord = {
  source: string;
  date: string;
  code: string;
  values: string[];
};

export type FilterChoice = { value: string; label: string };
export type InspectionFilter = {key:string;start?:string;end?:string;value?:string};

export const executionField = "first_exec_time";
export const reportRecordLimit = 100;
const timeFields = new Set([executionField, "stat_date", "pkg_plan_start_time", "pkg_push_time", "pkg_almost_timeout_time", "pkg_timeout_time", "pkg_finish_time", "task_created_at", "task_updated_at", "plan_start_time", "push_time", "almost_timeout_time", "timeout_time", "finish_time", "last_finish_time", "item_updated_at", "abnormal_order_created_at", "abnormal_order_updated_at"]);
export const isTimeField = (key: string) => timeFields.has(key);
export function displayValue(key: string, value: string) {
  if (!isTimeField(key) || !/^\d+(\.\d+)?$/.test(value)) return value;
  const serial = Number(value);
  if (serial < 1 || serial > 2958465) return value;
  return new Date(Date.UTC(1899, 11, 30) + Math.round(serial * 86400) * 1000)
    .toISOString().replace("T", " ").slice(0, key === "stat_date" ? 10 : 19);
}
export function sourceDay(raw: string | undefined) {
  if (!raw) return "";
  if (/^\d+(\.\d+)?$/.test(raw)) {
    const serial = Number(raw);
    return serial >= 1 && serial < 2958466 ? new Date(Date.UTC(1899, 11, 30) + Math.floor(serial) * 86400000).toISOString().slice(0, 10) : "";
  }
  const match = /^(\d{4})[-/](\d{1,2})[-/](\d{1,2})(?:$|[ T])/.exec(raw);
  if (!match) return "";
  const day = `${match[1]}-${match[2].padStart(2,"0")}-${match[3].padStart(2,"0")}`;
  const date = new Date(`${day}T00:00:00Z`);
  return Number.isFinite(date.getTime()) && date.toISOString().startsWith(day) ? day : "";
}

export type InspectionPeriod = "不限" | "当天" | "本周" | "本月" | "本年";
export type ExecutionRange = {start:string; end:string};

export function periodBounds(period: InspectionPeriod) {
  if (period === "不限") return;
  const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Shanghai" }).format(new Date());
  const start = new Date(`${today}T00:00:00Z`);
  const end = new Date(start);
  if (period === "本周") {
    start.setUTCDate(start.getUTCDate() - (start.getUTCDay() + 6) % 7);
    end.setTime(start.getTime());
    end.setUTCDate(start.getUTCDate() + 7);
  } else if (period === "本月") {
    start.setUTCDate(1);
    end.setUTCMonth(end.getUTCMonth() + 1, 1);
  } else if (period === "本年") {
    start.setUTCMonth(0, 1);
    end.setUTCFullYear(end.getUTCFullYear() + 1, 0, 1);
  } else end.setUTCDate(end.getUTCDate() + 1);
  return [start, end].map(day => day.toISOString().slice(0, 10));
}

async function inspectionRequest<Result>(action: string, data: unknown, signal?: AbortSignal): Promise<Result> {
  const response = await fetch(`${inspectionApiOrigin}/api/inspections/${action}`, {
    method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(data), signal,
  });
  if (!response.ok) throw Error((await response.json().catch(() => null))?.error || "巡检查询失败");
  return response.json();
}

export const currentSource = () => inspectionRequest<SourceMeta>("meta", {});
export const readFilterChoices = (keys: string[], keyword: string, signal: AbortSignal) =>
  fileSource ? fileSource.choices(keys, keyword) : inspectionRequest<Record<string, FilterChoice[]>>("choices", {keys, keyword}, signal);

export function inspectRecords(period: InspectionPeriod | ExecutionRange, keys: string[], values: Record<string,string>, signal: AbortSignal | undefined, keyword: string, rowFilter?: {key:string;value:string}, limit = 20, offset = 0, fixedFilters: InspectionFilter[] = []) {
  const {filters} = inspectionFilters(period,keys,values,keyword,fixedFilters);
  if (fileSource) return fileSource.query(rowFilter ? [...filters,rowFilter] : filters,keyword,limit,offset);
  return inspectionRequest<{rows: InspectionRecord[]; count: number}>("query", {filters:rowFilter ? [...filters,rowFilter] : filters, keyword, limit, offset}, signal);
}

export const usesInspectionFile = (): boolean => !!fileSource;

export function inspectionFilters(period: InspectionPeriod | ExecutionRange, keys: string[], values: Record<string,string>, keyword: string, fixedFilters: InspectionFilter[] = []): {filters:InspectionFilter[];keyword:string} {
  const conditions = keys.map(key => ({key, value: values[key]}));
  if (typeof period === 'string') conditions.push({key: executionField, value: period});
  const filters: {key:string;start?:string;end?:string;value?:string}[] = conditions.filter(({key,value}) => value && !(isTimeField(key) && value === "不限")).map(({key,value}) => {
    const bounds = isTimeField(key) && periodBounds(value as InspectionPeriod);
    return bounds ? {key, start: bounds[0], end: bounds[1]} : {key, value};
  });
  if (typeof period !== 'string') filters.push({key:executionField,...period});
  for (const fixed of fixedFilters) {
    if (!filters.some(item=>item.key===fixed.key && item.value===fixed.value && item.start===fixed.start && item.end===fixed.end)) filters.push(fixed);
  }
  return {filters,keyword};
}
