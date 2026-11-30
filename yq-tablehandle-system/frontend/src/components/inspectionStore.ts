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

export async function inspectDate(
  id: string,
  date: string,
  code = "",
): Promise<{ rows: InspectionRecord[]; count: number }> {
  const db = await inspectionDB();
  try {
    return await new Promise((resolve, reject) => {
      const tx = db.transaction("records"),
        index = tx.objectStore("records").index("planned");
      if (code) {
        const record = tx.objectStore("records").get([id, code]);
        tx.oncomplete = () => {
          const rows = record.result?.date === date ? [record.result] : [];
          resolve({ rows, count: rows.length });
        };
        tx.onabort = () => reject(tx.error);
        return;
      }
      const rows = index.getAll([id, date], 20),
        count = index.count([id, date]);
      tx.oncomplete = () => resolve({ rows: rows.result, count: count.result });
      tx.onabort = () => reject(tx.error);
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
        const value = row.values[column.index];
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

export async function inspectFilteredDate(source: SourceMeta, date: string, code: string, keys: string[], values: Record<string, string>, signal: AbortSignal) {
  const db = await inspectionDB();
  try {
    if (signal.aborted) throw new Error("查询已取消");
    const tx = db.transaction("records");
    const abort = () => tx.abort();
    signal.addEventListener("abort", abort);
    try {
      const done = committed(tx);
      const columns = keys.map(key => ({ key, index: source.fields.findIndex(field => field.key === key) }));
      const rows: InspectionRecord[] = [];
      let count = 0;
      const request = tx.objectStore("records").index("planned").openCursor([source.id, date]);
      request.onsuccess = () => {
        const cursor = request.result;
        if (!cursor) return;
        const record: InspectionRecord = cursor.value;
        let matches = !code || record.code === code;
        for (const column of columns) {
          const value = record.values[column.index];
          if (values[column.key] && values[column.key] !== value) matches = false;
        }
        if (matches && ++count <= 20) rows.push(record);
        cursor.continue();
      };
      await done;
      return { rows, count };
    } finally { signal.removeEventListener("abort", abort); }
  } finally { db.close(); }
}
