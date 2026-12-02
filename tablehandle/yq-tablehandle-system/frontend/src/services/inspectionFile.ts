import type { SourceMeta } from './inspectionStore';

const table = 'ads_inspection_task_detail';
export const inspectionApiOrigin = document.documentElement.dataset.inspectionApiOrigin || '';
export const filePreview = !inspectionApiOrigin && document.documentElement.hasAttribute('data-workbench-preview');
type Filter = { key: string; value?: string; start?: string; end?: string };
type Rows = (string | number)[][];

export async function openInspectionFile(file: File) {
  const worker = new Worker(new URL('./sqljs-1.13.0/worker.sql-wasm.js', document.baseURI));
  let sequence = 0;
  let failed = false;
  const pending = new Map<number, {resolve: (rows: Rows) => void; reject: (reason: Error) => void}>();
  worker.onmessage = ({data}) => {
    const task = pending.get(data.id);
    if (!task) return;
    pending.delete(data.id);
    if (data.error) task.reject(new Error(data.error));
    else task.resolve(data.results?.[0]?.values ?? []);
  };
  worker.onerror = () => {
    failed = true;
    for (const task of pending.values()) task.reject(new Error('数据库读取组件加载失败，请刷新后重试'));
    pending.clear();
  };
  function run(message: object, transfer: Transferable[] = []) {
    return new Promise<Rows>((resolve, reject) => {
      if (failed) { reject(new Error('数据库读取组件不可用')); return; }
      const id = ++sequence;
      pending.set(id, {resolve, reject});
      worker.postMessage({...message, id}, transfer);
    });
  }
  const sql = (statement: string, params: string[] = []) => run({action: 'exec', sql: statement, params});
  try {
    const buffer = await file.arrayBuffer();
    await run({action: 'open', buffer}, [buffer]);
    await sql('PRAGMA trusted_schema=OFF; PRAGMA query_only=ON');
    const fields = (await sql('SELECT key,label FROM fields ORDER BY rowid')).map(([key,label]) => ({key:String(key),label:String(label)}));
    const keys = fields.map(field => field.key);
    if (!keys.includes('task_code') || !keys.includes('task_name') || !keys.includes('first_exec_time') || keys.some(key => !/^[a-z][a-z0-9_]*$/.test(key))) throw Error('巡检字段不完整');
    function column(key: string) {
      if (!keys.includes(key)) throw Error('未知的巡检筛选字段');
      return `"${key}"`;
    }
    const columns = keys.map(key => `${table}.${column(key)}`).join(',');
    await sql(`SELECT ${columns} FROM ${table} LIMIT 0`);
    const [[count]] = await sql(`SELECT COUNT(*) FROM ${table}`);
    const meta: SourceMeta = {id:table, name:file.name, fields, count:Number(count)};
    return {meta, async query(filters: Filter[], word: string, limit = 20, offset = 0) {
      if (!Number.isInteger(limit) || limit < 1 || limit > 100) throw Error('每次最多读取 100 条明细');
      const conditions: string[] = [];
      const params: string[] = [];
      for (const filter of filters) {
        const col = column(filter.key);
        if (filter.start && filter.end) {
          conditions.push(`${col} >= ? AND ${col} < ?`); params.push(filter.start, filter.end);
        } else { conditions.push(`${col} = ?`); params.push(filter.value ?? ''); }
      }
      if (word.trim()) {
        conditions.push('(instr(lower(task_code),lower(?))>0 OR instr(lower(task_name),lower(?))>0)'); params.push(word.trim(),word.trim());
      }
      const from = ` FROM ${table}` + (conditions.length ? ` WHERE ${conditions.join(' AND ')}` : '');
      const total = conditions.length ? Number((await sql('SELECT COUNT(*)'+from,params))[0][0]) : meta.count;
      const rows = (await sql(`SELECT ${columns}${from} ORDER BY task_code, rowid LIMIT ? OFFSET ?`,[...params,String(limit),String(offset)])).map(row => ({source:table, code:String(row[keys.indexOf('task_code')]), date:String(row[keys.indexOf('first_exec_time')]).split(' ')[0], values:row.map(value=>String(value ?? ''))}));
      return {count:total,rows};
    }, async choices(requested: string[], word: string) {
      const entries = await Promise.all(requested.map(async key => {
        const col = column(key);
        const pair = key.endsWith('_code') ? key.slice(0,-5)+'_name' : key.endsWith('_name') ? key.slice(0,-5)+'_code' : '';
        const alias = keys.includes(pair) ? column(pair) : "''";
        const search = word.trim() ? ` AND (instr(lower(${col}),lower(?))>0 OR instr(lower(${alias}),lower(?))>0)` : '';
        const rows = await sql(`SELECT DISTINCT ${col},${alias} FROM ${table} WHERE ${col} != ''${search} ORDER BY 1,2 LIMIT 200`,search ? [word.trim(),word.trim()] : []);
        return [key, rows.map(([value,label]) => ({value:String(value),label:label && label !== value ? `${value}（${label}）` : String(value)}))] as const;
      }));
      return Object.fromEntries(entries);
    }};
  } catch (error) { worker.terminate(); throw error; }
}
