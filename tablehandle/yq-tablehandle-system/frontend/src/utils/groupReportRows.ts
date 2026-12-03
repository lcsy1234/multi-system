import type { SourceSelection } from '../types/sourceSelection';

export function groupReportRows(source: SourceSelection, rows: SourceSelection['rows'], keys: string[]) {
  const columns = keys.map(key => {
    const index = source.meta.fields.findIndex(field => field.key === key);
    if (index < 0) throw Error(`巡检数据源缺少拆表字段 ${key}`);
    return index;
  });
  const groups = new Map<string, { dimensions: string[]; rows: SourceSelection['rows'] }>();
  for (const row of rows) {
    const dimensions = columns.map(index => row.values[index] ?? '');
    const id = JSON.stringify(dimensions);
    const group = groups.get(id);
    if (group) group.rows.push(row);
    else groups.set(id, { dimensions, rows: [row] });
  }
  return Array.from(groups.values(), ({ dimensions, rows }) => {
    const filters = keys.map((key, i) => ({key, value: dimensions[i]}));
    const page = (records: typeof rows, size = records.length, offset = 0) =>
      ({count: records.length, rows: records.slice(offset, offset + size)});
    const selection: SourceSelection = {
      ...source, rows, count: rows.length, row: rows[0], query: undefined,
      appliedQuery: { keyword: source.appliedQuery?.keyword ?? '',
        filters: [...(source.appliedQuery?.filters ?? []), ...filters] },
      loadRows: async (size, offset) => page(rows, size, offset),
      queryRow: async (key, value, size, offset) => {
        const index = source.meta.fields.findIndex(field => field.key === key);
        return page(rows.filter(row => row.values[index] === value), size, offset);
      },
    };
    return { dimensions, selection };
  });
}
