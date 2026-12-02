import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const token = process.env.AUTOMATION_E2E_TOKEN;

test('浏览器配置双列块，手动出表与自动预览保留合并、公式及备注', { skip: !token }, async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage({ viewport: { width: 1500, height: 960 } });
    const base = process.env.WORKBENCH_URL || 'http://127.0.0.1:6075';
    const original = new ExcelJS.Workbook();
    const sheet = original.addWorksheet('多列巡检');
    sheet.addRows([['模板'], ['项目', '{批次}', '', '固定备注'], ['读数', '{值}']]);
    sheet.mergeCells('B2:C2');
    sheet.mergeCells('A1:C1');
    sheet.getCell('C3').value = { formula: 'LEN(B3)+LEN("B3")+$A$1' };
    sheet.getColumn(2).width = 17;
    sheet.getColumn(3).width = 23;
    sheet.getCell('B3').font = { bold: true };
    sheet.pageSetup.printArea = 'A1:D3';
    const name = `多列块-${randomUUID().slice(0, 8)}.xlsx`;
    const button = label => page.getByRole('button', { name: label, exact: true });
    await page.goto(`${base}/#online-report`);
    await page.waitForFunction(() => document.querySelector('main input[type=file][accept=".xlsx"]:enabled'));
    await page.getByLabel('导入 XLSX 原件').setInputFiles({ name, mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      buffer: Buffer.from(await original.xlsx.writeBuffer()) });
    await button('绑定变量').click();
    await button('配置动态列').click();
    await page.getByLabel('一列代表什么').selectOption('block');
    await page.getByLabel('区域起点').fill('A2');
    await page.getByLabel('区域终点').fill('C3');
    for (const [address, field] of [['B2', 'task_code'], ['B3', 'factory_code']]) {
      const picker = page.getByRole('combobox', { name: `${address} 来源字段` });
      await picker.fill(field);
      await picker.press('Enter');
    }
    await button('预览前 3 条记录').click();
    await page.getByText(/生成 4 列/).waitFor();
    await button('确认采用规则').click();
    const saved = page.waitForResponse(response => response.url().endsWith('/api/report-templates') && response.request().method() === 'POST');
    await button('保存模板').click();
    assert.ok((await saved).ok());
    const rendering = page.waitForResponse(response => response.url().endsWith('/api/column-reports') && response.request().postDataJSON().sheets[0].rule.mode === 'block');
    await button('巡检数据源').click();
    const first = await rendering;
    assert.ok(first.ok(), await first.text());
    await button('采用本次结果').click();
    const manualFile = page.waitForEvent('download');
    await button('导出 Excel').click();
    const manual = new ExcelJS.Workbook();
    await manual.xlsx.readFile(await (await manualFile).path());
    await button('自动巡检计划').click();
    await page.getByLabel('自动巡检访问密钥').fill(token);
    await button('登录自动巡检').click();
    await page.getByRole('combobox', { name: '选择已保存模板' }).fill(name);
    await page.getByText(`${name} · V1`, { exact: true }).click();
    await button('预览下一次取数').click();
    await page.getByRole('region', { name: '自动取数预览' }).getByText(/2 条记录 · 1 张结果表/).waitFor();
    const autoFile = page.waitForEvent('download');
    await page.getByText('下载样表', { exact: true }).click();
    const auto = new ExcelJS.Workbook();
    await auto.xlsx.readFile(await (await autoFile).path());
    const automated = auto.worksheets[0], manually = manual.worksheets[0];
    for (const address of ['B2', 'D2', 'D3', 'F2', 'E3']) {
      if (address === 'E3') assert.equal(automated.getCell(address).formula, manually.getCell(address).formula);
      else assert.equal(automated.getCell(address).value, manually.getCell(address).value);
    }
    assert.equal(automated.getCell('D2').value, 'A-0002');
    assert.equal(automated.getCell('F2').value, '固定备注');
    assert.equal(automated.getCell('E3').formula, 'LEN(D3)+LEN("B3")+$A$1');
    assert.deepEqual(automated.model.merges.sort(), ['A1:E1', 'B2:C2', 'D2:E2']);
    assert.deepEqual(manually.model.merges.sort(), automated.model.merges.sort());
    assert.equal(automated.getColumn(4).width, 17);
    assert.equal(automated.getColumn(5).width, 23);
    assert.equal(automated.getCell('D3').font.bold, true);
    assert.equal(automated.pageSetup.printArea, 'A1:F3');
    assert.equal(manually.pageSetup.printArea, automated.pageSetup.printArea);
  } finally { await browser.close(); }
});
