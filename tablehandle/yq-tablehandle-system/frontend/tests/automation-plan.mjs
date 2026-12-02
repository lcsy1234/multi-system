import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('浏览器增加产品 SKU 拆表后，组合按单品项列出且表头只填当前品项', {
  skip: !process.env.AUTOMATION_E2E_SKU_FIXTURE || !process.env.AUTOMATION_E2E_TOKEN,
}, async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage();
    const base = process.env.WORKBENCH_URL || 'http://127.0.0.1:6275';
    const original = new ExcelJS.Workbook();
    const sheet = original.addWorksheet('巡检');
    sheet.addRows([['品项：{当前产品}'], ['项目', '{执行任务}'], ['产线', '{产线}']]);
    const id = randomUUID();
    const name = `品项拆表 ${id.slice(0, 8)}`;
    const config = {
      bindings: { 巡检: { A1: 'sku_codes' } },
      columnLayouts: { 巡检: { mode: 'record', start: 'A2', end: 'B3', header: 'task_code', lines: { 3: 'line_code' } } },
    };
    const saved = await page.request.post(`${base}/api/report-templates`, { multipart: {
      metadata: JSON.stringify({ id, name, filename: '品项拆表.xlsx', source: 'ads_inspection_task_detail', config }),
      file: { name: '品项拆表.xlsx', mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        buffer: Buffer.from(await original.xlsx.writeBuffer()) },
    } });
    assert.ok(saved.ok(), await saved.text());
    const button = label => page.getByRole('button', { name: label, exact: true });
    await page.goto(`${base}/#online-report`);
    await button('自动巡检计划').click();
    await page.getByLabel('自动巡检访问密钥').fill(process.env.AUTOMATION_E2E_TOKEN);
    await button('登录自动巡检').click();
    await page.getByRole('combobox', { name: '选择已保存模板' }).fill(name);
    await page.getByText(`${name} · V1`, { exact: true }).click();
    await page.getByRole('combobox', { name: '附加拆表字段' }).click();
    await page.getByText('产品 SKU 编码（每个品项分别出表）', { exact: true }).click();
    await page.getByRole('combobox', { name: '附加拆表字段' }).press('Escape');
    await button('预览下一次取数').click();
    const preview = page.getByRole('region', { name: '自动取数预览' });
    await preview.getByText(/8 条记录 · 2 张结果表/).waitFor();
    await preview.getByText('F1 / SKU-A · 8 条', { exact: true }).waitFor();
    await preview.getByText('F1 / SKU-B · 1 条', { exact: true }).waitFor();
    const downloading = page.waitForEvent('download');
    await preview.getByText('下载样表', { exact: true }).click();
    const workbook = new ExcelJS.Workbook();
    await workbook.xlsx.readFile(await (await downloading).path());
    assert.equal(workbook.worksheets[0].getCell('A1').value, '品项：SKU-A');
  } finally { await browser.close(); }
});

const accessToken = process.env.AUTOMATION_E2E_TOKEN;

test('配置人预览授权工厂并发布、停用自动计划', { skip: !accessToken }, async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage();
    const base = process.env.WORKBENCH_URL || 'http://127.0.0.1:5575';
    const template = new ExcelJS.Workbook();
    template.addWorksheet('巡检').addRows([['任务', '', ''], ['工厂'], ['签字', '', '固定备注']]);
    const id = randomUUID();
    const name = `定时巡检 ${id.slice(0, 8)}`;
    const saved = await page.request.post(`${base}/api/report-templates`, {
      multipart: {
        metadata: JSON.stringify({
          id, name, filename: '定时巡检.xlsx', source: 'ads_inspection_task_detail',
          config: {
            columnLayouts: { 巡检: { mode: 'record', start: 'A1', end: 'C2', header: 'task_code', lines: { 2: 'factory_code' } } },
          },
        }),
        file: { name: '定时巡检.xlsx', mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
          buffer: Buffer.from(await template.xlsx.writeBuffer()) },
      },
    });
    assert.ok(saved.ok(), await saved.text());
    await page.goto(`${base}/#online-report`);
    await page.getByRole('button', { name: '自动巡检计划', exact: true }).click();
    await page.getByLabel('自动巡检访问密钥').fill(accessToken);
    await page.getByRole('button', { name: '登录自动巡检' }).click();
    await page.getByRole('combobox', { name: '选择已保存模板' }).fill(name);
    await page.getByText(`${name} · V1`, { exact: true }).click();
    await page.getByRole('button', { name: '预览下一次取数' }).click();
    const preview = page.getByRole('region', { name: '自动取数预览' });
    await preview.getByText(/1 条记录 · 1 张结果表/).waitFor();
    await preview.getByText('F2 · 无匹配数据，待核实').waitFor();
    const file = page.waitForEvent('download');
    await preview.getByText('下载样表').click();
    const workbook = new ExcelJS.Workbook();
    await workbook.xlsx.readFile(await (await file).path());
    assert.equal(workbook.worksheets[0].getCell('B1').value, 'A-0001');
    await page.getByRole('button', { name: '发布并启用' }).click();
    await page.getByText(/计划版本 1 · 下次/).waitFor();
    await page.getByRole('button', { name: '停用计划' }).click();
    await page.getByText('已停用', { exact: true }).waitFor();
    await page.getByText(/计划版本 2/).waitFor();
  } finally {
    await browser.close();
  }
});

test('纵向双行明细的自动预览与手动展开一致', { skip: !accessToken }, async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage();
    const base = process.env.WORKBENCH_URL || 'http://127.0.0.1:6075';
    const template = new ExcelJS.Workbook();
    const source = template.addWorksheet('双行明细');
    source.addRows([['模板'], ['工厂'], ['设备', '{项目}'], [null, '{测量}'], ['签字']]);
    source.mergeCells('A3:A4');
    source.getRow(4).height = 36;
    source.getCell('B4').font = { bold: true };
    source.getCell('C3').value = { formula: 'LEN(B3)+LEN("B3")+$D$1' };
    source.getCell('C5').value = { formula: 'SUM(C3:C4)' };
    source.pageSetup.printArea = 'A1:D5';
    const input = Buffer.from(await template.xlsx.writeBuffer());
    const id = randomUUID(), name = `行组巡检 ${id.slice(0, 8)}`;
    const config = {
      detailBands: { 双行明细: { start: 3, end: 4 } },
      bindings: { 双行明细: { B3: 'task_code', B4: 'factory_code' } },
      conditions: { 双行明细: [{ range: 'B4', mode: 'text', value: 'F1', color: '#C6EFCE' }] },
    };
    const saved = await page.request.post(`${base}/api/report-templates`, { multipart: {
      metadata: JSON.stringify({ id, name, filename: '行组巡检.xlsx', source: 'ads_inspection_task_detail', config }),
      file: { name: '行组巡检.xlsx', mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet', buffer: input },
    } });
    assert.ok(saved.ok(), await saved.text());
    await page.goto(`${base}/#online-report`);
    await page.getByRole('button', { name: '自动巡检计划', exact: true }).click();
    await page.getByLabel('自动巡检访问密钥').fill(accessToken);
    await page.getByRole('button', { name: '登录自动巡检' }).click();
    await page.getByRole('combobox', { name: '选择已保存模板' }).fill(name);
    await page.getByText(`${name} · V1`, { exact: true }).click();
    await page.getByRole('button', { name: '预览下一次取数' }).click();
    const preview = page.getByRole('region', { name: '自动取数预览' });
    await preview.getByText(/2 条记录 · 1 张结果表/).waitFor();
    const download = page.waitForEvent('download');
    await preview.getByText('下载样表').click();
    const auto = new ExcelJS.Workbook();
    await auto.xlsx.readFile(await (await download).path());
    const manualBytes = await page.evaluate(async bytes => {
      const { openSheets, exportWorkbook } = await import('/src/utils/templateSheet.ts');
      const { fillDetailRows } = await import('/src/utils/inspectionDetailRows.ts');
      const { expandConditions } = await import('/src/utils/reportConditions.ts');
      const file = new Blob([new Uint8Array(bytes)]);
      const [sheet] = await openSheets(file);
      const records = [{ task_code: 'A-0001', factory_code: 'F1' }, { task_code: 'A-0002', factory_code: 'F1' }];
      const layout = fillDetailRows(sheet, 3, records, {}, new Map([['B3', 'task_code'], ['B4', 'factory_code']]),
        (field, record) => ({ value: record[field] }), [], 4);
      layout.sheet.conditions = expandConditions([{ range: 'B4', mode: 'text', value: 'F1', color: '#C6EFCE' }], layout.sheet);
      const manual = await exportWorkbook(file, [layout.sheet], { [sheet.name]: layout.values });
      return Array.from(new Uint8Array(await manual.arrayBuffer()));
    }, Array.from(input));
    const manual = new ExcelJS.Workbook();
    await manual.xlsx.load(Buffer.from(manualBytes));
    const actual = auto.worksheets[0], expected = manual.worksheets[0];
    for (const address of ['A7', 'B3', 'B4', 'B5', 'B6']) assert.equal(actual.getCell(address).value, expected.getCell(address).value, address);
    assert.equal(actual.getCell('C5').formula, expected.getCell('C5').formula);
    assert.equal(actual.getCell('C7').formula, expected.getCell('C7').formula);
    assert.deepEqual(actual.model.merges.sort(), expected.model.merges.sort());
    assert.equal(actual.getRow(6).height, expected.getRow(6).height);
    assert.equal(actual.getCell('B6').font.bold, expected.getCell('B6').font.bold);
    assert.equal(actual.pageSetup.printArea, 'A1:D7');
    const refs = book => book.conditionalFormattings.map(format => format.ref.replace(/^(\w+):(\1)$/, '$1')).sort();
    assert.deepEqual(refs(actual), refs(expected));
  } finally { await browser.close(); }
});
