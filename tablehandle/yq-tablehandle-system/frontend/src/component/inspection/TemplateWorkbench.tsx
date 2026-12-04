import { templateNames } from '../../utils/reportTemplateNames';
import GroupReportTabs from './GroupReportTabs';
import { groupReportRows } from '../../utils/groupReportRows';
import { automationSheets } from '../../utils/automationSheets';
import { useContext, useEffect, useMemo, useRef, useState } from 'react';
import { RequestContext } from '../../service';
import { FETCH_URLS } from '../../config.url.tablehandle';
import ArchiveTable from './ArchiveTable';
import ClassifyTemplate from './ClassifyTemplate';
import { withClassificationHeaders } from '../../utils/classificationDraft';
import { persistTemplate, loadTemplate, refreshClassification } from '../../services/reportLedger';
import { generateColumnWorkbook } from '../../services/columnReport';
import { deleteBlankColumn } from '../../services/templateColumns';
import { recommendationLabels } from '../../hooks/useBindingRecommendations';
import {
  displayValue,
  executionField,
  reportRecordLimit,
  sourceDay,
  type SourceMeta,
} from '../../services/inspectionStore';
import { fillDynamicRows } from '../../utils/dynamicReport';
import { detailRowNumber, fillDetailRows } from '../../utils/inspectionDetailRows';
import { inspectionMatrix, matrixSlot, fillInspectionMatrix } from '../../utils/inspectionMatrix';
import styles from './TemplateWorkbench.module.less';
import { Button, Modal, Select, Space } from 'antd';
import {
  bindingTargets,
  normalizeReportMarker,
  coords,
  colName,
  exportWorkbook,
  openSheets,
  templateFieldName,
  type SheetView,
} from '../../utils/templateSheet';
import { listDrafts, readDraft, saveDraft, type TemplateDraft } from '../../services/templateStore';
import InspectionChat from './InspectionChat';
import FormulaEditor from './FormulaEditor';
import Sheet from './Sheet';
import { downloadFile } from '../../utils/download';
import ReportEditor from './ReportEditor';
import type { GeneratedReport } from '../../types/inspectionReport';
import { useReportBindings } from '../../hooks/useReportBindings';
import type { SourceSelection } from '../../types/sourceSelection';
import InspectionSource from './InspectionSource';
import MappingSuggestions from './MappingSuggestions';
import DetailBandSettings from './DetailBandSettings';
import { recordPrefix } from '../../utils/recordPrefix';
import OnlineWorkbook, { type TemplateEditorHandle, type WorkbookCellEdit } from './OnlineWorkbook';
import ConditionPanel, { type ConditionSample } from './ConditionPanel';
import FieldSamples from './FieldSamples';
import { expandConditions } from '../../utils/reportConditions';
import ColumnLayoutSettings from './ColumnLayoutSettings';
import { renderColumnLayout } from '../../utils/columnLayout';
import { columnConditionSample } from '../../utils/columnConditionSample';
import type { ReportSection } from '../../pages/online-report';

export default function TemplateWorkbench({
  online = false,
  section,
  onSection,
}: {
  online?: boolean;
  section?: ReportSection;
  onSection?: (section: ReportSection) => void;
}) {
  const request = useContext(RequestContext);
  const [chatOpen, setChatOpen] = useState(false);
  const [repeat, setRepeat] = useState(false);
  const [rowKey, setRowKey] = useState('');
  const [rowValue, setRowValue] = useState('');
  const [sourceMeta, setSourceMeta] = useState<SourceMeta>();
  const [selection, setSelection] = useState<SourceSelection>();
  const [binding, setBinding] = useState('');
  const formulaRecommendations = useRef(new Map<string, Promise<string>>());
  const [formula, setFormula] = useState('');
  const [previewMode, setPreviewMode] = useState<'draft' | 'compare' | 'bindings' | 'conditions'>('draft');
  const [conditionRange, setConditionRange] = useState('A1');
  const compare = previewMode === 'compare';
  const showBindings = previewMode === 'bindings';
  const [showData, setShowData] = useState(false);
  const canPreviewData = showBindings || previewMode === 'conditions';
  async function switchMode(mode: typeof previewMode) {
    if (!leaveCell()) return;
    try {
      await templateEditor.current?.flush();
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '无法同步模板，请重试。');
      return;
    }
    setShowData(false);
    setPreviewMode(mode);
  }
  type Output = GeneratedReport & {
    dimensions?: string[];
    count: number;
    query?: SourceSelection['appliedQuery'];
    meta: { id: string; filled: number; factories: string[]; lines: string[] };
  };
  const [outputs, setOutputs] = useState<Output[]>();
  const [activeGroup, setActiveGroup] = useState(0);
  const report = outputs?.[activeGroup];
  const generation = useRef(0);
  useEffect(() => () => outputs?.forEach((item) => URL.revokeObjectURL(item.url)), [outputs]);
  const [reportIndex, setReportIndex] = useState(0);
  const [library, setLibrary] = useState<{ id: string; name: string }[]>([]);
  const [draft, setDraft] = useState<TemplateDraft>();
  const activeDraft = useRef(draft);
  activeDraft.current = draft;
  const inlineDraft = useRef<TemplateDraft>();
  const templateEditor = useRef<TemplateEditorHandle>(null);
  const [generating, setGenerating] = useState(false);
  const [take, setTake] = useState<number | null>(reportRecordLimit);
  const [configuringColumns, setConfiguringColumns] = useState(false);
  const [accepted, setAccepted] = useState(false);

  const [classifying, setClassifying] = useState(false);
  const [categoryPreview, setCategoryPreview] = useState<Blob>();
  const [classificationParent, setClassificationParent] = useState('');
  const [sessionLayouts, setSessionLayouts] = useState<TemplateDraft['columnLayouts']>();
  const [reportError, setReportError] = useState('');
  const resultPanel = useRef<HTMLElement>(null);
  useEffect(() => {
    generation.current++;
    setOutputs(undefined);
    setAccepted(false);
    setReportError('');
  }, [selection, draft, take, sessionLayouts]);
  useEffect(() => {
    if (report) resultPanel.current?.scrollIntoView({ block: 'start' });
  }, [report]);
  const [originalSheets, setSheets] = useState<SheetView[]>([]);
  const sheets = useMemo(
    () =>
      originalSheets.map((sheet) => {
        const widths = draft?.columnWidths?.[sheet.name];
        return widths
          ? {
              ...sheet,
              widths: sheet.widths.map((width, index) => widths[index + 1] ?? width),
            }
          : sheet;
      }),
    [originalSheets, draft?.columnWidths],
  );
  const [previewFile, setPreviewFile] = useState<Blob>();
  const [previewError, setPreviewError] = useState('');
  useEffect(() => {
    if (draft && draft === inlineDraft.current && online && previewMode === 'draft' && previewFile) return;
    let active = true;
    setPreviewError('');
    setPreviewFile(undefined);
    if (online && draft && previewMode === 'draft') {
      if (
        !draft.columnWidths &&
        !Object.values(draft.edits).some((edits) => Object.keys(edits).length) &&
        !Object.values(draft.conditions ?? {}).some((rules) => rules.length)
      )
        setPreviewFile(draft.original);
      else
        exportWorkbook(
          draft.original,
          sheets.map((sheet) => ({
            ...sheet,
            conditions: draft.conditions?.[sheet.name],
          })),
          {},
          draft.edits,
          draft.columnWidths,
        ).then(
          (file) => {
            if (active) setPreviewFile(file);
          },
          (error) => {
            if (active) setPreviewError(String(error));
          },
        );
    }
    return () => {
      active = false;
    };
  }, [draft, sheets, online, previewMode]);
  const [index, setIndex] = useState(0),
    [busy, setBusy] = useState(true),
    [dirty, setDirty] = useState(false);
  const [edit, setEdit] = useState<{ address: string; text: string }>(),
    [notice, setNotice] = useState('');
  const [columnToDelete, setColumnToDelete] = useState<{
    sheet: string;
    column: string;
  }>();
  const [columnError, setColumnError] = useState('');
  async function display(next: TemplateDraft) {
    const parsed = await openSheets(next.original);
    setCategoryPreview(undefined);
    setSheets(parsed);
    setDraft(next);
    setSessionLayouts(undefined);
    setIndex(0);
    setPreviewMode('draft');
    setShowData(false);
    generation.current++;
    setOutputs(undefined);
    setEdit(undefined);
    setDirty(false);
  }
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setNotice('');
    try {
      await action();
    } catch (error) {
      setNotice(error instanceof Error ? error.message : '操作失败，请重试');
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void run(async () => {
      if (online) return;
      const items = await listDrafts();
      setLibrary(items);
      if (items.length) await display(await readDraft(items[0].id));
    });
  }, []);
  function maySwitch() {
    return (!dirty && !edit) || window.confirm('放弃尚未保存的修改？');
  }
  async function storeDraft(next: TemplateDraft) {
    if (!online) {
      await saveDraft(next);
      setLibrary(await listDrafts());
      return next;
    }
    return persistTemplate(request, {
      ...next,
      fieldLabels: sourceMeta
        ? Object.fromEntries(sourceMeta.fields.map((field) => [field.key, field.label]))
        : next.fieldLabels,
    });
  }
  async function registerReport(item: Output) {
    if (!draft?.version || dirty || !selection) throw Error('请先保存当前模板，再保存报表');
    const { id, filled, factories, lines } = item.meta;
    const classification = draft.classification;
    const names = classification
      ? templateNames(
          (await request<{ name: string }>(`${FETCH_URLS.templates}/${encodeURIComponent(classification.parentId)}`))
            .name,
          (classification.conditions ?? [classification]).map((part) => part.label || part.value),
        )
      : templateNames(draft.name, item.dimensions ?? []);
    await request(FETCH_URLS.runs, {
      id,
      filled,
      name: item.name,
      templateId: draft.id,
      version: draft.version,
      source: selection.meta.name,
      take: item.dimensions ? item.count : matrixMode || detailMode || dynamic ? take : null,
      filters: {
        ...item.query,
        templateNames: names,
        factories,
        lines,
        sourceId: selection.meta.id,
        labels: Object.fromEntries(selection.meta.fields.map((field) => [field.key, field.label])),
        record: item.dimensions ? undefined : selection.row?.code,
      },
    });
  }
  async function adopt() {
    if (!report) return;
    const version = generation.current;
    await registerReport(report);
    if (version === generation.current) setAccepted(true);
  }
  function leaveCell() {
    if (edit && !window.confirm('放弃当前单元格尚未确认的修改？')) return false;
    setEdit(undefined);
    return true;
  }
  const view = sheets[index];
  function applyTemplateEdits(edits: WorkbookCellEdit[]) {
    const current = activeDraft.current;
    if (!draft || current?.id !== draft.id) return;
    const nextEdits = { ...current.edits };
    const editedSheets = new Set<string>();
    for (const { sheet, address, value } of edits) {
      if (!editedSheets.has(sheet)) {
        nextEdits[sheet] = { ...nextEdits[sheet] };
        editedSheets.add(sheet);
      }
      const text = value === null ? '' : String(value);
      const original = sheets
        .find((view) => view.name === sheet)
        ?.rows[coords(address).row - 1]?.cells.find((cell) => cell.address === address);
      if ((original?.text ?? '') === text) delete nextEdits[sheet][address];
      else nextEdits[sheet][address] = text;
    }
    const next = { ...current, edits: nextEdits };
    activeDraft.current = next;
    inlineDraft.current = next;
    setDraft(next);
    setDirty(true);
  }
  function confirmColumnDeletion(sheet: string, column: string) {
    setColumnError('');
    setColumnToDelete({ sheet, column });
  }
  function applyTemplateWidths(sheet: string, widths: Record<number, number>) {
    const current = activeDraft.current;
    if (!draft || current?.id !== draft.id || !Object.keys(widths).length) return;
    const next = {
      ...current,
      columnWidths: {
        ...current.columnWidths,
        [sheet]: { ...current.columnWidths?.[sheet], ...widths },
      },
    };
    activeDraft.current = next;
    inlineDraft.current = next;
    setDraft(next);
    setDirty(true);
  }
  async function deleteColumn() {
    if (!draft || !columnToDelete) return;
    const sheetIndex = sheets.findIndex((sheet) => sheet.name === columnToDelete.sheet);
    const sheet = sheets[sheetIndex];
    if (!sheet) return;
    setBusy(true);
    setColumnError('');
    try {
      await templateEditor.current?.flush();
      const next = await deleteBlankColumn(request, activeDraft.current ?? draft, sheet, columnToDelete.column);
      await display(next);
      setIndex(sheetIndex);
      setDirty(true);
      setColumnToDelete(undefined);
      setNotice(`已删除 ${sheet.name} 的 ${columnToDelete.column.trim().toUpperCase()} 列，请保存模板。`);
    } catch (error) {
      setColumnError(error instanceof Error ? error.message : '删除失败，请重试。');
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => setConditionRange('A1'), [view?.name, draft?.id]);
  const layouts = online ? (sessionLayouts ?? draft?.columnLayouts) : undefined;
  const matrices = useMemo(
    () =>
      new Map(
        sheets.map((sheet) => [
          sheet.name,
          layouts?.[sheet.name] ? undefined : inspectionMatrix(sheet, draft?.edits[sheet.name]),
        ]),
      ),
    [sheets, draft?.edits, layouts],
  );
  const matrix = view && matrices.get(view.name);
  const matrixMode = [...matrices.values()].some(Boolean) || !!Object.keys(layouts ?? {}).length;
  const bands = online ? draft?.detailBands : undefined;
  const detailRows = useMemo(
    () =>
      new Map(
        sheets.map((sheet) => [
          sheet.name,
          layouts?.[sheet.name] || matrices.get(sheet.name)
            ? 0
            : (bands?.[sheet.name]?.start ?? detailRowNumber(sheet, draft?.edits[sheet.name])),
        ]),
      ),
    [sheets, matrices, draft?.edits, bands, layouts],
  );
  const detailMode = [...detailRows.values()].some(Boolean);
  const fieldLabels = useMemo(
    () => (view ? recommendationLabels(view, draft?.edits[view.name]) : {}),
    [view, draft?.edits],
  );
  const destination = edit && view && bindingTargets(view, [edit.address], draft?.edits[view.name]).get(edit.address);
  const dynamic = Object.values(draft?.repeats ?? {}).some((rules) => Object.keys(rules).length);
  const sampleRows = useMemo(
    () => selection?.rows.slice(0, online && (dynamic || detailMode || matrixMode) ? (take ?? 0) : undefined) ?? [],
    [selection, online, dynamic, detailMode, matrixMode, take],
  );
  const sampleFields = useMemo(
    () =>
      (sourceMeta?.fields ?? []).map((field, index) => ({
        ...field,
        samples: [
          ...new Set(
            sampleRows.map((row) => displayValue(field.key, row.values[index] ?? '')).filter((value) => value.trim()),
          ),
        ],
      })),
    [sourceMeta, sampleRows],
  );
  const filterFields = useMemo(() => draft?.filterFields ?? [], [draft?.filterFields]);
  function selectCell(address: string, text: string) {
    if (!draft || !leaveCell()) return;
    if (matrix && showBindings) {
      address = matrixSlot(matrix, address) ?? address;
      text = view.rows[coords(address).row - 1].cells.find((cell) => cell.address === address)?.text ?? text;
    }
    setEdit({ address, text: draft.edits[view.name]?.[address] ?? text });
    const rule = draft.repeats?.[view.name]?.[address];
    const dest = bindingTargets(view, [address], draft.edits[view.name]).get(address);
    const labels = fieldLabels;
    let repeatedHeading = false;
    if (dest && labels[dest]?.length) {
      const { col, row } = coords(dest);
      const right = colName(col + 1) + row;
      const nextCell = view.rows[row - 1].cells.find((cell) => cell.address === right);
      repeatedHeading =
        !!nextCell &&
        !(draft.edits[view.name]?.[right] ?? nextCell.text).trim() &&
        labels[right]?.[0] === labels[dest][0];
    }
    setRepeat(!!rule || (!draft.bindings?.[view.name]?.[address] && repeatedHeading));
    setRowKey(rule?.key ?? '');
    setRowValue(rule?.value ?? '');
    const saved = draft.bindings?.[view.name]?.[address] ?? '';
    setBinding(typeof saved === 'string' ? saved : '=formula');
    setFormula(typeof saved === 'string' ? '' : saved.formula);
  }
  const bindings = Object.entries(draft?.bindings?.[view?.name] ?? {});
  function unbindCell(address: string) {
    if (!draft || !view || !leaveCell()) return;
    const fields = { ...draft.bindings?.[view.name] };
    delete fields[address];
    const rules = { ...draft.repeats?.[view.name] };
    delete rules[address];
    setDraft({
      ...draft,
      repeats: { ...draft.repeats, [view.name]: rules },
      bindings: { ...draft.bindings, [view.name]: fields },
    });
    setDirty(true);
    setNotice(`${address} 已取消绑定，请保存模板`);
  }
  const { resolveBinding, targets, previewBindings, filled, slots } = useReportBindings(
    sheets,
    draft,
    selection,
    sourceMeta,
  );
  const conflict =
    destination &&
    bindings.find(([address]) => address !== edit?.address && targets.get(view?.name)?.get(address) === destination);
  const formulaPreview = binding === '=formula' && edit ? resolveBinding({ formula }) : undefined;
  const annotations = showBindings
    ? Object.fromEntries(
        bindings.map(([address, item]) => {
          const resolved = resolveBinding(item);
          const fieldLabel =
            typeof item === 'string' ? sourceMeta?.fields.find((field) => field.key === item)?.label : '公式';
          const role = matrix ? (coords(address).row < matrix.header ? '表头显示 · ' : '结果字段 · ') : '';
          return [
            address,
            {
              key: typeof item === 'string' ? item : item.formula,
              label: role + (fieldLabel ?? ''),
              value: resolved.error ?? resolved.value,
            },
          ];
        }),
      )
    : undefined;
  async function generate(current = () => true) {
    if (!selection || !draft || generationBlocker) return;
    const version = ++generation.current;
    setOutputs(undefined);
    setAccepted(false);
    const valid = () => current() && generation.current === version;
    const splitFields = online ? draft.splitFields : undefined;
    const bounded = matrixMode || dynamic || detailMode || !!splitFields?.length;
    const target =
      online && bounded
        ? Math.min(selection.count, take ?? 0)
        : detailMode
          ? selection.count
          : Math.min(selection.count, reportRecordLimit);
    if (detailMode) {
      for (const sheet of sheets) {
        const band = bands?.[sheet.name];
        const first = detailRows.get(sheet.name);
        if (
          online &&
          first &&
          !band &&
          sheet.rows
            .slice(first)
            .some((row) =>
              row.cells.some((cell) =>
                /\{明细(?:[.．][^{}]+|变量)\}/u.test(draft.edits[sheet.name]?.[cell.address] ?? cell.text),
              ),
            )
        )
          throw Error(`${sheet.name}：多个行含明细变量，请在「绑定变量」指定一条记录的完整明细区`);
        if (
          !splitFields?.length &&
          detailRows.get(sheet.name) &&
          (sheet.rows.length + Math.max(0, target - 1) * (band ? band.end - band.start + 1 : 1)) * sheet.widths.length >
            12000
        )
          throw Error('明细展开后超过工作表容量，请减少截取条数');
      }
    }
    const prefix = bounded ? await recordPrefix(selection, target, selection.loadRows) : selection;
    const groups = splitFields?.length
      ? groupReportRows(selection, prefix.rows, splitFields, draft.cascadeFields, draft.splitParents, draft.actualOnly)
      : [{ dimensions: undefined, selection }];
    const ready: Output[] = [];
    let published = false;
    try {
      for (const group of groups) {
        if (!valid()) return;
        if (group.dimensions) {
          for (const sheet of sheets) {
            const band = bands?.[sheet.name];
            const height = band ? band.end - band.start + 1 : 1;
            const size = group.selection.count;
            if (detailRows.get(sheet.name) && (sheet.rows.length + (size - 1) * height) * sheet.widths.length > 12000)
              throw Error(`${sheet.name}：分组明细超过工作表容量，请减少截取条数`);
            if (matrices.has(sheet.name) && (size + 1) * sheet.rows.length > 12000)
              throw Error(`${sheet.name}：分组动态列超过工作表容量，请减少截取条数`);
          }
        }
        const records = group.dimensions ? group.selection.rows : prefix.rows;
        const all = group.dimensions
          ? group.selection
          : online
            ? prefix
            : {
                count: selection.count,
                rows: prefix.rows.slice(0, reportRecordLimit),
              };
        const { values, missing, result, actual } = await renderBatch(
          sheets,
          draft,
          group.selection,
          records,
          all,
          online ? (take ?? reportRecordLimit) : reportRecordLimit,
        );
        if ((matrixMode || detailMode) && !all.count) result.notes.push('无匹配明细');
        if (!online && matrixMode && all.count > reportRecordLimit)
          result.notes.push(`动态列命中 ${all.count} 条，本次仅填入前 ${reportRecordLimit} 条。`);
        const output = await exportBatch(
          draft,
          group.selection,
          records,
          result,
          values,
          missing,
          valid,
          actual,
          group.dimensions,
        );
        if (output) ready.push(output);
      }
      if (!valid()) return;
      setActiveGroup(0);
      setReportIndex(index);
      published = true;
      setOutputs(ready);
      if (!online && ready.length) downloadFile(ready[0].url, ready[0].name);
    } finally {
      if (!published) ready.forEach((item) => URL.revokeObjectURL(item.url));
    }
  }
  async function renderBatch(
    sheets: SheetView[],
    draft: TemplateDraft,
    selection: SourceSelection,
    detailRecords: SourceSelection['rows'],
    all: Pick<SourceSelection, 'count' | 'rows'>,
    limit: number,
  ) {
    const used = new Map<string, number>();
    function track(records: SourceSelection['rows']) {
      const batch = new Map<string, number>();
      for (const record of records) {
        const key = JSON.stringify([record.code, record.values]);
        const count = (batch.get(key) ?? 0) + 1;
        batch.set(key, count);
        used.set(key, Math.max(count, used.get(key) ?? 0));
      }
    }
    const results = sheets.map((sheet) =>
      layouts?.[sheet.name] || matrices.get(sheet.name) || detailRows.get(sheet.name)
        ? { values: { ...draft.edits[sheet.name] }, missing: [] as string[] }
        : filled(sheet, selection.row),
    );
    const values = Object.fromEntries(sheets.map((sheet, pos) => [sheet.name, results[pos].values]));
    const missing = results.flatMap((result) => result.missing);
    const rendered = new Map<string, SheetView>();
    const columnNotes: string[] = [];
    for (const sheet of sheets) {
      const rule = layouts?.[sheet.name];
      if (rule) {
        const output = renderColumnLayout(sheet, rule, selection.meta.fields, detailRecords, draft.edits[sheet.name]);
        track(output.matched);
        values[sheet.name] = output.values;
        const first = coords(rule.start),
          last = coords(rule.end);
        for (const [bound, field] of Object.entries(draft.bindings?.[sheet.name] ?? {})) {
          const address = targets.get(sheet.name)?.get(bound);
          if (!address) continue;
          const pos = coords(address);
          if (pos.row >= first.row && pos.row <= last.row && pos.col >= first.col && pos.col <= last.col) continue;
          const text = sheet.rows[pos.row - 1].cells.find((cell) => cell.address === address)?.text ?? '';
          const unique = [
            ...new Set(detailRecords.map((record) => resolveBinding(field, record).value).filter(Boolean)),
          ].join('、');
          const dest =
            rule.mode === 'block' && pos.col > last.col
              ? colName(pos.col + output.sheet.widths.length - sheet.widths.length) + pos.row
              : address;
          const template = output.values[dest] ?? text;
          output.values[dest] = template.includes('{') ? template.replace(/\{[^{}]+\}/g, () => unique) : unique;
          if (!unique) missing.push(`${sheet.name} ${address}`);
        }
        rendered.set(sheet.name, output.sheet);
        columnNotes.push(
          `${sheet.name}：${rule.mode === 'batch' ? '按巡检批次' : '按记录'}生成 ${output.columns.length} 列，未配置项目 ${output.skipped} 条，空值 ${output.empty} 格。`,
        );
        continue;
      }
      const prototype = detailRows.get(sheet.name);
      if (prototype) {
        track(detailRecords);
        const fields = new Map<string, import('../../services/templateStore').CellBinding>();
        for (const [bound, binding] of Object.entries(draft.bindings?.[sheet.name] ?? {})) {
          const target = targets.get(sheet.name)?.get(bound);
          if (!target || fields.has(target)) throw Error(`${sheet.name} ${bound}：缺少可写入的唯一目标格，请检查绑定`);
          fields.set(target, binding);
        }
        const detail = fillDetailRows(
          sheet,
          prototype,
          detailRecords,
          draft.edits[sheet.name] ?? {},
          fields,
          resolveBinding,
          missing,
          bands?.[sheet.name]?.end,
        );
        values[sheet.name] = detail.values;
        rendered.set(sheet.name, detail.sheet);
        continue;
      }
      const layout = matrices.get(sheet.name);
      if (layout) {
        track(all.rows);
        const fields = { ...draft.bindings?.[sheet.name] };
        for (const row of sheet.rows.slice(0, layout.header - 1))
          for (const cell of row.cells) {
            const address = cell.address,
              template = values[sheet.name][address] ?? cell.text;
            if (!template.includes('{')) continue;
            const field = fields[address];
            const unique = new Set(
              field ? all.rows.map((record) => resolveBinding(field, record).value).filter(Boolean) : [],
            );
            values[sheet.name][address] = template.replace(/\{[^{}]+\}/g, () => [...unique].join('、'));
            if (!unique.size) missing.push(`${sheet.name} ${address}`);
          }
        const upper = fillInspectionMatrix(
          sheet,
          layout,
          all.rows,
          fields,
          values[sheet.name],
          missing,
          resolveBinding,
        );
        const combined = automationSheets(draft, [sheet])[0]?.detail;
        if (combined && all.rows.length) {
          const lowerFields = new Map(
            Object.entries(fields).filter(([address]) => coords(address).row > Math.max(...layout.lines.keys())),
          );
          const lower = fillDetailRows(
            upper,
            combined.start,
            all.rows,
            values[sheet.name],
            lowerFields,
            resolveBinding,
            missing,
            combined.end,
          );
          rendered.set(sheet.name, lower.sheet);
          values[sheet.name] = lower.values;
        } else rendered.set(sheet.name, upper);
        continue;
      }
      const seen = new Set<string>();
      for (const slot of slots.filter((slot) => slot.sheet === sheet.name)) {
        if (seen.has(slot.address)) continue;
        seen.add(slot.address);
        values[sheet.name][slot.address] = slot.text.replace(/\{[^{}]+\}/g, '');
        missing.push(`${sheet.name} ${slot.address}（未绑定来源字段）`);
      }
    }
    const result = await fillDynamicRows(
      sheets.filter((sheet) => !rendered.has(sheet.name)),
      draft,
      { ...selection, ...all },
      targets,
      values,
      missing,
      resolveBinding,
      limit,
      track,
    );
    if (
      selection.row &&
      sheets.some(
        (sheet) =>
          !rendered.has(sheet.name) &&
          Object.keys(draft.bindings?.[sheet.name] ?? {}).some((key) => !draft.repeats?.[sheet.name]?.[key]),
      )
    )
      track([selection.row]);
    result.sheets = sheets.map(
      (sheet) => rendered.get(sheet.name) ?? result.sheets.find((item) => item.name === sheet.name)!,
    );
    result.notes.push(...columnNotes);
    return {
      result,
      values,
      missing,
      actual: [...used.values()].reduce((sum, count) => sum + count, 0),
    };
  }
  const [sample, setSample] = useState<ConditionSample>();
  const [sampleError, setSampleError] = useState('');
  useEffect(() => {
    let active = true;
    setSample(undefined);
    setSampleError('');
    if (previewMode === 'conditions' && selection && draft && view && sampleRows.length) {
      const batch = { rows: sampleRows, count: sampleRows.length };
      const local = {
        ...selection,
        queryRow: async (key: string, value: string, size = sampleRows.length, offset = 0) => {
          const pos = selection.meta.fields.findIndex((field) => field.key === key);
          const rows = sampleRows.filter((row) => row.values[pos] === value);
          return {
            rows: rows.slice(offset, offset + size),
            count: rows.length,
          };
        },
      };
      renderBatch([view], draft, local, sampleRows, batch, sampleRows.length).then(
        ({ result, values }) => {
          if (!active) return;
          const rendered = result.sheets[0],
            layout = layouts?.[view.name];
          if (layout) {
            const first = coords(layout.start),
              last = coords(layout.end);
            const extra = rendered.widths.length - view.widths.length;
            const columns = Array.from({ length: last.col - first.col }, (_, index) => first.col + 1 + index).concat(
              Array.from(
                { length: extra },
                (_, index) => (layout.mode === 'block' ? last.col : view.widths.length) + 1 + index,
              ),
            );
            setSample(columnConditionSample(view, rendered, values[view.name], layout.start, layout.end, columns));
          } else if (online && matrix && !rendered.detailExpansion) {
            const columns = [
              2,
              ...Object.entries(rendered.repeatedCells ?? {})
                .filter(([, anchor]) => anchor === `B${matrix.header}`)
                .map(([address]) => coords(address).col),
            ];
            setSample(
              columnConditionSample(
                view,
                rendered,
                values[view.name],
                `A${matrix.header}`,
                `${colName(1 + matrix.times.length)}${Math.max(...matrix.lines.keys())}`,
                columns,
              ),
            );
          } else setSample({ sheet: rendered, values: values[view.name] });
        },
        (error) => {
          if (active) setSampleError(String(error));
        },
      );
    }
    return () => {
      active = false;
    };
  }, [previewMode, selection, draft, view, sampleRows, layouts, sourceMeta]);
  async function exportBatch(
    draft: TemplateDraft,
    selection: SourceSelection,
    detailRecords: SourceSelection['rows'],
    result: Awaited<ReturnType<typeof fillDynamicRows>>,
    values: Record<string, Record<string, string>>,
    missing: string[],
    current: () => boolean,
    actual: number,
    dimensions?: string[],
  ) {
    let original = draft.columnWidths
      ? await exportWorkbook(draft.original, originalSheets, {}, undefined, draft.columnWidths)
      : draft.original;
    const backendLayouts = { ...layouts };
    const matrixSheets = sheets.filter((sheet) => matrices.get(sheet.name));
    const hybrid = Object.fromEntries(
      automationSheets(draft, matrixSheets)
        .filter((sheet) => sheet.rule && sheet.detail)
        .map((sheet) => [sheet.name, sheet]),
    );
    const backendFields = [...selection.meta.fields];
    const backendRecords = detailRecords.map((record) => ({
      ...record,
      values: [...record.values],
    }));
    for (const sheet of sheets) {
      const matrix = matrices.get(sheet.name);
      if (!matrix || backendLayouts[sheet.name]) continue;
      const bindings = draft.bindings?.[sheet.name] ?? {};
      const fieldFor = (address: string, binding: import('../../services/templateStore').CellBinding | undefined) => {
        if (typeof binding === 'string') return binding;
        let key = `__template_${sheet.name}_${address}`;
        while (backendFields.some((field) => field.key === key)) key += '_';
        backendFields.push({ key, label: address });
        backendRecords.forEach((record, index) =>
          record.values.push(binding ? (resolveBinding(binding, detailRecords[index]).value ?? '') : ''),
        );
        return key;
      };
      backendLayouts[sheet.name] = {
        mode: 'record',
        start: `A${matrix.header}`,
        end: `${colName(matrix.times.length + 1)}${Math.max(...matrix.lines.keys())}`,
        header: fieldFor(matrix.times[0], matrix.times.map((address) => bindings[address]).find(Boolean)),
        item: '',
        value: '',
        lines: Object.fromEntries(
          [...matrix.lines.keys()].map((row) => [row, fieldFor(`A${row}`, bindings[`A${row}`] ?? bindings[`B${row}`])]),
        ),
      };
    }
    if (online && Object.keys(backendLayouts).length) {
      const serverSource =
        backendFields.length === selection.meta.fields.length && selection.meta.id === 'ads_inspection_task_detail'
          ? selection
          : undefined;
      original = await generateColumnWorkbook(
        request,
        original,
        sheets,
        backendLayouts,
        backendFields,
        backendRecords,
        serverSource,
        draft.conditions,
        hybrid,
      );
      const generatedSheets = await openSheets(original);
      result.sheets = result.sheets.map((sheet) =>
        backendLayouts[sheet.name] ? generatedSheets.find((generated) => generated.name === sheet.name)! : sheet,
      );
      for (const sheet of sheets) {
        const rule = backendLayouts[sheet.name];
        if (!rule) continue;
        if (hybrid[sheet.name]) {
          values[sheet.name] = {};
          continue;
        }
        const first = coords(rule.start),
          last = coords(rule.end);
        const added =
          generatedSheets.find((generated) => generated.name === sheet.name)!.widths.length - sheet.widths.length;
        if (rule.mode === 'block') {
          values[sheet.name] = Object.fromEntries(
            Object.entries(values[sheet.name]).filter(([address]) => {
              const { row, col } = coords(address);
              return row < first.row || row > last.row || col <= first.col || col > last.col + added;
            }),
          );
          continue;
        }
        const shifted: Record<string, string> = {};
        for (const address of Object.keys(values[sheet.name])) {
          const point = coords(address);
          if (
            point.row >= first.row &&
            point.row <= last.row &&
            ((matrices.has(sheet.name) && point.col > first.col) ||
              (point.col > first.col && point.col <= last.col) ||
              point.col > sheet.widths.length)
          )
            delete values[sheet.name][address];
          else
            shifted[colName(point.col > last.col ? point.col + added : point.col) + point.row] =
              values[sheet.name][address];
        }
        values[sheet.name] = shifted;
      }
    }
    result.sheets = result.sheets.map((sheet, index) => {
      const layout = online && backendLayouts[sheet.name];
      if (hybrid[sheet.name] || (layout && layout.mode === 'block')) return sheet;
      const insert = layout
        ? {
            after: coords(layout.end).col,
            extra: Math.max(0, sheet.widths.length - sheets[index].widths.length),
          }
        : undefined;
      return {
        ...sheet,
        conditions: expandConditions(draft.conditions?.[sheet.name] ?? [], sheet, insert),
      };
    });
    const blob = sheets.every((sheet) => hybrid[sheet.name])
      ? original
      : await exportWorkbook(original, result.sheets, values);
    if (!current()) return;
    const url = URL.createObjectURL(blob);
    const tagValues = (key: string) => {
      const column = selection.meta.fields.findIndex((field) => field.key === key);
      const records = matrixMode || detailMode || dynamic ? detailRecords : selection.row ? [selection.row] : [];
      return [...new Set(records.map((record) => record.values[column]).filter(Boolean))];
    };
    const meta = {
      id: crypto.randomUUID(),
      filled: actual,
      factories: tagValues('factory_code'),
      lines: tagValues('line_code'),
    };
    const code = selection.row?.code ?? '筛选结果';
    const suffix = dimensions?.map((value) => (value || '空值').replace(/[\\/:*?"<>|]/g, '_')).join('-') ?? code;
    const name = `${draft.name.replace(/\.xlsx$/i, '')}-${suffix}.xlsx`;
    return {
      name,
      code,
      url,
      dimensions,
      meta,
      count: detailRecords.length,
      query: selection.appliedQuery,
      date: sourceDay(selection.row?.values[selection.meta.fields.findIndex((field) => field.key === executionField)]),
      sheets: result.sheets,
      values,
      missing: [...new Set(missing)],
      notes: result.notes,
      original: draft.original,
    };
  }
  const generationBlocker = generating
    ? '正在生成完整 Excel…'
    : busy
      ? '正在读取或保存模板，请稍等。'
      : edit
        ? '请先确认或取消当前单元格的编辑。'
        : dirty && !online
          ? '模板或筛选项有未保存的修改，请先点「保存模板」。'
          : !selection
            ? '请检查巡检数据源连接，并等待筛选完成。'
            : draft?.classification && !draft.filterFields?.some((key) => draft.defaults?.[key]?.trim())
              ? '请设置固定筛选值并保存分类模板。'
              : draft?.classification && dirty
                ? '请先保存分类模板的固定筛选。'
                : online && !selection.count
                  ? '没有符合筛选条件的记录，请调整筛选条件。'
                  : online &&
                      (matrixMode || dynamic || detailMode || !!draft?.splitFields?.length) &&
                      (!Number.isSafeInteger(take) || (take ?? 0) < 1)
                    ? '请输入正整数截取条数。'
                    : online && dynamic && Math.min(selection.count, take ?? 0) > 12000
                      ? '超过工作表容量，请减少截取条数。'
                      : !(online && draft?.splitFields?.length) &&
                          matrixMode &&
                          sheets.some(
                            (sheet) =>
                              matrices.get(sheet.name) &&
                              (Math.min(selection.count, online ? (take ?? 0) : reportRecordLimit) + 1) *
                                sheet.rows.length >
                                12000,
                          )
                        ? '超过工作表容量，请减少截取条数。'
                        : dynamic || matrixMode || detailMode || (online && draft?.splitFields?.length)
                          ? ''
                          : !selection.row && selection.count > 1
                            ? `命中 ${selection.count} 条记录，请在预览记录下点「选用这条记录」。`
                            : !selection.row
                              ? '未命中巡检记录，无法生成 Excel。'
                              : '';
  const autoGenerate = useRef(generate);
  autoGenerate.current = generate;
  const [refresh, setRefresh] = useState(0);
  useEffect(() => {
    if (section !== '巡检数据源' || !draft || generationBlocker || report || accepted) return;
    let current = true;
    const timer = window.setTimeout(() => {
      setReportError('');
      void autoGenerate
        .current(() => current)
        .catch((error) => {
          if (current) setReportError(String(error));
        });
    }, 350);
    return () => {
      current = false;
      window.clearTimeout(timer);
    };
  }, [section, draft, selection, take, sessionLayouts, generationBlocker, report, accepted, refresh]);
  function conditionSource(address: string) {
    if (!view || !/^[A-Z]{1,3}[1-9]\d{0,6}$/.test(address)) return '';
    const point = coords(address),
      layout = layouts?.[view.name];
    const mapped = bindings.find(([bound]) => targets.get(view.name)?.get(bound) === address)?.[1];
    let field = mapped;
    if (matrix && point.col > 1) field = draft?.bindings?.[view.name]?.[matrixSlot(matrix, address) ?? ''] ?? mapped;
    if (layout) {
      const start = coords(layout.start),
        end = coords(layout.end);
      if (point.col > start.col && point.col <= end.col && point.row >= start.row && point.row <= end.row)
        field =
          layout.mode === 'block'
            ? layout.blockBindings?.[
                colName(start.col + 1 + ((point.col - start.col - 1) % (layout.blockWidth ?? 2))) + point.row
              ]
            : point.row === start.row
              ? layout.header
              : layout.mode === 'batch'
                ? layout.value
                : layout.lines[point.row];
    }
    const detail = detailRows.get(view.name) ?? 0;
    const prefix =
      (matrix && matrixSlot(matrix, address)) ||
      (detail && point.row >= detail && point.row <= (bands?.[view.name]?.end ?? detail))
        ? '明细 · '
        : '';
    return field
      ? prefix +
          (typeof field === 'string' ? (sourceMeta?.fields.find((item) => item.key === field)?.label ?? field) : '公式')
      : '';
  }
  return (
    <div className={chatOpen ? styles.withChat : undefined}>
      <InspectionChat
        key={draft?.id}
        open={chatOpen}
        setOpen={setChatOpen}
        context={{
          sheet: view?.name,
          cell: edit?.address,
          label:
            edit && view && draft
              ? templateFieldName(view, edit.address, edit.text, draft.edits[view.name])
              : undefined,
          binding: edit ? (binding === '=formula' ? formula : binding) : undefined,
          fields: sourceMeta?.fields ?? [],
        }}
      />
      <section className={`${styles.desk} ${online ? styles.onlineDesk : ''}`} aria-label="模板校对">
        {online && (
          <div hidden={section !== '模板列表'}>
            <ArchiveTable
              key={classificationParent}
              active={section === '模板列表'}
              parent={classificationParent}
              onParent={setClassificationParent}
              onCreate={() => {
                if (maySwitch()) {
                  setDraft(undefined);
                  setSheets([]);
                  setEdit(undefined);
                  setDirty(false);
                  onSection?.('报表模版');
                }
              }}
              onOpen={(id, fill) => {
                if (maySwitch())
                  void run(async () => {
                    const next = await loadTemplate(request, id);
                    await display(next);
                    onSection?.(fill || next.classification ? '巡检数据源' : '报表模版');
                  });
              }}
            />
            {notice && <p role="status">{notice}</p>}
          </div>
        )}
        <section className="desk-panel" hidden={online && section !== '报表模版'}>
          <h2>
            <small aria-hidden="true">01</small>报表模板
          </h2>
          <p className="desk-caption">选择空白表样，校对后保存到{online ? '模板台账' : '当前浏览器'}。</p>
          {online && draft && (
            <label>
              模板名称
              <input
                value={draft.name}
                onChange={(event) => {
                  setDraft({ ...draft, name: event.target.value });
                  setDirty(true);
                }}
              />
            </label>
          )}
          <fieldset disabled={busy || generating}>
            {(!online || !draft?.version) && (
              <label className="desk-upload">
                导入 XLSX 原件{' '}
                <input
                  type="file"
                  accept=".xlsx"
                  onChange={(event) => {
                    const file = event.target.files?.[0];
                    event.target.value = '';
                    if (!file || !maySwitch()) return;
                    void run(async () => {
                      if (!/\.xlsx$/i.test(file.name)) throw Error('请选择 XLSX 原件');
                      await display({
                        id: crypto.randomUUID(),
                        name: file.name,
                        filename: file.name,
                        original: file,
                        updated: 0,
                        edits: {},
                      });
                      setDirty(true);
                    });
                  }}
                />
              </label>
            )}
            {!online && !!library.length && (
              <label>
                {' '}
                已保存模板{' '}
                <select
                  value={library.some((item) => item.id === draft?.id) ? draft?.id : ''}
                  onChange={(event) => {
                    const id = event.target.value;
                    if (id && maySwitch()) void run(async () => display(await readDraft(id)));
                  }}
                >
                  <option value="" disabled>
                    选择模板
                  </option>
                  {library.map((item) => (
                    <option key={item.id} value={item.id}>
                      {item.name}
                    </option>
                  ))}
                </select>
              </label>
            )}
            {view && draft && (
              <details className="desk-editor" key={draft.id} open={!draft.updated}>
                <summary>
                  模板校对 <span>{draft.name}</span>
                </summary>
                <label>
                  工作表{' '}
                  <select
                    value={index}
                    onChange={(event) => {
                      if (leaveCell()) {
                        setIndex(Number(event.target.value));
                      }
                    }}
                  >
                    {sheets.map((sheet, position) => (
                      <option key={sheet.name} value={position}>
                        {sheet.name}
                      </option>
                    ))}
                  </select>
                </label>
                <div className={styles.previewToolbar}>
                  <Button htmlType="button" onClick={() => switchMode(compare ? 'draft' : 'compare')}>
                    {compare ? '返回草稿预览' : '对照原件'}
                  </Button>{' '}
                  <Button
                    htmlType="button"
                    aria-expanded={showBindings}
                    onClick={() => switchMode(showBindings ? 'draft' : 'bindings')}
                  >
                    {showBindings ? '收起绑定变量' : '绑定变量'}
                  </Button>
                  <Button
                    aria-expanded={previewMode === 'conditions'}
                    onClick={() => switchMode(previewMode === 'conditions' ? 'draft' : 'conditions')}
                  >
                    条件格式
                  </Button>
                  {canPreviewData && (
                    <Button
                      className={styles.dataToggle}
                      aria-expanded={showData}
                      onClick={() => setShowData((open) => !open)}
                    >
                      数据预览
                    </Button>
                  )}
                </div>
                {previewMode === 'conditions' && (
                  <ConditionPanel
                    key={`${draft.id}:${view.name}`}
                    sheet={view}
                    sample={sample}
                    sampleError={sampleError}
                    count={sampleRows.length}
                    total={selection?.count ?? 0}
                    source={conditionSource(conditionRange.split(':')[0])}
                    range={conditionRange}
                    setRange={setConditionRange}
                    rules={draft.conditions?.[view.name] ?? []}
                    onChange={(rules) => {
                      setDraft({
                        ...draft,
                        conditions: { ...draft.conditions, [view.name]: rules },
                      });
                      setDirty(true);
                    }}
                  />
                )}
                {showBindings && (
                  <section aria-label="绑定变量预览" className={styles.horizontalScroll}>
                    <div className={styles.layoutSettings}>
                      {online && sourceMeta && (
                        <fieldset>
                          <legend>动态列</legend>
                          <p>
                            {layouts?.[view.name]
                              ? `已确认：${layouts[view.name].mode === 'batch' ? '一次巡检一列' : '一条记录一列'}，区域 ${layouts[view.name].start}:${layouts[view.name].end}`
                              : matrix
                                ? '已识别标准动态列：一条记录一列。'
                                : '非标准动态列模板：请框选区域并确认一列代表什么。'}
                          </p>
                          <Button onClick={() => setConfiguringColumns(true)}>配置动态列</Button>{' '}
                          {layouts?.[view.name] && (
                            <Button
                              onClick={() => {
                                const next = { ...layouts };
                                delete next[view.name];
                                setDraft({ ...draft, columnLayouts: next });
                                setDirty(true);
                              }}
                            >
                              恢复自动识别
                            </Button>
                          )}
                        </fieldset>
                      )}
                      {online && !matrix && !layouts?.[view.name] && (
                        <DetailBandSettings
                          key={`${draft.id}:${view.name}`}
                          maximum={view.rows.length}
                          initial={bands?.[view.name]}
                          onChange={(band) => {
                            const detailBands = { ...draft.detailBands };
                            if (band) detailBands[view.name] = band;
                            else delete detailBands[view.name];
                            setDraft({ ...draft, detailBands });
                            setDirty(true);
                          }}
                        />
                      )}
                    </div>
                    {online && sourceMeta && (
                      <MappingSuggestions
                        key={JSON.stringify([draft.id, view.name, fieldLabels, bindings])}
                        fields={sourceMeta.fields}
                        slots={Object.fromEntries(
                          Object.entries(fieldLabels)
                            .filter(
                              ([address]) =>
                                !draft.bindings?.[view.name]?.[address] &&
                                (!matrix || (matrixSlot(matrix, address) ?? address) === address) &&
                                view.rows[coords(address).row - 1]?.cells.some(
                                  (cell) =>
                                    cell.address === address &&
                                    (/\{[^{}]+\}/.test(
                                      normalizeReportMarker(draft.edits[view.name]?.[address] ?? cell.text),
                                    ) ||
                                      (!cell.formula &&
                                        !(draft.edits[view.name]?.[address] ?? cell.text) &&
                                        coords(address).row >= (bands?.[view.name]?.start ?? Infinity) &&
                                        coords(address).row <= (bands?.[view.name]?.end ?? 0))),
                                ),
                            )
                            .map(([address, labels]) => [
                              address,
                              [
                                draft.edits[view.name]?.[address] ??
                                  view.rows[coords(address).row - 1].cells.find((cell) => cell.address === address)
                                    ?.text,
                                ...labels,
                              ].join(' / '),
                            ]),
                        )}
                        onAccept={(accepted) => {
                          const edits = { ...draft.edits[view.name] };
                          for (const address of Object.keys(accepted)) {
                            const cell = view.rows[coords(address).row - 1]?.cells.find(
                              (item) => item.address === address,
                            );
                            if (!cell) continue;
                            const text = edits[address] ?? cell.text;
                            const normalized = normalizeReportMarker(text);
                            if (normalized !== text) edits[address] = normalized;
                          }
                          setDraft({
                            ...draft,
                            edits: { ...draft.edits, [view.name]: edits },
                            bindings: {
                              ...draft.bindings,
                              [view.name]: {
                                ...accepted,
                                ...draft.bindings?.[view.name],
                              },
                            },
                          });
                          setDirty(true);
                        }}
                      />
                    )}
                    <h3>
                      {view.name} · 已绑定 {bindings.length} 个单元格
                    </h3>
                    {layouts?.[view.name] ? (
                      <p>选区内按已确认的动态列规则填报；修改行与字段的对应关系请点「配置动态列」。</p>
                    ) : (
                      !bindings.length && (
                        <p>当前工作表还没有已确认的绑定。点击草稿单元格，选择来源字段后点「确认字段绑定」。</p>
                      )
                    )}
                  </section>
                )}
                {online && previewMode === 'draft' ? (
                  previewFile ? (
                    <OnlineWorkbook
                      key={draft.id}
                      file={previewFile}
                      name={draft.name}
                      templateEditing={{
                        activeSheet: view.name,
                        handle: templateEditor,
                        onEdits: applyTemplateEdits,
                        onWidths: applyTemplateWidths,
                        onDeleteColumn: confirmColumnDeletion,
                      }}
                    />
                  ) : (
                    <p role="status">{previewError || '正在准备模板预览…'}</p>
                  )
                ) : (
                  <div
                    className={`template-preview${compare ? ' comparing' : showData ? ` ${styles.withSamples}` : ''}`}
                  >
                    <Sheet
                      view={{
                        ...view,
                        conditions: draft.conditions?.[view.name],
                      }}
                      label="模板草稿"
                      annotations={annotations}
                      onUnbind={unbindCell}
                      edits={draft.edits[view.name]}
                      allowFormulaEdit={previewMode === 'conditions'}
                      isSelected={previewMode === 'conditions' ? (address) => address === conditionRange : undefined}
                      onEdit={
                        previewMode === 'draft'
                          ? undefined
                          : previewMode === 'conditions'
                            ? setConditionRange
                            : selectCell
                      }
                    />
                    {compare && <Sheet view={originalSheets[index]} label="原件" onEdit={selectCell} />}
                    {canPreviewData && showData && (
                      <FieldSamples
                        fields={selection?.meta.fields ?? []}
                        rows={sampleRows}
                        total={selection?.count ?? 0}
                      />
                    )}
                  </div>
                )}
                {edit && compare && (
                  <div>
                    <label>
                      {edit.address} · 单元格文字{' '}
                      <textarea
                        key={edit.address}
                        autoFocus
                        aria-label="单元格文字"
                        value={edit.text}
                        onChange={(event) => setEdit({ ...edit, text: event.target.value })}
                      />
                    </label>
                    <Button
                      onClick={() => {
                        setDraft({
                          ...draft,
                          edits: {
                            ...draft.edits,
                            [view.name]: {
                              ...draft.edits[view.name],
                              [edit.address]: edit.text,
                            },
                          },
                        });
                        setEdit(undefined);
                        setDirty(true);
                        setNotice('文字已应用，请保存模板');
                      }}
                    >
                      应用文字
                    </Button>{' '}
                    <Button aria-label="取消" onClick={() => setEdit(undefined)}>
                      取消
                    </Button>
                  </div>
                )}
                {edit && showBindings && (
                  <div>
                    <strong>
                      当前模板字段：
                      {templateFieldName(view, edit.address, edit.text, draft.edits[view.name])}（{edit.address}）
                    </strong>
                    {sourceMeta ? (
                      <>
                        <p>
                          {matrix?.lines.has(coords(edit.address).row)
                            ? `保留第一列项目名称，从 B${coords(edit.address).row} 起按记录向右填值`
                            : destination
                              ? `将写入 ${destination}`
                              : '此处没有可填写的目标格，请选择空格或变量占位格。'}
                        </p>
                        {conflict && <p>此格已由 {conflict[0]} 绑定，请先取消原绑定。</p>}
                        <label htmlFor="binding-source-field">绑定来源字段</label>
                        <Select
                          key={`${view.name}:${edit.address}`}
                          id="binding-source-field"
                          className={styles.fullWidth}
                          showSearch
                          disabled={busy}
                          value={binding}
                          onChange={setBinding}
                          filterOption={(query, option) =>
                            [option?.label ?? '', ...(option?.samples ?? [])].some((text) =>
                              text.toLowerCase().includes(query.trim().toLowerCase()),
                            )
                          }
                          notFoundContent="没有匹配的字段"
                          options={[
                            { value: '', label: '不绑定', samples: [] },
                            {
                              value: '=formula',
                              label: '使用公式',
                              samples: [],
                            },
                            ...sampleFields.map((field) => ({
                              value: field.key,
                              label: `${field.label} · ${field.key}`,
                              samples: field.samples,
                            })),
                          ]}
                        />
                        {binding === '=formula' && (
                          <FormulaEditor
                            key={`${draft.id}:${view.name}:${edit.address}`}
                            cache={formulaRecommendations.current}
                            fieldLabel={
                              fieldLabels[edit.address]?.join(' / ') ||
                              templateFieldName(view, edit.address, edit.text, draft.edits[view.name], true)
                            }
                            formula={formula}
                            setFormula={setFormula}
                            fields={sourceMeta.fields}
                            preview={formulaPreview}
                          />
                        )}
                        {matrix ? (
                          <p>明细区按行绑定来源，每条记录占一列；绑定不改变筛选条件。</p>
                        ) : (
                          <label>
                            <input
                              type="checkbox"
                              checked={repeat}
                              onChange={(event) => setRepeat(event.target.checked)}
                            />
                            按筛选记录向右填充
                          </label>
                        )}
                        {!matrix && repeat && (
                          <div>
                            <p>
                              每条记录占一列。
                              {online ? '按本次截取条数填充。' : `含起始格最多 ${reportRecordLimit} 列。`}
                              保留其他业务列，后续记录在右侧延伸。
                            </p>
                            <label>
                              本行筛选字段{' '}
                              <select value={rowKey} onChange={(event) => setRowKey(event.target.value)}>
                                <option value="">使用报表筛选条件</option>
                                {sourceMeta.fields.map((field) => (
                                  <option key={field.key} value={field.key}>
                                    {field.label}
                                  </option>
                                ))}
                              </select>
                            </label>
                            {rowKey && (
                              <label>
                                本行筛选值{' '}
                                <input value={rowValue} onChange={(event) => setRowValue(event.target.value)} />
                              </label>
                            )}
                          </div>
                        )}
                        <Button
                          disabled={
                            formulaPreview?.invalid ||
                            (!!binding && (!destination || !!conflict || (repeat && !!rowKey && !rowValue.trim())))
                          }
                          onClick={() => {
                            const fields = { ...draft.bindings?.[view.name] };
                            if (binding)
                              fields[edit.address] = binding === '=formula' ? { formula: formula.trim() } : binding;
                            else delete fields[edit.address];
                            const rules = { ...draft.repeats?.[view.name] };
                            if (repeat && binding)
                              rules[edit.address] = {
                                key: rowKey,
                                value: rowValue.trim(),
                              };
                            else delete rules[edit.address];
                            setDraft({
                              ...draft,
                              repeats: { ...draft.repeats, [view.name]: rules },
                              bindings: {
                                ...draft.bindings,
                                [view.name]: fields,
                              },
                            });
                            setDirty(true);
                            setEdit(undefined);
                            setNotice('字段绑定已应用，请保存模板');
                          }}
                        >
                          确认字段绑定
                        </Button>
                      </>
                    ) : (
                      <p>请等待后端巡检数据源连接，再绑定来源字段。</p>
                    )}
                    <Button aria-label="取消" onClick={() => setEdit(undefined)}>
                      取消
                    </Button>
                  </div>
                )}
              </details>
            )}
            {view && draft && (
              <Button
                disabled={!!edit || (!dirty && !(online && previewMode === 'draft' && previewFile))}
                onClick={() =>
                  void run(async () => {
                    await templateEditor.current?.flush();
                    const latest = activeDraft.current ?? draft;
                    if (!dirty && latest === draft) {
                      setNotice('没有待保存的模板修改。');
                      return;
                    }
                    const saved = await storeDraft({
                      ...latest,
                      updated: Date.now(),
                    });
                    const current = activeDraft.current;
                    if (current?.id === latest.id && current !== latest) {
                      const next = {
                        ...saved,
                        edits: current.edits,
                        columnWidths: current.columnWidths,
                      };
                      inlineDraft.current = next;
                      setDraft(next);
                      setNotice('已保存，表格还有后续改动。');
                    } else {
                      if (online && previewMode === 'draft') inlineDraft.current = saved;
                      setDraft(saved);
                      setDirty(false);
                      setNotice(online ? '已保存到模板台账' : '已保存到本浏览器');
                    }
                  })
                }
              >
                保存模板
              </Button>
            )}
          </fieldset>
          {online && draft && view && (
            <Modal
              title="删除空白列"
              visible={columnToDelete !== undefined}
              okText="删除此列"
              okButtonProps={{
                'aria-label': '删除此列',
                disabled: busy || !columnToDelete?.column.trim(),
              }}
              onCancel={() => {
                if (!busy) setColumnToDelete(undefined);
              }}
              onOk={() => void deleteColumn()}
            >
              <p>
                删除工作表「{columnToDelete?.sheet}」的 {columnToDelete?.column} 列后，右侧列会左移。
                {draft.version ? '结果可保存为新模板。' : '请保存当前模板。'}
              </p>
              {columnError && <p role="alert">{columnError}</p>}
            </Modal>
          )}
          <p role="status">{busy ? '正在读取或保存模板…' : notice}</p>
        </section>
        <fieldset hidden={online && section !== '巡检数据源'} className="desk-panel" disabled={busy || generating}>
          <InspectionSource
            previewRows={sampleRows}
            take={take}
            onTake={
              online && (detailMode || matrixMode || dynamic || !!draft?.splitFields?.length) ? setTake : undefined
            }
            detailMode={detailMode}
            matrixMode={matrixMode}
            onSource={setSourceMeta}
            onSelection={setSelection}
            previewBindings={previewBindings}
            filterFields={filterFields}
            templateId={draft?.id}
            classification={draft?.classification}
            defaults={draft?.defaults}
            onSaveFilters={
              online && draft
                ? async (defaults) => {
                    setBusy(true);
                    try {
                      const saved = await storeDraft({
                        ...draft,
                        filterFields,
                        defaults,
                      });
                      setDraft(saved);
                      setDirty(false);
                      setNotice('筛选项已保存');
                    } finally {
                      setBusy(false);
                    }
                  }
                : undefined
            }
            onFiltersChange={(filterFields) => {
              if (!draft) return;
              setDraft({ ...draft, filterFields });
              setDirty(true);
              setNotice('筛选项已调整，请保存模板');
            }}
          />
        </fieldset>
        {online && section === '报表模版' && draft?.version && !draft.classification && (
          <Space wrap>
            <Button disabled={busy || dirty || !!edit} onClick={() => setClassifying(true)}>
              自动拆表项
            </Button>
            <Button
              onClick={() => {
                if (maySwitch()) {
                  setClassificationParent(draft.id);
                  onSection?.('模板列表');
                }
              }}
            >
              查看分类模板
            </Button>
          </Space>
        )}
        {online && classifying && draft && (
          <ClassifyTemplate
            draft={draft}
            selection={selection}
            take={take ?? 0}
            onClose={() => setClassifying(false)}
            onSave={async (fields, splitParents) => {
              setDraft(
                await storeDraft({
                  ...draft,
                  splitFields: fields,
                  splitParents,
                  splitSingleFields: undefined,
                  actualOnly: false,
                  cascadeFields: undefined,
                }),
              );
              setDirty(false);
              setNotice('已保存拆表字段');
              setClassifying(false);
            }}
          />
        )}
        {online && section === '巡检数据源' && draft?.classification && (
          <section className="desk-panel" aria-label="分类模板">
            <h3>{draft.name}</h3>
            <p>通用模板版本 V{draft.classification.parentVersion}</p>
            <Space wrap>
              <Button
                disabled={busy}
                onClick={() =>
                  void run(async () => {
                    setCategoryPreview(
                      await exportWorkbook(draft.original, sheets, draft.edits, undefined, draft.columnWidths),
                    );
                  })
                }
              >
                预览分类模板
              </Button>
              <Button
                disabled={busy || dirty}
                onClick={() =>
                  void run(async () => {
                    const current = draft.classification!;
                    const parent = await loadTemplate(request, current.parentId);
                    withClassificationHeaders(parent, await openSheets(parent.original), current);
                    await refreshClassification(request, draft, parent.version);
                    await display(await loadTemplate(request, draft.id));
                    setNotice('已刷新通用模板版本');
                  })
                }
              >
                更新引用版本
              </Button>
            </Space>
            <Modal
              visible={!!categoryPreview}
              title="分类模板预览"
              width="min(1100px, 95vw)"
              onCancel={() => setCategoryPreview(undefined)}
              footer={null}
              destroyOnClose
            >
              {categoryPreview && (
                <OnlineWorkbook file={categoryPreview} name={draft.name} readonly readonlyTitle="分类模板原表" />
              )}
            </Modal>
          </section>
        )}
        {online && section === '报表模版' && draft && (
          <Button disabled={!!edit} onClick={() => onSection?.('巡检数据源')}>
            接入数据并复核排版
          </Button>
        )}
        {online && section === '巡检数据源' && (
          <section className="desk-panel">
            <h2>排版复核</h2>
            {!draft ? (
              <p>请先到「模板列表」新建模板或打开已有模板。</p>
            ) : (
              <>
                <p>
                  {draft.name} ·{' '}
                  {generationBlocker ||
                    (report ? '请核对列头、行名和对应数据。' : reportError || '正在用本次数据生成原表预览…')}
                </p>
                {sourceMeta && (
                  <>
                    <label>
                      调整工作表{' '}
                      <select value={index} onChange={(event) => setIndex(Number(event.target.value))}>
                        {sheets.map((sheet, position) => (
                          <option key={sheet.name} value={position}>
                            {sheet.name}
                          </option>
                        ))}
                      </select>
                    </label>{' '}
                    {!draft.classification && (
                      <Button disabled={!selection?.count} onClick={() => setConfiguringColumns(true)}>
                        调整动态列排版
                      </Button>
                    )}
                  </>
                )}
                {reportError && <Button onClick={() => setRefresh((value) => value + 1)}>重试预览</Button>}
                {(dirty || !draft.version) && (
                  <Button
                    disabled={busy}
                    onClick={() =>
                      void run(async () => {
                        setDraft(await storeDraft(draft));
                        setDirty(false);
                        setNotice('已保存到模板台账');
                      })
                    }
                  >
                    保存当前模板
                  </Button>
                )}
                {report && !report.dimensions && !accepted && (
                  <Button type="primary" disabled={busy || dirty || !draft.version} onClick={() => void run(adopt)}>
                    采用本次结果
                  </Button>
                )}
                {report && sessionLayouts && (
                  <Button
                    onClick={() =>
                      void run(async () => {
                        const next = {
                          ...draft,
                          columnLayouts: sessionLayouts,
                          updated: Date.now(),
                        };
                        setDraft(await storeDraft(next));
                        setSessionLayouts(undefined);
                        setDirty(false);
                        setNotice('已保存模板及动态列规则');
                      })
                    }
                  >
                    保存为模板规则
                  </Button>
                )}
                <p role="status">{notice}</p>
              </>
            )}
          </section>
        )}
        {online && configuringColumns && view && draft && sourceMeta && (
          <ColumnLayoutSettings
            key={view.name}
            sheet={view}
            fields={sourceMeta.fields}
            records={selection?.rows.slice(0, take ?? 0) ?? []}
            edits={draft.edits[view.name] ?? {}}
            initial={layouts?.[view.name]}
            onClose={() => setConfiguringColumns(false)}
            onApply={(rule) => {
              const next = { ...layouts, [view.name]: rule };
              if (section === '巡检数据源') setSessionLayouts(next);
              else {
                setDraft({ ...draft, columnLayouts: next });
                setSessionLayouts(undefined);
                setDirty(true);
              }
              setConfiguringColumns(false);
            }}
          />
        )}
        {draft && (!online || section === '巡检数据源') && (
          <div className="desk-actions">
            <Button
              type="primary"
              disabled={!!generationBlocker}
              aria-describedby="generation-hint"
              onClick={async () => {
                setGenerating(true);
                setReportError('');
                try {
                  await generate();
                } catch (error) {
                  setReportError(error instanceof Error ? error.message : '请重试');
                } finally {
                  setGenerating(false);
                }
              }}
            >
              生成本次报表
            </Button>
            <p id="generation-hint" role="status">
              {generationBlocker || '使用当前筛选结果和已确认的字段绑定生成报表，空格可在线补填。'}
            </p>
            {reportError && <p role="alert">本次报表生成失败：{reportError}</p>}
          </div>
        )}
        {report && (!online || section === '巡检数据源') && (
          <section className="desk-panel desk-result" ref={resultPanel} aria-label="生成的完整报表">
            {report.dimensions && outputs ? (
              <GroupReportTabs
                key={outputs[0].meta.id}
                outputs={outputs}
                saveBlocker={dirty || !draft?.version ? '请先点击上方「保存当前模板」，再保存报表。' : undefined}
                templateName={draft?.name ?? ''}
                active={activeGroup}
                onChange={setActiveGroup}
                register={registerReport}
              />
            ) : (
              <>
                <h3>本次报表 · {report.name}</h3>
                {online ? (
                  <OnlineWorkbook
                    key={`${report.url}:${accepted}`}
                    name={report.name}
                    url={report.url}
                    readonly={!accepted}
                    runId={accepted ? report.meta.id : undefined}
                  />
                ) : (
                  <ReportEditor key={report.url} report={report} initialIndex={reportIndex} />
                )}
              </>
            )}
          </section>
        )}
      </section>
    </div>
  );
}
