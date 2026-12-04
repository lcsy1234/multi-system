import { strFromU8, strToU8, unzipSync, zipSync } from "fflate";
import { format } from "ssf";
import { detailFormula } from './detailFormula';
import {excelCondition, type FormatRule} from './reportConditions';
import {colName,coords} from './sheetAddress';
export {colName,coords} from './sheetAddress';
import type { CSSProperties } from "react";

const main = "http://schemas.openxmlformats.org/spreadsheetml/2006/main";
const relations =
  "http://schemas.openxmlformats.org/officeDocument/2006/relationships";
const elements = (node: Element | Document | undefined, name: string) =>
  Array.from(node?.getElementsByTagNameNS(main, name) || []);
const first = (node: Element | undefined, name: string) =>
  elements(node, name)[0];
const attr = (node: Element | undefined, key: string) =>
  node?.getAttribute(key) ?? "";
const numeric = (node: Element | undefined, key: string, fallback: number) =>
  Number(attr(node, key) || fallback);

function parseXml(bytes: Uint8Array | undefined) {
  if (!bytes) throw Error("原件缺少必要的工作簿内容");
  const xml = new DOMParser().parseFromString(
    strFromU8(bytes),
    "application/xml",
  );
  if (xml.doctype || xml.querySelector("parsererror"))
    throw Error("原件的 XML 格式不受支持");
  return xml;
}

function argb(node: Element | undefined) {
  const value = attr(node, "rgb");
  return /^[\da-f]{8}$/i.test(value) ? "#" + value.slice(2) : undefined;
}

function styleList(xml: Document | undefined) {
  const fonts = elements(xml, "font"),
    fills = elements(xml, "fill"),
    borders = elements(xml, "border");
  const formats = new Map(
    elements(xml, "numFmt").map((item) => [
      numeric(item, "numFmtId", 0),
      attr(item, "formatCode"),
    ]),
  );
  return elements(elements(xml, "cellXfs")[0], "xf").map((format) => {
    const font = fonts[numeric(format, "fontId", 0)],
      fill = fills[numeric(format, "fillId", 0)],
      border = borders[numeric(format, "borderId", 0)];
    const alignment = first(format, "alignment"),
      horizontal = attr(alignment, "horizontal"),
      vertical = attr(alignment, "vertical");
    const style: CSSProperties = {
      whiteSpace: ["1", "true"].includes(attr(alignment, "wrapText")) ? "pre-wrap" : "pre",
      fontFamily: attr(first(font, "name"), "val") || undefined,
      fontSize: attr(first(font, "sz"), "val")
        ? attr(first(font, "sz"), "val") + "pt"
        : undefined,
      fontWeight: first(font, "b") ? 700 : undefined,
      fontStyle: first(font, "i") ? "italic" : undefined,
      color: argb(first(font, "color")),
      backgroundColor: argb(first(fill, "fgColor")),
      textAlign: horizontal.startsWith("center")
        ? "center"
        : horizontal === "right"
          ? "right"
          : "left",
      verticalAlign:
        vertical === "center"
          ? "middle"
          : vertical === "top"
            ? "top"
            : "bottom",
    };
    for (const edge of ["top", "left", "bottom", "right"]) {
      const line = first(border, edge),
        kind = attr(line, "style");
      if (kind)
        Object.assign(style, {
          ["border" + edge[0].toUpperCase() + edge.slice(1)]:
            `${kind === "thick" ? 3 : kind === "medium" ? 2 : 1}px ${kind === "dashed" ? "dashed" : kind === "dotted" ? "dotted" : "solid"} ${argb(first(line, "color")) || "#444"}`,
        });
    }
    const formatId = numeric(format, "numFmtId", 0);
    return { style, numberFormat: formats.get(formatId) || formatId };
  });
}

type ViewCell = {
  address: string;
  text: string;
  formula: boolean;
  formulaText?: string;
  styleSource?: string;
  style: CSSProperties;
  rowSpan?: number;
  colSpan?: number;
};
export type SheetView = {
  repeatedCells?: Record<string,string>;
  conditions?: FormatRule[];
  detailExpansion?: {prototype:number;end?:number;extra:number};
  path: string;
  name: string;
  widths: number[];
  defaultWidth: number;
  lastColumn: string;
  rows: { height: number; cells: ViewCell[] }[];
};

// Legacy report templates use $caption[].Field for detail rows and $caption.Field for headers.
export function normalizeReportMarker(text: string) {
  return text.replace(/\$([\p{L}\p{N}_]+)(\[\])?\.([A-Za-z_][A-Za-z0-9_]*)/gu,
    (_, caption, detail, field) => detail ? `{明细.${caption}.${field}变量}` : `{${caption}.${field}}`);
}

export function bindingTargets(sheet: SheetView, addresses: string[], edits: Record<string, string> = {}) {
  const cells = new Map(sheet.rows.flatMap(row => row.cells.map(cell => [cell.address, cell] as const)));
  const targets = new Map<string, string>();
  const writable = (address: string) => {
    const cell = cells.get(address);
    const text = edits[address] ?? cell?.text ?? "";
    return cell && !cell.formula && (!text.trim() || /\{[^{}]+\}/.test(normalizeReportMarker(text)));
  };
  for (const address of addresses) {
    const cell = cells.get(address);
    if (!cell || cell.formula) continue;
    if (writable(address)) targets.set(address, address);
    else {
      const {row, col} = coords(address);
      const below = colName(col) + (row + (cell.rowSpan ?? 1));
      if (writable(below)) targets.set(address, below);
      else {
        const right=colName(col+(cell.colSpan ?? 1))+row;
        if(writable(right)) targets.set(address,right);
      }
    }
  }
  return targets;
}

export function templateFieldName(sheet: SheetView, address: string, text: string, edits?: Record<string, string>, preferHeading = false) {
  const caption = text.replace(/\{[^{}]+\}/g, "").trim().replace(/[：:]$/, "").trim();
  if (caption) return caption;
  if (!text.trim() && !preferHeading) return "空白单元格";
  const { row, col } = coords(address);
  const above = sheet.rows[row - 2]?.cells.find(cell => {
    const start = coords(cell.address).col;
    return col >= start && col < start + (cell.colSpan ?? 1);
  });
  const heading = above && (edits?.[above.address] ?? above.text).trim();
  return heading && !heading.includes("{") ? (preferHeading ? heading : `${heading} ${text.trim()}`) : text.trim() || "空白单元格";
}

function sheetView(
  path: string,
  name: string,
  xml: Document,
  strings: string[],
  styles: ReturnType<typeof styleList>,
  date1904: boolean,
  budget: { remaining: number },
): SheetView {
  let height = 1,
    width = 1;
  const cells = new Map<string, ViewCell>(),
    hidden = new Set<string>(),
    heights = new Map<number, number>();
  function bounds(address: string) {
    const point = coords(address);
    height = Math.max(height, point.row);
    width = Math.max(width, point.col);
    if (height * width > 12000)
      throw Error(`工作表「${name}」过大，请选择空白模板而非业务数据文件`);
    return point;
  }
  function blank(address: string): ViewCell {
    return { address, text: "", formula: false, style: {} };
  }
  for (const row of elements(xml, "row"))
    heights.set(numeric(row, "r", 0), numeric(row, "ht", 0));
  for (const cell of elements(xml, "c")) {
    const address = attr(cell, "r");
    bounds(address);
    const type = attr(cell, "t"),
      value = first(cell, "v")?.textContent || "";
    const config = styles[numeric(cell, "s", 0)];
    let text =
      type === "s"
        ? (strings[Number(value)] ?? "")
        : type === "inlineStr"
          ? elements(cell, "t")
              .map((part) => part.textContent)
              .join("")
          : value;
    if (
      (!type || type === "n") &&
      value !== "" &&
      config?.numberFormat &&
      Number.isFinite(Number(value))
    )
      text = format(config.numberFormat, Number(value), { date1904 });
    cells.set(address, {
      address,
      text,
      formula: !!first(cell, "f"),
      formulaText: first(cell, "f")?.textContent ?? undefined,
      style: config?.style || {},
    });
  }
  for (const merge of elements(xml, "mergeCell")) {
    const [start, end] = attr(merge, "ref").split(":");
    const from = bounds(start),
      to = bounds(end || start);
    const master = cells.get(start) || blank(start);
    master.rowSpan = to.row - from.row + 1;
    master.colSpan = to.col - from.col + 1;
    cells.set(start, master);
    for (let row = from.row; row <= to.row; row++)
      for (let col = from.col; col <= to.col; col++)
        if (row !== from.row || col !== from.col) {
          const covered = colName(col) + row;
          if (hidden.has(covered)) throw Error("模板包含重叠的合并区域");
          hidden.add(covered);
        }
  }
  const defaults = elements(xml, "sheetFormatPr")[0];
  budget.remaining -= height * width;
  if (budget.remaining < 0) throw Error("模板所有工作表合计超过 24000 格");
  const defaultWidth = numeric(defaults, "defaultColWidth", 9) * 7 + 5;
  const widths = Array<number>(width).fill(defaultWidth);
  for (const col of elements(xml, "col"))
    for (
      let pos = Math.max(1, numeric(col, "min", 1));
      pos <= Math.min(width, numeric(col, "max", 1));
      pos++
    )
      widths[pos - 1] = numeric(col, "width", 9) * 7 + 5;
  return {
    path,
    name,
    widths,
    defaultWidth,
    lastColumn: colName(width),
    rows: Array.from({ length: height }, (_, position) => {
      const row = position + 1;
      return {
        height: heights.get(row) || numeric(defaults, "defaultRowHeight", 15),
        cells: Array.from(
          { length: width },
          (_, column) => colName(column + 1) + row,
        )
          .filter((address) => !hidden.has(address))
          .map((address) => cells.get(address) || blank(address)),
      };
    }),
  };
}

export async function openSheets(original: Blob) {
  if (original.size > 8 * 1024 * 1024)
    throw Error("请选择不超过 8 MB 的 XLSX 模板原件");
  let total = 0;
  let archiveSize=0;
  const parts = unzipSync(new Uint8Array(await original.arrayBuffer()), {
    filter: (entry) => {
      archiveSize+=entry.originalSize;
      if(archiveSize>64*1024*1024) throw Error('模板解压后过大');
      if (
        !/^xl\/(workbook\.xml|_rels\/workbook\.xml\.rels|styles\.xml|sharedStrings\.xml|worksheets\/[^/]+\.xml)$/.test(
          entry.name,
        )
      )
        return false;
      total += entry.originalSize;
      if (total > 32 * 1024 * 1024) throw Error("模板解压后过大");
      return true;
    },
  });
  const workbook = parseXml(parts["xl/workbook.xml"]);
  const links = new Map(
    Array.from(
      parseXml(parts["xl/_rels/workbook.xml.rels"]).getElementsByTagNameNS(
        "*",
        "Relationship",
      ),
    ).map((link) => [attr(link, "Id"), attr(link, "Target")]),
  );
  const strings = parts["xl/sharedStrings.xml"]
    ? elements(parseXml(parts["xl/sharedStrings.xml"]), "si").map((item) =>
        elements(item, "t")
          .map((text) => text.textContent)
          .join(""),
      )
    : [];
  const styles = styleList(
    parts["xl/styles.xml"] && parseXml(parts["xl/styles.xml"]),
  );
  const sheets = elements(workbook, "sheet"),
    budget = { remaining: 24000 };
  if (sheets.length > 32) throw Error("一份模板最多支持 32 张工作表");
  const date1904 = ["1", "true"].includes(
    attr(elements(workbook, "workbookPr")[0], "date1904"),
  );
  const views = sheets.map((sheet) => {
    const target = links.get(sheet.getAttributeNS(relations, "id") || "") || "";
    const path = new URL(target, "https://local.invalid/xl/workbook.xml").pathname.slice(1);
    return sheetView(
      path,
      attr(sheet, "name"),
      parseXml(parts[path]),
      strings,
      styles,
      date1904,
      budget,
    );
  });
  if (!views.length) throw Error("原件中没有可读取的工作表");
  return views;
}

export async function exportWorkbook(original: Blob, sheets: SheetView[], values: Record<string, Record<string, string>>, manual?: Record<string,Record<string,string>>, columnWidths?: Record<string,Record<number,number>>) {
  let total = 0;
  const parts = unzipSync(new Uint8Array(await original.arrayBuffer()), { filter(entry) {
    total += entry.originalSize;
    if (total > 64 * 1024 * 1024) throw Error("模板解压后过大");
    return true;
  } });
  if(sheets.some(sheet=>sheet.detailExpansion?.extra)) {
    for(const sheet of sheets) if(sheet.rows.some(row=>row.cells.some(cell=>cell.formulaText?.includes('!')))) throw Error('跨表引用无法安全随明细展开，请调整模板后生成');
    if(Object.keys(parts).some(path=>/^xl\/(charts|pivotTables|externalLinks)\//.test(path))) throw Error('模板含图表、透视表或外部链接，暂不支持安全展开明细');
  }
  for (const sheet of sheets) {
    const changes = Object.entries({...values[sheet.name], ...manual?.[sheet.name]});
    const widths = Object.entries(columnWidths?.[sheet.name] ?? {});
    if (!widths.length && !changes.length && !sheet.detailExpansion?.extra && !sheet.conditions?.length) continue;
    const xml = parseXml(parts[sheet.path]);
    const data = elements(xml, "sheetData")[0];
    if (widths.length) {
      let cols = elements(xml, 'cols')[0];
      if (!cols) { cols = xml.createElementNS(main,'cols'); data.parentNode!.insertBefore(cols,data); }
      for (const [key, pixels] of widths) {
        const column = Number(key);
        const defs = elements(cols,'col');
        const old = defs.find(def => numeric(def,'min',1)<=column && numeric(def,'max',1)>=column);
        const updated = old ? old.cloneNode(true) as Element : xml.createElementNS(main,'col');
        if (old) {
          for (const [from,to] of [[numeric(old,'min',1),column-1],[column+1,numeric(old,'max',1)]]) {
            if (from>to) continue;
            const part = old.cloneNode(true) as Element;
            part.setAttribute('min',String(from)); part.setAttribute('max',String(to)); cols.insertBefore(part,old);
          }
          old.remove();
        }
        updated.setAttribute('min',key); updated.setAttribute('max',key);
        updated.setAttribute('width',String((pixels-5)/7)); updated.setAttribute('customWidth','1');
        cols.insertBefore(updated,elements(cols,'col').find(def=>numeric(def,'min',1)>column) ?? null);
      }
    }
    if (sheet.detailExpansion?.extra) {
      const {prototype,extra,end=prototype} = sheet.detailExpansion;
      const height=end-prototype+1;
      const relPath=sheet.path.replace(/([^/]+)$/, '_rels/$1.rels');
      if(elements(xml,'drawing').length && parts[relPath]) {
        const links=Array.from(parseXml(parts[relPath]).getElementsByTagNameNS('*','Relationship'));
        for(const link of links.filter(item=>attr(item,'Type').endsWith('/drawing'))) {
          const path=new URL(attr(link,'Target'),`https://local.invalid/${sheet.path}`).pathname.slice(1);
          const drawing=parseXml(parts[path]);
          if(Array.from(drawing.getElementsByTagNameNS('*','row')).some(anchor=>Number(anchor.textContent)+1>=prototype)) throw Error(`${sheet.name}：图片覆盖明细区或表尾，暂不支持安全移动，请将图片移至表头`);
        }
      }
      for (const name of ['tableParts','conditionalFormatting','dataValidations','autoFilter','hyperlinks']) if(elements(xml,name).length) throw Error(`${sheet.name}：明细展开暂不支持 ${name}，请调整模板`);
      const shift = (address:string, offset:number) => address.replace(/\d+$/, number=>String(Number(number)+offset));
      const moveRow = (row:Element,offset:number,copyOffset:number) => {
        const footer=Number(attr(row,'r'))>end;
        row.setAttribute('r',String(Number(attr(row,'r'))+offset));
        for (const cell of elements(row,'c')) {
          cell.setAttribute('r',shift(attr(cell,'r'),offset));
          const formula=first(cell,'f');
          if(formula) {
            if(formula.hasAttribute('t')) throw Error(`${sheet.name}：暂不支持展开共享或数组公式`);
            formula.textContent=detailFormula(formula.textContent ?? '',end,extra,copyOffset,footer);
            first(cell,'v')?.remove();
          }
        }
      };
      const originals=elements(data,'row');
      const band=originals.filter(row=>Number(attr(row,'r'))>=prototype && Number(attr(row,'r'))<=end);
      const next=originals.find(row=>Number(attr(row,'r'))>end) ?? null;
      for(let offset=height;offset<=extra;offset+=height) for(const row of band) {
        const copy=row.cloneNode(true) as Element; moveRow(copy,offset,offset); data.insertBefore(copy,next);
      }
      for (const row of originals) {
        const number = Number(attr(row,'r'));
        moveRow(row,number>end ? extra : 0,0);
      }
      for (const merge of elements(xml,'mergeCell')) {
        const range = attr(merge,'ref').split(':');
        const [top,bottom]=range.map(address=>coords(address).row);
        if ((top<prototype && bottom>=prototype)||(top<=end && bottom>end)) throw Error(`${sheet.name}：合并区域 ${range.join(':')} 跨越明细区边界，请重新选择完整行组`);
        if (top>=prototype && bottom<=end) {
          for(let offset=height;offset<=extra;offset+=height) {
            const copy=merge.cloneNode(true) as Element; copy.setAttribute('ref',range.map(address=>shift(address,offset)).join(':')); merge.parentNode!.appendChild(copy);
          }
        } else merge.setAttribute('ref',range.map(address=>coords(address).row>end ? shift(address,extra) : address).join(':'));
      }
      const merges=elements(xml,'mergeCells')[0];
      merges?.setAttribute('count',String(elements(merges,'mergeCell').length));
      elements(xml,'dimension')[0]?.setAttribute('ref',`A1:${sheet.lastColumn}${sheet.rows.length}`);
    }
    const rows = new Map(elements(data, "row").map(row => [Number(attr(row, "r")), row]));
    const cells = new Map(elements(data, "c").map(cell => [attr(cell, "r"), cell]));
    const copies = sheet.rows.flatMap(row=>row.cells.filter(cell=>cell.styleSource));
    const copiedCells = new Map(copies.map(cell=>[cell.address,cell.styleSource!]));
    if (copies.length) {
      const dimension=elements(xml,"dimension")[0];
      dimension?.setAttribute("ref", "A1:"+sheet.lastColumn+sheet.rows.length);
      let cols=elements(xml,"cols")[0];
      if (!cols) {cols=xml.createElementNS(main,"cols"); data.parentNode!.insertBefore(cols,data);}
      const firstNew = Math.min(...copies.map(cell=>coords(cell.address).col));
      // Default column definitions can already extend past the used range.
      for(const def of elements(cols,"col")) {
        const start=numeric(def,"min",1), end=numeric(def,"max",1);
        if(end<firstNew || start>sheet.widths.length) continue;
        if(end>sheet.widths.length) {
          const tail=def.cloneNode(true) as Element;
          tail.setAttribute("min",String(sheet.widths.length+1)); cols.appendChild(tail);
        }
        if(start>=firstNew) def.remove(); else def.setAttribute("max",String(firstNew-1));
      }
      for(let col=firstNew;col<=sheet.widths.length;col++){
        const def=xml.createElementNS(main,"col");
        def.setAttribute("min",String(col)); def.setAttribute("max",String(col));
        def.setAttribute("width",String((sheet.widths[col-1]-5)/7));def.setAttribute("customWidth","1");
        cols.insertBefore(def,elements(cols,"col").find(item=>numeric(item,"min",1)>col) ?? null);
      }
    }
    const changed = new Set(changes.map(([address])=>address));
    for(const cell of copies) if(!changed.has(cell.address)) changes.push([cell.address,""]);
    for (const [address, value] of changes) {
      const point = coords(address);
      let row = rows.get(point.row);
      if (!row) {
        row = xml.createElementNS(main, "row"); row.setAttribute("r", String(point.row));
        data.insertBefore(row, elements(data, "row").find(next => Number(attr(next, "r")) > point.row) ?? null);
        rows.set(point.row, row);
      }
      let cell = cells.get(address);
      if (!cell) {
        cell = xml.createElementNS(main, "c"); cell.setAttribute("r", address);
        row.insertBefore(cell, elements(row, "c").find(next => coords(attr(next, "r")).col > point.col) ?? first(row,"extLst") ?? null);
      }
      const originalStyle = cells.get(copiedCells.get(address) ?? "")?.getAttribute("s");
      if(originalStyle) cell.setAttribute("s",originalStyle);
      const userEdited = Object.prototype.hasOwnProperty.call(manual?.[sheet.name] ?? {},address);
      if(userEdited) first(cell,"f")?.remove();
      if (first(cell, "f")) throw Error(`不能覆盖公式：${sheet.name} ${address}`);
      cell.setAttribute("t", "inlineStr");
      for (const child of Array.from(cell.children)) if (["v", "is"].includes(child.localName)) child.remove();
      if(userEdited && value.startsWith("=") && value.length>1) {
        cell.removeAttribute("t");
        const formula=xml.createElementNS(main,"f");formula.textContent=value.slice(1);
        cell.insertBefore(formula,cell.firstChild);
        continue;
      }
      const inline = xml.createElementNS(main, "is"), text = xml.createElementNS(main, "t");
      text.setAttributeNS("http://www.w3.org/XML/1998/namespace", "xml:space", "preserve");
      text.textContent = value; inline.appendChild(text); cell.insertBefore(inline, cell.firstChild);
    }
    if(sheet.conditions?.length) writeConditions(parts,xml,sheet.conditions);
    parts[sheet.path] = strToU8(new XMLSerializer().serializeToString(xml));
  }
  return new Blob([new Uint8Array(zipSync(parts))], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" });
}

function writeConditions(parts:Record<string,Uint8Array>, xml:Document,rules:FormatRule[]) {
  const styles=parseXml(parts['xl/styles.xml']);
  const append=(parent:Element,name:string)=>parent.appendChild(parent.ownerDocument.createElementNS(main,name));
  function ordered(doc:Document,name:string,later:string[]) {
    return doc.documentElement.insertBefore(doc.createElementNS(main,name),Array.from(doc.documentElement.children).find(child=>later.includes(child.localName)) ?? null);
  }
  const dxfs=elements(styles,'dxfs')[0] ?? ordered(styles,'dxfs',['tableStyles','colors','extLst']);
  const ids=new Map<string,number>();
  for(const old of elements(xml,'cfRule')) old.setAttribute('priority',String(Number(old.getAttribute('priority'))+rules.length));
  rules.forEach((rule,index)=>{
    let id=ids.get(rule.color);
    if(id===undefined) {
      id=dxfs.children.length;ids.set(rule.color,id);
      const pattern=append(append(append(dxfs,'dxf'),'fill'),'patternFill');
      append(pattern,'bgColor').setAttribute('rgb','FF'+rule.color.slice(1));
    }
    const group=ordered(xml,'conditionalFormatting',['dataValidations','hyperlinks','printOptions','pageMargins','pageSetup','headerFooter','rowBreaks','colBreaks','customProperties','cellWatches','ignoredErrors','smartTags','drawing','legacyDrawing','legacyDrawingHF','drawingHF','picture','oleObjects','controls','webPublishItems','tableParts','extLst']);
    group.setAttribute('sqref',rule.range);
    const cf=append(group,'cfRule'); cf.setAttribute('type','expression');cf.setAttribute('dxfId',String(id));cf.setAttribute('priority',String(index+1));
    append(cf,'formula').textContent=excelCondition(rule);
  });
  dxfs.setAttribute('count',String(dxfs.children.length));parts['xl/styles.xml']=strToU8(new XMLSerializer().serializeToString(styles));
}
