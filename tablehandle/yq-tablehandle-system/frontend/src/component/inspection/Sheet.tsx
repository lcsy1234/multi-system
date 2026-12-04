import { useMemo, useState, useRef, type ReactNode } from "react";
import { Button } from "antd";
import { colName, type SheetView } from "../../utils/templateSheet";
import {conditionFill} from '../../utils/reportConditions';
import styles from "./Sheet.module.less";

export default function Sheet({
  view,
  edits,
  annotations,
  onUnbind,
  onResize,
  onEdit,
  renderEditor,
  allowFormulaEdit,
  canEdit,
  label = onEdit ? "模板草稿" : "原件",
  isSelected,
}: {
  view: SheetView;
  edits?: Record<string, string>;
  annotations?: Record<string, { key: string; label?: string; value?: string }>;
  onResize?: (column: number, pixels: number) => void;
  onUnbind?: (address: string) => void;
  onEdit?: (address: string, text: string) => void;
  allowFormulaEdit?: boolean;
  renderEditor?: (address: string, originalText: string) => ReactNode;
  canEdit?: (address: string, originalText: string) => boolean;
  label?: string;
  isSelected?: (address:string)=>boolean;
}) {
  const extension = useMemo(() => {
    if (annotations) return { spans: new Map<string, number>(), columns: 0 };
    const measure = document.createElement("canvas").getContext("2d");
    const spans = new Map<string, number>();
    let columns = 0;
    view.rows.forEach((row, index) => {
      const cell = row.cells[row.cells.length - 1];
      if (!measure || !cell || cell.address !== `${view.lastColumn}${index + 1}` || cell.colSpan || cell.style.whiteSpace !== "pre" || cell.style.textAlign !== "left" || annotations?.[cell.address]) return;
      const text = edits?.[cell.address] ?? cell.text;
      if (!text) return;
      measure.font = `${cell.style.fontStyle || "normal"} ${cell.style.fontWeight || 400} ${cell.style.fontSize || "13px"} ${cell.style.fontFamily || "sans-serif"}`;
      const extra = Math.min(32, Math.ceil((measure.measureText(text).width + 8 - view.widths[view.widths.length - 1]) / view.defaultWidth));
      if (extra > 0) { spans.set(cell.address, extra); columns = Math.max(columns, extra); }
    });
    return { spans, columns };
  }, [view, edits, annotations]);
  const widths = [...view.widths, ...Array<number>(extension.columns).fill(view.defaultWidth)];
  const drag = useRef<{index:number; x:number; width:number}>();
  const [live, setLive] = useState<{index:number; width:number}>();
  if (live) widths[live.index] = live.width;
  const limit = (width:number) => Math.min(1200,Math.max(24,Math.round(width)));
  return (
    <div className={styles.root}>
      <h3>{label}</h3>
      <div className={styles.viewport}>
        <table
          aria-label={label}
          className={styles.table}
          style={{
            width: widths.reduce((sum, width) => sum + width, 0),
          }}
        >
          <colgroup>
            {widths.map((width, index) => (
              <col key={index} style={{ width }} />
            ))}
          </colgroup>
          {onResize && <thead><tr>{view.widths.map((width,index) => <th key={index}>{colName(index+1)}
            <span className={styles.resize} role="separator" aria-orientation="vertical" tabIndex={0}
              aria-label={`调整 ${colName(index+1)} 列宽`} aria-valuenow={Math.round(widths[index])} aria-valuemin={24} aria-valuemax={1200}
              onKeyDown={e=>{if(e.key==='ArrowRight'||e.key==='ArrowLeft'){e.preventDefault();onResize(index+1,limit(width+(e.key==='ArrowRight'?8:-8)));}}}
              onPointerDown={e=>{if(e.button!==0)return;e.preventDefault();e.currentTarget.setPointerCapture(e.pointerId);drag.current={index,x:e.clientX,width};}}
              onPointerMove={e=>{const d=drag.current;if(d?.index===index)setLive({index,width:limit(d.width+e.clientX-d.x)});}}
              onPointerUp={e=>{const d=drag.current;if(d?.index===index && e.clientX!==d.x)onResize(index+1,limit(d.width+e.clientX-d.x));drag.current=undefined;setLive(undefined);}}
              onLostPointerCapture={()=>{drag.current=undefined;setLive(undefined);}} />
          </th>)}</tr></thead>}
          <tbody>
            {view.rows.map((row, index) => (
              <tr key={index} style={{ height: `${row.height}pt` }}>
                {row.cells.map((cell, position) => {
                  const text = edits?.[cell.address] ?? cell.text;
                  const backgroundColor=conditionFill(view.conditions,cell.address,text);
                  const note = annotations?.[cell.address];
                  const editable = onEdit && (!cell.formula || allowFormulaEdit) && (!canEdit || canEdit(cell.address, cell.text));
                  const editor = (!cell.formula || allowFormulaEdit) && renderEditor?.(cell.address, cell.text);
                  const spill = !!text && cell.style.whiteSpace === "pre" && !editor && !note && !cell.colSpan && cell.style.textAlign === "left" && position === row.cells.length - 1;
                  return (
                    <td
                      key={cell.address}
                      data-address={cell.address}
                      onClick={editable && !editor ? () => onEdit(cell.address, edits?.[cell.address] ?? (cell.formulaText ? "="+cell.formulaText : text)) : undefined}
                      style={{
                        ...cell.style,
                        ...(annotations ? { whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' } : {}),
                        ...(backgroundColor ? {backgroundColor} : {}),
                        ...(isSelected?.(cell.address) ? {boxShadow:'inset 0 0 0 2px #1677ff'} : {}),
                        overflow: editor || (!annotations && spill) ? "visible" : "hidden",
                      }}
                      rowSpan={cell.rowSpan}
                      colSpan={cell.colSpan ?? (extension.spans.get(cell.address) ?? 0) + 1}
                    >
                      {editor || (editable ? (
                        <button
                          type="button"
                          aria-label={label === "本次报表" ? `编辑报表 ${cell.address}` : label === "原件" ? `编辑对应草稿 ${cell.address}` : `编辑 ${cell.address}`}
                          className={styles.editCell}
                        >
                          <span className={spill ? styles.spill : undefined}>{text}</span>
                        </button>
                      ) : (
                        text
                      ))}
                      {note && <div className="cell-binding">
                        <strong>已绑定{note.label && ` · ${note.label}`}</strong>
                        <code>{note.key}</code>
                        {onUnbind && <Button className="unbind-cell" type="text" size="small" title="取消绑定" aria-label={`取消绑定 ${cell.address}`} onClick={event => {
                          event.stopPropagation();
                          onUnbind(cell.address);
                        }}>×</Button>}
                        {note.value !== undefined && <span>取值：{note.value}</span>}
                      </div>}
                    </td>
                  );
                })}
                {Array.from({ length: extension.columns - (extension.spans.get(`${view.lastColumn}${index + 1}`) ?? 0) }, (_, column) => <td key={`grid-${column}`} aria-hidden="true" className={styles.gridCell} />)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
