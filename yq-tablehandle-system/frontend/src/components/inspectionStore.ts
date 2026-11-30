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

export function inspectionDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const opening = indexedDB.open("tablehandle-inspections", 1);
    opening.onupgradeneeded = () => {
      const records = opening.result.createObjectStore("records", {
        keyPath: ["source", "code"],
      });
      records.createIndex("planned", ["source", "date"]);
      opening.result.createObjectStore("settings");
    };
    opening.onsuccess = () => resolve(opening.result);
    opening.onerror = () => reject(opening.error);
  });
}

export function committed(tx: IDBTransaction): Promise<void> {
  return new Promise((resolve, reject) => {
    tx.oncomplete = () => resolve();
    tx.onabort = () => reject(tx.error || Error("数据导入失败"));
  });
}

export function sourceRange(id: string) {
  return IDBKeyRange.bound([id], [id, []]);
}

export async function recoverImport(db: IDBDatabase, next?: string) {
  const tx = db.transaction(["settings", "records"], "readwrite"),
    done = committed(tx),
    settings = tx.objectStore("settings");
  const previous = settings.get("pending");
  previous.onsuccess = () => {
    if (previous.result)
      tx.objectStore("records").delete(sourceRange(previous.result));
    if (next) settings.put(next, "pending");
    else settings.delete("pending");
  };
  await done;
}

export async function currentSource(): Promise<SourceMeta | undefined> {
  const db = await inspectionDB();
  try {
    await navigator.locks.request(
      "tablehandle-inspection-import",
      { ifAvailable: true },
      async (lock) => {
        if (lock) await recoverImport(db);
      },
    );
    return await new Promise((resolve, reject) => {
      const request = db
        .transaction("settings")
        .objectStore("settings")
        .get("active");
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => reject(request.error);
    });
  } finally {
    db.close();
  }
}

export type FilterChoice = { value: string; label: string };

export async function readFilterChoices(source: SourceMeta, keys: string[], signal: AbortSignal): Promise<Record<string, FilterChoice[]>> {
  const columns = keys.map(key => {
    const pair = key.endsWith("_name") ? key.replace(/_name$/, "_code") : key.endsWith("_code") ? key.replace(/_code$/, "_name") : "";
    return { key, index: source.fields.findIndex(field => field.key === key), pair: source.fields.findIndex(field => field.key === pair), entries: new Map<string, Set<string>>() };
  });
  const db = await inspectionDB();
  try {
    let range = sourceRange(source.id);
    while (!signal.aborted) {
      const tx = db.transaction("records");
      const page = tx.objectStore("records").getAll(range, 256);
      await committed(tx);
      const rows: InspectionRecord[] = page.result;
      for (const row of rows) for (const column of columns) {
        const value = column.key === "plan_start_time" ? row.date : row.values[column.index];
        if (!value) continue;
        if (!column.entries.has(value)) column.entries.set(value, new Set());
        const paired = row.values[column.pair];
        if (paired && paired !== value) column.entries.get(value)!.add(paired);
      }
      if (rows.length < 256) break;
      range = IDBKeyRange.bound([source.id, rows[rows.length - 1].code], [source.id, []], true);
    }
    return Object.fromEntries(columns.map(column => [column.key, Array.from(column.entries, ([value, aliases]) => ({ value, label: aliases.size ? `${value}（${Array.from(aliases).join("、")}）` : value }))]));
  } finally { db.close(); }
}

export type InspectionPeriod = "不限" | "当天" | "本周" | "本月" | "本年";

function periodBounds(period: InspectionPeriod) {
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

export async function inspectRecords(source: SourceMeta, period: InspectionPeriod, keys: string[], values: Record<string, string>, signal: AbortSignal) {
  const db = await inspectionDB();
  try {
    if (signal.aborted) throw new Error("查询已取消");
    const columns = keys.filter(key => values[key]).map(key => ({ key, index: source.fields.findIndex(field => field.key === key) }));
    const bounds = periodBounds(period);
    if (!columns.length) {
      const tx = db.transaction("records");
      const store = tx.objectStore("records");
      const reader = bounds ? store.index("planned") : store;
      const range = bounds ? IDBKeyRange.bound([source.id, bounds[0]], [source.id, bounds[1]], false, true) : sourceRange(source.id);
      const sample = reader.getAll(range, 20);
      const total = reader.count(range);
      await committed(tx);
      return { rows: sample.result as InspectionRecord[], count: total.result };
    }
    const rows: InspectionRecord[] = [];
    let count = 0;
    let range = sourceRange(source.id);
    while (!signal.aborted) {
      const tx = db.transaction("records");
      const page = tx.objectStore("records").getAll(range, 256);
      await committed(tx);
      const batch: InspectionRecord[] = page.result;
      for (const record of batch) {
        if (bounds && (record.date < bounds[0] || record.date >= bounds[1])) continue;
        if (columns.every(({ key, index }) => values[key] === (key === "plan_start_time" ? record.date : record.values[index]))) {
          count++;
          if (rows.length < 20) rows.push(record);
        }
      }
      if (batch.length < 256) return { rows, count };
      range = IDBKeyRange.bound([source.id, batch[batch.length - 1].code], [source.id, []], true);
    }
    throw new Error("查询已取消");
  } finally { db.close(); }
}
