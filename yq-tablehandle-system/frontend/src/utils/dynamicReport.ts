import type { CellBinding, TemplateDraft } from '../services/templateStore';
import { reportRecordLimit as recordColumnLimit, type InspectionRecord } from '../services/inspectionStore';
import type { SourceSelection } from '../types/sourceSelection';
import {recordPrefix} from './recordPrefix';
import { colName, coords, type SheetView } from './templateSheet';


export async function fillDynamicRows(
  sheets: SheetView[],
  draft: TemplateDraft,
  selection: SourceSelection,
  targets: Map<string, Map<string, string>>,
  values: Record<string, Record<string, string>>,
  missing: string[],
  resolve: (field: CellBinding, row: InspectionRecord) => { value?: string; error?: string },
  take=recordColumnLimit,
  onRecords?:(records:InspectionRecord[])=>void,
) {
  const queries = new Map<string, ReturnType<SourceSelection['queryRow']>>();
  const output: SheetView[] = [];
  const notes: string[] = [];
  for (const sheet of sheets) {
    const entries = Object.entries(draft.repeats?.[sheet.name] ?? {});
    if (!entries.length) {
      output.push(sheet);
      continue;
    }
    const rows = sheet.rows.map((row) => ({ ...row, cells: [...row.cells] }));
    const widths = [...sheet.widths];
    const repeatedCells:Record<string,string>={};
    const reserved = new Set(targets.get(sheet.name)?.values());
    const extended = new Map<string, number>();
    for (const [bound, rule] of entries) {
      const address = targets.get(sheet.name)?.get(bound);
      const binding = draft.bindings?.[sheet.name]?.[bound];
      if (!address || !binding) continue;
      const { row, col } = coords(address);
      const anchor = rows[row - 1].cells.find((cell) => cell.address === address)!;
      let records = selection.rows,
        count = selection.count;
      if (rule.key) {
        const signature = JSON.stringify(rule);
        let pending = queries.get(signature);
        if (!pending) {
          const load=(size:number,offset:number)=>selection.queryRow(rule.key,rule.value,size,offset);
          pending=load(Math.min(take,recordColumnLimit),0).then(async page=>({count:page.count,rows:(await recordPrefix(page,take,load)).rows}));
          queries.set(signature, pending);
        }
        ({ rows: records, count } = await pending);
      }
      if (records.length < Math.min(count,take)) throw Error(`${sheet.name} ${address} 明细读取不完整，请重试。`);
      if (count > take)
        notes.push(`${sheet.name} ${address} 命中 ${count} 条，已填前 ${take} 条`);
      if (!count) {
        values[sheet.name][address] = '';
        missing.push(`${sheet.name} ${address}（本行无匹配记录）`);
      }
      const heading = (column: number) => {
        for (let r = row - 2; r >= 0; r--) {
          const cell = sheet.rows[r].cells.find((c) => c.address === colName(column) + (r + 1));
          if (cell) {
            const text = draft.edits[sheet.name]?.[cell.address] ?? cell.text;
            if (text.trim()) return text;
          }
        }
        return '';
      };
      let next = col;
      let append = false;
      const selected=records.slice(0,take);
      onRecords?.(selected);
      for (const [i, record] of selected.entries()) {
        if (i) {
          next++;
          const existing = rows[row - 1].cells.find((cell) => cell.address === colName(next) + row);
          const otherHeading = heading(next);
          if (
            next > sheet.widths.length ||
            !existing ||
            existing.formula ||
            existing.rowSpan ||
            existing.colSpan ||
            (values[sheet.name][existing.address] ?? existing.text).trim() ||
            reserved.has(existing.address) ||
            (otherHeading && otherHeading !== heading(col))
          )
            append = true;
          if (append) {
            const id = col + ':' + i;
            let dest = extended.get(id);
            if (!dest) {
              dest = widths.length + 1;
              if (dest * rows.length > 12000) throw Error('横向填充后工作表超过 12000 格，请减少填报条数');
              extended.set(id, dest);
              widths.push(sheet.widths[col - 1]);
              for (const [r, line] of rows.entries()) {
                const source = sheet.rows[r].cells.find((c) => c.address === colName(col) + (r + 1));
                const newAddress = colName(dest) + (r + 1);
                line.cells.push({
                  address: newAddress,
                  text: '',
                  formula: false,
                  style: source?.style ?? {},
                  styleSource: source?.address,
                });
                if (source?.address === bound && coords(bound).row < row)
                  values[sheet.name][newAddress] = draft.edits[sheet.name]?.[bound] ?? source.text;
              }
            }
            next = dest;
          }
        }
        const dest = colName(next) + row;
        if(dest!==address) repeatedCells[dest]=address;
        const result = resolve(binding, record);
        const template = draft.edits[sheet.name]?.[address] ?? anchor.text;
        values[sheet.name][dest] = template.includes('{')
          ? template.replace(/\{[^{}]+\}/, () => result.value ?? '')
          : (result.value ?? '');
        if (!result.value) missing.push(`${sheet.name} ${dest}`);
      }
    }
    output.push({ ...sheet, rows, widths, repeatedCells,lastColumn: colName(widths.length) });
  }
  return { sheets: output, notes };
}
