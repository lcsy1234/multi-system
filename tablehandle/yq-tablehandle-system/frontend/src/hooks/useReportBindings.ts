import { useMemo } from "react";
import { compileFormula } from "../utils/bindingFormula";
import { bindingTargets, templateFieldName, type SheetView } from "../utils/templateSheet";
import type { TemplateDraft, CellBinding } from "../services/templateStore";
import { displayValue, type SourceMeta } from "../services/inspectionStore";
import type { SourceSelection } from "../types/sourceSelection";

export function useReportBindings(sheets: SheetView[], draft: TemplateDraft | undefined, selection: SourceSelection | undefined, source: SourceMeta | undefined) {
  function resolveBinding(item: CellBinding, row = selection?.row): { value?: string; error?: string; invalid?: boolean } {
    const position = (key: string) => source?.fields.findIndex(field => field.key === key) ?? -1;
    let parsed;
    try {
      if (typeof item !== "string") parsed = compileFormula(item.formula);
      for (const key of parsed?.fields ?? [item as string]) {
        if (source && position(key) < 0) throw Error(`数据源中没有字段 ${key}`);
      }
    } catch (error) { return { error: (error as Error).message, invalid: true }; }
    if (!row) return {};
    const read = (key: string) => {
      const value = row.values[position(key)];
      if (!value?.trim()) throw Error(`${key} 字段为空，请核对`);
      return displayValue(key, value);
    };
    try { return { value: String(parsed ? parsed.evaluate(read) : read(item as string)) }; }
    catch (error) { return { error: (error as Error).message }; }
  }
  const targets = useMemo(() => new Map(sheets.map(sheet => [sheet.name, bindingTargets(sheet, Object.keys(draft?.bindings?.[sheet.name] ?? {}), draft?.edits[sheet.name])])), [draft, sheets]);
  const previewBindings = useMemo(() => sheets.flatMap(sheet => {
    const fields = draft?.bindings?.[sheet.name] ?? {};
    const edits = draft?.edits[sheet.name];
    return sheet.rows.flatMap(row => row.cells.flatMap(cell => {
      const item = fields[cell.address];
      if (!item) return [];
      const keys = typeof item === "string" ? [item] : compileFormula(item.formula).fields;
      const label = templateFieldName(sheet, cell.address, edits?.[cell.address] ?? cell.text, edits, true);
      const address = targets.get(sheet.name)?.get(cell.address) ?? cell.address;
      return keys.map(key => ({key, field: label, location: `${sheet.name} · ${address}`}));
    }));
  }), [draft, sheets, targets]);
  function filled(sheet: SheetView, row = selection?.row) {
    const values = { ...draft?.edits[sheet.name] },
      missing: string[] = [];
    for (const [bound, field] of Object.entries(
      draft?.bindings?.[sheet.name] || {},
    )) {
      if (draft?.repeats?.[sheet.name]?.[bound]) continue;
      const address = targets.get(sheet.name)?.get(bound);
      if (!address) { missing.push(`${sheet.name} ${bound}（没有可填写的目标格）`); continue; }
      if (address !== bound && targets.get(sheet.name)?.get(address) === address) continue;
      const resolved = resolveBinding(field, row);
      const result = resolved.value ?? "";
      const template =
        values[address] ??
        sheet.rows
          .flatMap((row) => row.cells)
          .find((cell) => cell.address === address)?.text ??
        "";
      values[address] = /\{[^{}]+\}/.test(template)
        ? template.replace(/\{[^{}]+\}/, () => result)
        : result;
      if (result === "") missing.push(`${sheet.name} ${address}${resolved.error ? `（${resolved.error}）` : ""}`);
    }
    return { values, missing };
  }
  const slots = useMemo(() => sheets.flatMap(sheet => {
    const assigned = new Set(targets.get(sheet.name)?.values());
    return sheet.rows.flatMap(row => row.cells.flatMap(cell => {
    if (cell.formula || assigned.has(cell.address)) return [];
    const text = draft?.edits[sheet.name]?.[cell.address] ?? cell.text;
    return Array.from(text.matchAll(/\{[^{}]+\}/g), match => ({ sheet: sheet.name, address: cell.address, text,
      label: `${sheet.name} ${templateFieldName(sheet, cell.address, text, draft?.edits[sheet.name])} ${match[0]}` }));
  })); }), [sheets, draft, targets]);
  return {resolveBinding, targets, previewBindings, filled, slots};
}
