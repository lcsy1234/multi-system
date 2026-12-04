import type { JsonRequest } from '../service';
import { FETCH_URLS } from '../config.url.tablehandle';
import type { ColumnLayout } from '../types/columnLayout';
import type { InspectionRecord, SourceField } from './inspectionStore';
import { displayValue } from './inspectionStore';
import type { SheetView } from '../utils/templateSheet';
import type { SourceSelection } from '../types/sourceSelection';
import type { FormatRule } from '../utils/reportConditions';

import type { RuleSheet } from "../utils/automationSheets";

export async function generateColumnWorkbook(request: JsonRequest, original: Blob, sheets: SheetView[], layouts: Record<string, ColumnLayout>, fields: SourceField[], records: InspectionRecord[], source?: Pick<SourceSelection,'query'|'count'>, conditions?: Record<string, FormatRule[]>, hybrid: Record<string, RuleSheet> = {}): Promise<Blob> {
  const form = new FormData();
  form.append('file', original, 'template.xlsx');
  const upload = await request<unknown>(FETCH_URLS.uploads, form);
  if (!upload || typeof upload !== 'object' || !('id' in upload) || typeof upload.id !== 'string') throw Error('模板上传响应无效');
  const result = await request<unknown>(FETCH_URLS.columnReports, {
    id: upload.id,
    sheets: sheets.filter(sheet => layouts[sheet.name]).map(sheet => hybrid[sheet.name] ?? ({ name: sheet.name, rule: layouts[sheet.name], width: sheet.widths.length, height: sheet.rows.length,
      conditions: layouts[sheet.name].mode === 'block' ? conditions?.[sheet.name] : undefined })),
    fields: fields.map(field => field.key),
    query: source?.query,
    expectedCount: source?.count,
    take: records.length,
    records: source?.query ? undefined : records.map(record => Object.fromEntries(fields.map((field, index) => [field.key, displayValue(field.key, record.values[index] ?? '')]))),
  });
  if (!result || typeof result !== 'object' || !('workbook' in result) || typeof result.workbook !== 'string') throw Error('表单生成响应无效');
  const bytes = Uint8Array.from(atob(result.workbook), character => character.charCodeAt(0));
  return new Blob([bytes], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' });
}
