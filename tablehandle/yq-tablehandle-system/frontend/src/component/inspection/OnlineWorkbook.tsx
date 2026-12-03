import { useContext, useEffect, useImperativeHandle, useRef, useState, type Ref } from 'react';
import { Button, Space } from 'antd';
import { downloadFile } from '../../utils/download';
import {RequestContext} from '../../service';
import {FETCH_URLS} from '../../config.url.tablehandle';
import styles from './OnlineWorkbook.module.less';

const editor = new URL('../../../workbook-engine/dist/editor.htm', import.meta.url).href;
export type WorkbookCellEdit = { sheet: string; address: string; value: string | number | boolean | null };
export type TemplateEditorHandle = { flush: () => Promise<void> };
type TemplateEditing = {
  activeSheet: string;
  handle: Ref<TemplateEditorHandle>;
  onEdits: (edits: WorkbookCellEdit[]) => void;
  onWidths: (sheet: string, widths: Record<number, number>) => void;
  onDeleteColumn: (sheet: string, column: string) => void;
};
type Props = { url?: string; file?: Blob; snapshot?: object; name: string; readonly?: boolean;readonlyTitle?:string;runId?:string; beforeSave?: () => Promise<void>; batchBusy?: boolean; onBatchSave?: (error?: string) => void;
  onCellEdits?: (edits: WorkbookCellEdit[]) => Promise<void>; templateEditing?: TemplateEditing };

export default function OnlineWorkbook({ url, file, snapshot, name, readonly = false,readonlyTitle,runId,beforeSave,batchBusy,onBatchSave,onCellEdits,templateEditing }: Props) {
  const request=useContext(RequestContext);
  const frame = useRef<HTMLIFrameElement>(null);
  const channel = useRef<MessagePort>();
  const [ready, setReady] = useState(false);
  const [exporting,setExporting]=useState(false);
  const [saving, setSaving] = useState(false);
  const completeBatch = useRef(onBatchSave);
  completeBatch.current = onBatchSave;
  const batchRequested = !!onBatchSave;
  const [openError, setOpenError] = useState('');
  useEffect(() => {
    if (!batchRequested) return;
    if (openError) {
      completeBatch.current?.(openError);
      return;
    }
    if (!ready) {
      const timeout = window.setTimeout(() => completeBatch.current?.('工作簿加载超时'), 30000);
      return () => window.clearTimeout(timeout);
    }
    // A single save already in progress supplies the same snapshot for this batch.
    if (!saving) {
      setSaving(true);
      channel.current?.postMessage('save');
    }
  }, [batchRequested, ready, openError, saving]);
  const saveCellEdits = useRef(onCellEdits);
  saveCellEdits.current = onCellEdits;
  const template = useRef(templateEditing);
  template.current = templateEditing;
  const pendingFlush = useRef<(error?: string) => void>();
  const [notice, setNotice] = useState('正在还原工作簿…');
  useEffect(() => () => {
    pendingFlush.current?.('模板编辑器已关闭。');
    channel.current?.close();
    channel.current = undefined;
  }, []);
  useEffect(() => {
    if (ready && templateEditing?.activeSheet) channel.current?.postMessage({ kind: 'select-sheet', name: templateEditing.activeSheet });
  }, [ready, templateEditing?.activeSheet]);
  useImperativeHandle(templateEditing?.handle, () => ({
    flush: () => new Promise<void>((resolve, reject) => {
      if (!ready || !channel.current) { resolve(); return; }
      if (pendingFlush.current) { reject(Error('模板正在同步，请稍后重试。')); return; }
      const timer = window.setTimeout(() => pendingFlush.current?.('模板同步超时，请重试。'), 5000);
      pendingFlush.current = error => {
        window.clearTimeout(timer);
        pendingFlush.current = undefined;
        if (error) reject(Error(error)); else resolve();
      };
      channel.current.postMessage('flush-template');
    }),
  }), [ready]);
  async function connect() {
    setReady(false);
    setOpenError('');
    channel.current?.close();
    const { port1, port2 } = new MessageChannel(); channel.current = port1;
    try {
      const bytes = file ? await file.arrayBuffer() : url ? await (await fetch(url)).arrayBuffer() : undefined;
      if (channel.current !== port1) return;
      let frameReady = false;
      port1.onmessage = async ({ data }) => {
        if (data.kind === 'ready') {
          if (template.current && !data.templateEditable) {
            setNotice('模板编辑器没有加载到可编辑版本，请重新打开该模板。');
            return;
          }
          frameReady = true;
          setReady(true);
          setNotice('');
        }
        if (data.kind === 'error') {
          if (!frameReady) setOpenError(data.message);
          else completeBatch.current?.(data.message);
          setExporting(false); setSaving(false); setNotice(data.message);
        }
        if (data.kind === 'template-edits') {
          template.current?.onEdits(data.edits);
          setNotice('');
        }
        if (data.kind === 'template-widths') template.current?.onWidths(data.sheet, data.widths);
        if (data.kind === 'template-flushed') pendingFlush.current?.(data.error);
        if (data.kind === 'delete-template-column') template.current?.onDeleteColumn(data.sheet, data.column);
        if (data.kind === 'cell-edits' && saveCellEdits.current) {
          try {
            if (!data.edits.length) { setNotice('没有待保存的改值。'); return; }
            await saveCellEdits.current(data.edits);
            port1.postMessage('saved-edits');
            setNotice('已保存改值。');
          } catch (error) {
            setNotice(`保存失败：${error instanceof Error ? error.message : String(error)}`);
          } finally {
            setSaving(false);
          }
        }
        if (data.kind === 'exported') {
          setExporting(false);
          const link=URL.createObjectURL(new Blob([data.bytes],{type:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'}));
          try {downloadFile(link,name.replace(/\.xlsx$/i,'')+'.xlsx'); setNotice('已导出当前报表。');}
          finally {window.setTimeout(()=>URL.revokeObjectURL(link),1000);}
        }
        if (data.kind === 'snapshot') {
          if(!runId||readonly)return;
          try { await beforeSave?.(); await request(`${FETCH_URLS.runs}/${runId}/workbook`,{snapshot:data.snapshot},undefined,'put'); setNotice('在线报表已保存到报表记录。'); completeBatch.current?.(); }
          catch(error) { setNotice(`保存失败，请重试：${String(error)}`); completeBatch.current?.(String(error)); }
          finally {setSaving(false);}
        }
      };
      frame.current?.contentWindow?.postMessage({ kind: 'open-sheet', bytes, snapshot, name, readonly, cellEditsOnly: !!onCellEdits,
        templateEditing: !!template.current, activeSheet: template.current?.activeSheet }, new URL(editor).origin, [port2, ...(bytes ? [bytes] : [])]);
    } catch { setOpenError('读取工作簿失败'); setNotice('读取工作簿失败，请重新打开。'); }
  }
  return <section aria-label={templateEditing ? '在线模板编辑器' : readonly ? '在线模板预览' : '在线报表编辑器'}>
    {!readonly && !templateEditing && <Space><Button disabled={!ready || batchBusy} loading={saving} onClick={() => {
      if (onCellEdits || runId) setSaving(true);
      channel.current?.postMessage('save');
    }}>保存在线报表</Button>
      {!onCellEdits && <Button disabled={!ready} loading={exporting} onClick={()=>{setExporting(true);channel.current?.postMessage('export');}}>导出 Excel</Button>}</Space>}
    {templateEditing && ready && <p>模板可编辑。单元格改动请点「保存模板」。</p>}
    {readonly && <p>当前表格供查看。{readonlyTitle === '自动报表预览' && '如需修改，请从结果详情进入「在线核对」。'}</p>}
    <p role="status">{notice}</p><iframe ref={frame} title={templateEditing ? '在线模板编辑器' : readonly ? readonlyTitle ?? '模板原件' : '在线报表'} src={templateEditing ? editor + '?mode=template-edit' : editor} className={styles.frame} onLoad={connect} />
  </section>;
}
