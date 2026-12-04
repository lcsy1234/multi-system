import type { ColumnLayout } from '../types/columnLayout';

export type CellBinding = string | { formula: string };
export type Classification = { conditions?: {key:string;value:string;label:string}[]; parentId: string; parentVersion: number; key: string; value: string; label: string };
export type TemplateDraft = {
  classification?: Classification;
  splitFields?: string[];
  cascadeFields?: string[];
  splitParents?: string[];
  splitSingleFields?: string[];
  actualOnly?: boolean;
  id: string;
  name: string;
  version?: number;
  filename?: string;
  sourceName?: string;
  defaults?: Record<string,string>;
  fieldLabels?: Record<string,string>;
  original: Blob;
  updated: number;
  edits: Record<string, Record<string, string>>;
  bindings?: Record<string, Record<string, CellBinding>>;
  recommendationCache?: Record<string,Record<string,string>>;
  repeats?: Record<string, Record<string, {key:string; value:string}>>;
  filterFields?: string[];
  detailBands?: Record<string,{start:number;end:number}>;
  columnWidths?: Record<string, Record<number, number>>;
  columnLayouts?: Record<string,ColumnLayout>;
  conditions?: Record<string,import('../utils/reportConditions').FormatRule[]>;
};

async function database(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const opening = indexedDB.open("tablehandle-template-library", 1);
    opening.onupgradeneeded = () =>
      opening.result
        .createObjectStore("templates", { keyPath: "id" })
        .createIndex("updated", "updated");
    opening.onsuccess = () => resolve(opening.result);
    opening.onerror = () => reject(opening.error);
  });
}

export async function saveDraft(draft: TemplateDraft) {
  const db = await database();
  try {
    await new Promise<void>((resolve, reject) => {
      const tx = db.transaction("templates", "readwrite");
      tx.oncomplete = () => resolve();
      tx.onabort = () => reject(tx.error);
      tx.objectStore("templates").put(draft);
    });
  } finally {
    db.close();
  }
}

export async function readDraft(id: string): Promise<TemplateDraft> {
  const db = await database();
  try {
    return await new Promise<TemplateDraft>((resolve, reject) => {
      const request = db
        .transaction("templates")
        .objectStore("templates")
        .get(id);
      request.onsuccess = () =>
        request.result ? resolve(request.result) : reject(Error("模板不存在"));
      request.onerror = () => reject(request.error);
    });
  } finally {
    db.close();
  }
}

export async function listDrafts(): Promise<{ id: string; name: string }[]> {
  const db = await database();
  try {
    return await new Promise((resolve, reject) => {
      const items: { id: string; name: string }[] = [];
      const request = db
        .transaction("templates")
        .objectStore("templates")
        .index("updated")
        .openCursor(null, "prev");
      request.onsuccess = () => {
        const cursor = request.result;
        if (!cursor) {
          resolve(items);
          return;
        }
        items.push({ id: cursor.value.id, name: cursor.value.name });
        cursor.continue();
      };
      request.onerror = () => reject(request.error);
    });
  } finally {
    db.close();
  }
}
