import type { ArchiveRow } from '../services/reportLedger';

export const templateTitle = (name: string) => name.replace(/\.xlsx$/i, '');

export function templateNames(name: string, dimensions: string[]) {
  const general = templateTitle(name);
  return { general, classified: dimensions.length ? [general, ...dimensions.map(value => value || '空值')].join('-') : '' };
}

export function savedTemplateNames(row: ArchiveRow) {
  if (row.filters?.templateNames) return row.filters.templateNames;
  const name = row.templateName ?? '';
  const title = templateTitle(row.name);
  const filters = row.filters?.filters ?? [];
  // Older grouped runs appended the split conditions after the user's search conditions.
  let suffix = '';
  for (let i = filters.length - 1; i >= 0; i--) {
    if (filters[i].value === undefined) break;
    const value = (filters[i].value || '空值').replace(/[\\/:*?"<>|]/g, '_');
    suffix = suffix ? value + '-' + suffix : value;
    if (title === templateTitle(name) + '-' + suffix) {
      return templateNames(name, filters.slice(i).map(filter => filter.value ?? ''));
    }
  }
  return templateNames(name, []);
}
