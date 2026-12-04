import type { SourceSelection } from '../types/sourceSelection';
import { fieldPaths, legacyParents, pathChoices } from './splitPaths';

export function groupReportRows(source: SourceSelection, rows: SourceSelection['rows'], keys: string[], cascadeFields?: string[], parents?: string[], actualOnly = false, onFactors?: (counts:number[]) => void) {
  const columns = keys.map(key => {
    const index = source.meta.fields.findIndex(field => field.key === key);
    if (index < 0) throw Error(`巡检数据源缺少拆表字段 ${key}`);
    return index;
  });
  const groups = new Map<string, { dimensions: string[]; rows: SourceSelection['rows'] }>();
  const choices = pathChoices(fieldPaths(keys, parents ?? legacyParents(keys, cascadeFields)));
  const checkLimit = () => { if (groups.size > 12000) throw Error('拆表组合超过单批上限 12000，请缩小数据范围或调整拆表项'); };
  const skuIndex = keys.indexOf('sku_codes');
  for (const row of rows) {
    const dimensions = columns.map(index => row.values[index] ?? '');
    const products = skuIndex < 0 ? [''] : [...new Set(dimensions[skuIndex].split(',').map(value => value.trim()).filter(Boolean))];
    for (const product of products.length ? products : ['']) {
      if (skuIndex >= 0) dimensions[skuIndex] = product;
      if (!actualOnly) choices.observe(dimensions);
      if (!dimensions.every(value => value.trim())) continue;
      const id = JSON.stringify(dimensions);
      const group = groups.get(id);
      if (group) group.rows.push(row);
      else groups.set(id, { dimensions: [...dimensions], rows: [row] });
      checkLimit();
    }
  }
  if (!actualOnly && keys.length) choices.generate(dimensions => {
    const id = JSON.stringify(dimensions);
    if (!groups.has(id)) groups.set(id, { dimensions, rows: [] });
    checkLimit();
  }, onFactors);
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
