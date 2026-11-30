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
