import { ImageSourceType, LocaleType, Univer, mergeLocales } from '@univerjs/core';
import { FUniver } from '@univerjs/core/facade';
import { UniverSheetsCorePreset } from '@univerjs/preset-sheets-core';
import zhCN from '@univerjs/preset-sheets-core/locales/zh-CN';
import '@univerjs/preset-sheets-core/lib/index.css';
import { UniverSheetsDrawingPreset } from '@univerjs/preset-sheets-drawing';
import drawingCN from '@univerjs/preset-sheets-drawing/locales/zh-CN';
import { UniverSheetsConditionalFormattingPreset } from '@univerjs/preset-sheets-conditional-formatting';
import conditionsCN from '@univerjs/preset-sheets-conditional-formatting/locales/zh-CN';
import '@univerjs/preset-sheets-conditional-formatting/lib/index.css';
import '@univerjs/preset-sheets-drawing/lib/index.css';
import { snapshotFromExcel } from './snapshot.mjs';
import { exportCurrentWorkbook } from './export.mjs';
import { separateSignatureFields } from './signature.mjs';
import { workbookCellEdits } from './cell-edits.mjs';
import { bindTemplateEditing } from './template-editing.mjs';

window.addEventListener('message', async function open(event) {
  if (event.source !== window.parent || event.data?.kind !== 'open-sheet' || !event.ports[0]) return;
  window.removeEventListener('message', open);
  const port = event.ports[0];
  try {
    const { bytes, snapshot, name, readonly, cellEditsOnly, templateEditing, activeSheet } = event.data;
    const data = snapshot ? { snapshot, pictures: [] } : await snapshotFromExcel(bytes, name);
    const univer = new Univer({ locale: LocaleType.ZH_CN, locales: { [LocaleType.ZH_CN]: mergeLocales(zhCN,drawingCN,conditionsCN) } });
    for (const plugin of [...UniverSheetsCorePreset({ container: 'grid', toolbar: !readonly && !cellEditsOnly && !templateEditing, disableAutoFocus: true, menu:{'sheet.operation.open.conditional.formatting.panel':{hidden:true}} }).plugins,...UniverSheetsDrawingPreset().plugins,...UniverSheetsConditionalFormattingPreset().plugins]) {
      univer.registerPlugin(...(Array.isArray(plugin) ? plugin : [plugin]));
    }
    const api = FUniver.newAPI(univer);
    const rendered = new Promise(resolve => {
      api.addEvent(api.Event.LifeCycleChanged, ({stage}) => { if (stage >= api.Enum.LifecycleStages.Rendered) resolve(); });
    });
    if (!readonly && !cellEditsOnly && !templateEditing) separateSignatureFields(data.snapshot);
    const workbook = api.createWorkbook(data.snapshot);
    await rendered;
    for (const picture of data.pictures) {
      const sheet = workbook.getSheetBySheetId(picture.id);
      const image = await sheet.newOverGridImage().setSource(picture.src,ImageSourceType.BASE64).setRow(picture.row).setColumn(picture.col)
        .setColumnOffset(picture.x).setRowOffset(picture.y).setWidth(picture.w).setHeight(picture.h).buildAsync();
      sheet.insertImages([image]);
    }
    if (readonly) workbook.setEditable(false);
    const selectSheet = name => {
      const target = name && workbook.getSheetByName(name);
      if (target && workbook.getActiveSheet().getSheetName() !== name) workbook.setActiveSheet(target);
    };
    selectSheet(activeSheet);
    const flushTemplate = templateEditing && bindTemplateEditing(api, workbook, port);
    let saved = cellEditsOnly ? structuredClone(workbook.save()) : undefined;
    let submitted;
    port.onmessage = async ({ data: message }) => {
      if (message?.kind === 'select-sheet') selectSheet(message.name);
      if (message === 'flush-template' && flushTemplate) {
        try {
          await flushTemplate();
          port.postMessage({ kind: 'template-flushed' });
        } catch (error) {
          port.postMessage({ kind: 'template-flushed', error: error.message });
        }
      }
      if (message === 'saved-edits' && submitted) {
        saved = submitted;
        submitted = undefined;
      }
      if(message==='export' && !readonly) {
        try {
          await workbook.endEditingAsync(true);
          const bytes=await exportCurrentWorkbook(workbook,data.snapshot.printSettings);port.postMessage({kind:'exported',bytes});
        } catch(error) { port.postMessage({kind:'error',message:'Excel 导出失败：'+error.message}); }
      }
      if (message === 'save' && !readonly) {
        try {
          await workbook.endEditingAsync(true);
          if (cellEditsOnly) {
            submitted = structuredClone(workbook.save());
            port.postMessage({ kind: 'cell-edits', edits: workbookCellEdits(saved, submitted) });
          } else {
            port.postMessage({ kind: 'snapshot', snapshot: {...workbook.save(),printSettings:data.snapshot.printSettings} });
          }
        } catch (error) { port.postMessage({ kind: 'error', message: error.message || '无法保存工作簿，请确认当前单元格后重试。' }); }
      }
    };
    port.postMessage({ kind: 'ready', templateEditable: Boolean(templateEditing && !readonly) });
    window.addEventListener('pagehide', () => { port.close(); univer.dispose(); }, { once: true });
  } catch (error) { port.postMessage({ kind: 'error', message: '工作簿打开失败：' + error.message }); }
});
