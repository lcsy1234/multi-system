export type SavedWorkbook = { name: string; snapshot: object };

async function store(mode: IDBTransactionMode, book?: SavedWorkbook): Promise<SavedWorkbook | undefined> {
  return new Promise((resolve, reject) => {
    const opening = indexedDB.open('tablehandle-online-reports', 1);
    opening.onupgradeneeded = () => opening.result.createObjectStore('reports');
    opening.onerror = () => reject(opening.error);
    opening.onsuccess = () => {
      const db = opening.result;
      const transaction = db.transaction('reports', mode);
      const reports = transaction.objectStore('reports');
      const operation = book ? reports.put(book, 'latest') : reports.get('latest');
      transaction.oncomplete = () => { db.close(); resolve(book ?? operation.result); };
      transaction.onabort = () => { db.close(); reject(transaction.error); };
    };
  });
}
export const latestWorkbook = () => store('readonly');
export const saveWorkbook = (book: SavedWorkbook) => store('readwrite', book);
