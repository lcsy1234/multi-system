import { useContext, useEffect, useMemo, useRef, useState } from 'react';
import { RequestContext } from '../service';
import { FETCH_URLS } from '../config.url.tablehandle';
import { bindingTargets, coords, type SheetView } from '../utils/templateSheet';
import type { SourceMeta } from '../services/inspectionStore';

// Equal column headings share one model decision across repeated rows.
export function recommendationLabels(sheet: SheetView, edits?: Record<string, string>) {
  const labels: Record<string, string[]> = {};
  const headings = new Map<number, string>();
  for (const row of sheet.rows) {
    let left = '';
    for (const cell of row.cells) {
      const text = (edits?.[cell.address] ?? cell.text).trim();
      const { col } = coords(cell.address);
      const tokens = text.match(/\{[^{}]+\}/g);
      if (cell.formula) continue;
      if (text && !tokens) {
        left = text;
        for (let i = 0; i < (cell.colSpan ?? 1); i++) headings.set(col + i, text);
      }
      const heading = headings.get(col) || left;
      if (tokens) {
        const caption = text.replace(/\{[^{}]+\}/g, '').trim().replace(/[：:]$/, '').trim();
        labels[cell.address] = tokens.map((token) => [caption || heading, token].filter(Boolean).join(' '));
      }
      else if (heading) labels[cell.address] = [heading];
    }
  }
  const targets = bindingTargets(sheet, Object.keys(labels), edits);
  return Object.fromEntries(Object.entries(labels).filter(([address]) => targets.has(address)));
}

type Result = { status: 'pending' | 'ready' | 'error'; mapping: Record<string, string> };
export function useBindingRecommendations(
  enabled: boolean,
  sheet: SheetView | undefined,
  edits: Record<string, string> | undefined,
  source: SourceMeta | undefined,
  templateId?: string,
  saved?: Record<string, Record<string, string>>,
) {
  const request = useContext(RequestContext);
  const labels = useMemo(() => (sheet ? recommendationLabels(sheet, edits) : {}), [sheet, edits]);
  const cache = useRef(new Map<string, Result>());
  const [, refresh] = useState(0);
  const keyFor = (name: string, candidates: Record<string, string[]>) =>
    JSON.stringify([templateId, name, source?.id, source?.fields, [...new Set(Object.values(candidates).flat())]]);
  const key = keyFor(sheet?.name ?? '', labels);
  const restored = useMemo(
    () => (saved?.[key] ? { status: 'ready' as const, mapping: saved[key] } : undefined),
    [saved, key],
  );
  const ignoredSaved = useRef(new Set<string>());
  const entry = cache.current.get(key) ?? (ignoredSaved.current.has(key) ? undefined : restored);
  useEffect(() => {
    if (!enabled || !source || !sheet || entry || !Object.keys(labels).length) return;
    const names = [...new Set(Object.values(labels).flat())];
    cache.current.set(key, { status: 'pending', mapping: {} });
    refresh((n) => n + 1);
    const controller = new AbortController();
    const timer = window.setTimeout(() => controller.abort(), 60000);
    request<Record<string, string>>(
      FETCH_URLS.inspectionMapping,
      {
        fields: source.fields,
        slots: Object.fromEntries(names.map((name, i) => [i, name])),
      },
      controller.signal,
    )
      .then((result) => {
        const allowed = new Set(source.fields.map((field) => field.key));
        const mapping = Object.fromEntries(
          names.flatMap((name, i) => (allowed.has(result[i]) ? [[name, result[i]]] : [])),
        );
        cache.current.set(key, { status: 'ready', mapping });
      })
      .catch(() => cache.current.set(key, { status: 'error', mapping: {} }))
      .finally(() => {
        clearTimeout(timer);
        refresh((n) => n + 1);
      });
  }, [key, entry, enabled, source, sheet, labels, request]);
  return {
    labels,
    entry,
    retry: () => {
      // A manual retry must also supersede a result restored from the saved template.
      ignoredSaved.current.add(key);
      cache.current.delete(key);
      refresh((n) => n + 1);
    },
    mappingFor: (name: string, candidates: Record<string, string[]>) =>
      cache.current.get(keyFor(name, candidates))?.mapping ?? saved?.[keyFor(name, candidates)] ?? {},
    snapshot: () =>
      Object.fromEntries([
        ...Object.entries(saved ?? {}),
        ...Array.from(cache.current)
          .filter(([key, result]) => JSON.parse(key)[0] === templateId && result.status === 'ready')
          .map(([key, result]) => [key, result.mapping]),
      ]),
  };
}
