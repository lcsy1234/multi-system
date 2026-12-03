import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('模板校对在线删空白列，已保存的模板生成副本', { skip: !process.env.INSPECTION_SAMPLE_DIR }, async () => {
  const url = process.env.WORKBENCH_URL || 'http://127.0.0.1:5175';
  const original = join(process.env.INSPECTION_SAMPLE_DIR, '品保一线制程巡检日报表（导入版）.xlsx');
  const before = new ExcelJS.Workbook();
  await before.xlsx.readFile(original);
  const name = `巡检删列验证-${randomUUID().slice(0, 8)}`;
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage({ viewport: { width: 1500, height: 960 } });
    page.setDefaultTimeout(8000);
    const button = name => page.getByRole('button', { name, exact: true });
    const saving = () => page.waitForResponse(response => response.url().endsWith('/api/report-templates') && response.request().method() === 'POST');
    await page.goto(url + '/#online-report');
    await button('新建模板').click();
    await page.getByLabel('导入 XLSX 原件').setInputFiles({
      name: name + '.xlsx',
      mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      buffer: await readFile(original),
    });
    const frame = page.frameLocator('iframe[title="在线模板编辑器"]');
    const canvas = frame.locator('canvas[id^="univer-sheet-main-canvas"]');
    await page.getByText('模板可编辑。单元格改动请点「保存模板」。', { exact: true }).waitFor();
    const address = frame.locator('input[type="text"]').first();
    await canvas.click({ position: { x: 225, y: 150 } });
    assert.equal(await address.inputValue(), 'C6');
    await page.keyboard.type('Z');
    await page.keyboard.press('Backspace');
    await page.keyboard.insertText('在线校对');
    await page.keyboard.press('Enter');
    await page.locator('iframe[title="在线模板编辑器"]').evaluate(element => element.scrollIntoView({ block: 'center' }));
    const box = await canvas.boundingBox();
    assert.ok(box);
    let edge;
    for (let x = 235; x < 500; x += 3) {
      await page.mouse.move(box.x + x, box.y + 9);
      if (await canvas.evaluate(element => getComputedStyle(element).cursor) === 'col-resize') {
        edge = x;
        break;
      }
    }
    assert.ok(edge, '应能在列头找到拖拽列宽的边界');
    await page.mouse.down();
    await page.mouse.move(box.x + edge + 42, box.y + 9, { steps: 6 });
    await page.mouse.up();
    const [saved] = await Promise.all([saving(), button('保存模板').click()]);
    assert.ok(saved.ok(), await saved.text());
    const readTemplate = async (templateName) => {
      const ledger = await (await page.request.get(url + '/api/report-templates', { params: { name: templateName } })).json();
      const entry = ledger.items.find(row => row.name === templateName);
      assert.ok(entry, templateName);
      return (await page.request.get(url + '/api/report-templates/' + entry.id)).json();
    };
    const firstConfig = (await readTemplate(name + '.xlsx')).config;
    assert.equal(firstConfig.edits['模版'].C6, '在线校对');
    const resized = firstConfig.columnWidths['模版']['3'];
    assert.ok(resized > 0, '拖拽后保存 C 列的新宽度');
    await page.getByRole('status').filter({ hasText: '已保存到模板台账' }).waitFor();
    const template = page.locator('details.desk-editor');
    if (await template.getAttribute('open') === null) await template.locator('summary').click();
    assert.equal(await button('删除空白列').count(), 0);
    await page.locator('iframe[title="在线模板编辑器"]').evaluate(element => element.scrollIntoView({ block: 'center' }));
    await canvas.click({button:'right', position:{x:225,y:10}});
    await frame.getByText('删除选中列', { exact: true }).click();
    await button('删除此列').click();
    await page.getByRole('dialog', { name: '删除空白列' }).getByText(/C6 已设置模板文字或规则/).waitFor();
    await page.getByRole('dialog', { name: '删除空白列' }).locator('.ant-modal-close').click();
    await page.getByRole('dialog', { name: '删除空白列' }).waitFor({ state: 'hidden' });
    await page.locator('iframe[title="在线模板编辑器"]').evaluate(element => element.scrollIntoView({ block: 'center' }));
    await canvas.click({button:'right', position:{x:84,y:10}});
    await frame.getByText('删除选中列', { exact: true }).click();
    await page.getByRole('dialog', { name: '删除空白列' }).getByText(/的 B 列后/).waitFor();
    const [deleted] = await Promise.all([
      page.waitForResponse(response => response.url().endsWith('/api/template-columns/delete-blank'), { timeout: 8000 }),
      button('删除此列').click(),
    ]);
    assert.ok(deleted.ok(), await deleted.text());
    const updated = new ExcelJS.Workbook();
    await updated.xlsx.load(Buffer.from((await deleted.json()).workbook, 'base64'));
    assert.equal(updated.getWorksheet('模版').getCell('B4').text, before.getWorksheet('模版').getCell('C4').text);
    assert.deepEqual(updated.getWorksheet('Sheet3').getSheetValues(), before.getWorksheet('Sheet3').getSheetValues());
    await page.getByRole('status').filter({ hasText: '已删除 模版 的 B 列，请保存模板。' }).waitFor();
    const [copy] = await Promise.all([saving(), button('保存模板').click()]);
    assert.ok(copy.ok(), await copy.text());
    assert.equal((await readTemplate(name + '.xlsx')).config.edits['模版'].C6, '在线校对');
    const copied = (await readTemplate(name + '（删 B 列）.xlsx')).config;
    assert.equal(copied.edits['模版'].B6, '在线校对');
    assert.equal(copied.columnWidths['模版']['2'], resized);
  } finally {
    await browser.close();
  }
});
