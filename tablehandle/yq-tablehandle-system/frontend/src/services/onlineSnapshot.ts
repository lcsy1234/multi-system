export type SavedWorkbook = { name: string; snapshot: object };

async function store(mode: IDBTransactionMode, book?: SavedWorkbook, id = 'latest'): Promise<SavedWorkbook | undefined> {
  return new Promise((resolve, reject) => {
    const opening = indexedDB.open('tablehandle-online-reports', 1);
    opening.onupgradeneeded = () => opening.result.createObjectStore('reports');
    opening.onerror = () => reject(opening.error);
    opening.onsuccess = () => {
      const db = opening.result;
      const transaction = db.transaction('reports', mode);
      const reports = transaction.objectStore('reports');
      const operation = reports.get(id);
      if (book) {
        operation.onsuccess = () => {
          if (operation.result && !operation.result.time) reports.put(operation.result, '0-legacy');
          const time = Date.now(), entry = {...book,time};
          reports.put(entry, `${time}-${crypto.randomUUID()}`);
          reports.put(entry,'latest');
        };
      }
      transaction.oncomplete = () => { db.close(); resolve(book ?? operation.result); };
      transaction.onabort = () => { db.close(); reject(transaction.error); };
    };
  });
}
export const latestWorkbook = () => store('readonly');
export const saveWorkbook = (book: SavedWorkbook) => store('readwrite', book);
export const readReport = (id: string) => store('readonly', undefined, id);
export async function listReports(): Promise<{id:string;name:string;time?:number}[]> {
  await latestWorkbook();
  return new Promise((resolve,reject) => {
    const opening = indexedDB.open('tablehandle-online-reports', 1);
    opening.onerror = () => reject(opening.error);
    opening.onsuccess = () => {
      const db = opening.result, tx = db.transaction('reports');
      const rows: {id:string;name:string;time?:number}[] = [];
      const cursor = tx.objectStore('reports').openCursor(null,'prev');
      cursor.onsuccess = () => { const entry = cursor.result; if (entry) { rows.push({id:String(entry.key),name:entry.value.name,time:entry.value.time}); entry.continue(); } };
      tx.oncomplete = () => {db.close(); resolve(rows.length > 1 ? rows.filter(row=>row.id !== 'latest') : rows);};
      tx.onabort = () => {db.close(); reject(tx.error);};
    };
  });
}
