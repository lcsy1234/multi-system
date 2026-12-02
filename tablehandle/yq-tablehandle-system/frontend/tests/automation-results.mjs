import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const managerToken = process.env.AUTOMATION_E2E_TOKEN;
const reviewerToken = process.env.AUTOMATION_E2E_REVIEWER_TOKEN;
const lateFixture = process.env.AUTOMATION_E2E_SOURCE_DB;

test('到期后按厂核对，自动与手动输出一致，订正保留原确认版', { skip: !managerToken || !reviewerToken, timeout: 150000 }, async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const manager = await browser.newContext();
    const page = await browser.newPage();
    const base = process.env.WORKBENCH_URL || 'http://127.0.0.1:5675';
    const session = await manager.request.post(`${base}/api/automation/session`, { data: { token: managerToken } });
    assert.ok(session.ok(), await session.text());
    const original = new ExcelJS.Workbook();
    const sheet = original.addWorksheet('自动巡检');
    sheet.addRows([['任务'], ['工厂', '', '', '签字']]);
    sheet.getColumn(2).width = 19;
    sheet.getCell('B2').font = { bold: true };
    sheet.pageSetup.printArea = 'A1:D2';
    const file = { name: '自动巡检.xlsx', mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      buffer: Buffer.from(await original.xlsx.writeBuffer()) };
    const id = randomUUID();
    const name = `按厂自动巡检 ${id.slice(0, 8)}`;
    const rule = { mode: 'record', start: 'A1', end: 'C2', header: 'task_code', lines: { 2: 'factory_code' } };
    const sheets = [{ name: sheet.name, width: 4, height: 2, rule }];
    const saved = await manager.request.post(`${base}/api/report-templates`, {
      multipart: { metadata: JSON.stringify({ id, name, filename: file.name, source: 'ads_inspection_task_detail', config: {} }), file },
    });
    assert.ok(saved.ok(), await saved.text());
    const uploaded = await manager.request.post(`${base}/api/uploads`, { multipart: { file } });
    assert.ok(uploaded.ok(), await uploaded.text());
    const manual = await manager.request.post(`${base}/api/column-reports`, { data: {
      id: (await uploaded.json()).id, sheets, fields: ['task_code', 'factory_code'],
      records: [{ task_code: 'A-0001', factory_code: 'F1' }],
    } });
    assert.ok(manual.ok(), await manual.text());
    const nextMinute = new Date(Math.floor((Date.now() + 5000) / 60000) * 60000 + 60000);
    const dailyTime = new Intl.DateTimeFormat('en-GB', {
      timeZone: 'Asia/Shanghai', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
    }).format(nextMinute);
    const published = await manager.request.put(`${base}/api/automation/schedules/${id}`, { data: {
      templateVersion: 1, dailyTime, windowHours: 3, enabled: true,
      rules: { timeField: 'first_exec_time', factories: ['F1', 'F2'], splitFields: ['factory_code'], sheets },
    } });
    assert.ok(published.ok(), await published.text());
    await page.goto(`${base}/#online-report`);
    await page.getByRole('button', { name: '自动巡检计划', exact: true }).click();
    await page.getByLabel('自动巡检访问密钥').fill(reviewerToken);
    await page.getByRole('button', { name: '登录自动巡检' }).click();
    const result = page.getByRole('row').filter({ hasText: name });
    await page.getByRole('button', { name: '刷新结果' }).waitFor();
    for (let attempt = 0; attempt < 50 && await result.count() === 0; attempt++) {
      await page.getByRole('button', { name: '刷新结果' }).click();
      await new Promise(resolve => setTimeout(resolve, 1800));
    }
    assert.equal(await result.count(), 1);
    assert.match(await result.textContent(), /F1/);
    assert.doesNotMatch(await result.textContent(), /F2/);
    await result.getByRole('button', { name: '查看详情' }).click();
    await page.getByRole('button', { name: '查看本组来源' }).click();
    await page.getByRole('cell', { name: 'A-0001', exact: true }).waitFor();
    assert.equal(await page.getByRole('cell', { name: 'B-0001', exact: true }).count(), 0);
    await page.getByRole('button', { name: '打开自动工作簿' }).click();
    await page.frameLocator('iframe[title="自动报表预览"]').locator('canvas').first().waitFor();
    const download = page.waitForEvent('download');
    await page.getByRole('button', { name: '下载基准 XLSX' }).click();
    const autoExcel = new ExcelJS.Workbook();
    await autoExcel.xlsx.readFile(await (await download).path());
    const manualExcel = new ExcelJS.Workbook();
    await manualExcel.xlsx.load(Buffer.from((await manual.json()).workbook, 'base64'));
    const auto = autoExcel.worksheets[0], manually = manualExcel.worksheets[0];
    assert.deepEqual(auto.getSheetValues(), manually.getSheetValues());
    assert.equal(auto.getCell('B1').value, 'A-0001');
    assert.equal(auto.getCell('D2').value, '签字');
    assert.equal(auto.getColumn(2).width, manually.getColumn(2).width);
    assert.deepEqual(auto.getCell('B2').font, manually.getCell('B2').font);
    assert.equal(auto.pageSetup.printArea, manually.pageSetup.printArea);
    await page.getByRole('button', { name: '在线核对', exact: true }).click();
    const review = page.getByRole('region', { name: '自动报表在线核对' });
    const canvas = page.frameLocator('iframe[title="在线报表"]').locator('canvas[id^="univer-sheet-main-canvas"]');
    await canvas.click({ position: { x: 75, y: 32 } });
    await page.keyboard.press('Control+Home');
    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('ArrowRight');
    await page.keyboard.type('Z');
    await page.keyboard.press('Backspace');
    await page.keyboard.insertText('核对改值');
    await page.keyboard.press('Enter');
    await review.getByRole('button', { name: '保存在线报表' }).click();
    await review.getByText('已保存改值。', { exact: true }).waitFor();
    await review.getByRole('button', { name: '确认已保存版本' }).click();
    await review.getByText(/确认人 测试核对人/).waitFor();
    assert.equal(await review.getByRole('button', { name: '保存在线报表' }).count(), 0);
    await review.getByRole('button', { name: '发起订正', exact: true }).click();
    await page.getByLabel('订正原因').fill('复核示例订正');
    await page.getByRole('button', { name: '创建订正版' }).click();
    await review.getByRole('heading', { name: '核对版本 2 · 待核对' }).waitFor();
    await review.getByRole('button', { name: '查看上一版' }).click();
    await review.getByRole('heading', { name: '核对版本 1 · 已确认' }).waitFor();
    const revisionFile = page.waitForEvent('download');
    await review.getByRole('button', { name: '下载核对版本' }).click();
    const confirmed = new ExcelJS.Workbook();
    await confirmed.xlsx.readFile(await (await revisionFile).path());
    assert.equal(confirmed.worksheets[0].getCell('B2').value, '核对改值');
    assert.equal(confirmed.worksheets[0].pageSetup.printArea, auto.pageSetup.printArea);
    if (lateFixture) {
      const fixture = execFileSync('sqlite3', ['-readonly', lateFixture, 'SELECT name FROM automation_e2e_fixture'], { encoding: 'utf8' });
      assert.equal(fixture.trim(), 'late-data', '重算测试必须使用隔离的合成数据源');
      execFileSync('sqlite3', [lateFixture, "UPDATE ads_inspection_task_detail SET task_code='A-LATE' WHERE task_code='A-0001'"]);
      const configPage = await manager.newPage();
      await configPage.goto(`${base}/#online-report`);
      await configPage.getByRole('button', { name: '自动巡检计划', exact: true }).click();
      await configPage.getByRole('combobox', { name: '选择已保存模板' }).fill(name);
      await configPage.getByText(`${name} · V1`, { exact: true }).click();
      await configPage.getByRole('button', { name: '查看任务历史' }).click();
      await configPage.getByRole('row').filter({ hasText: '首次生成' }).getByRole('button', { name: '迟到数据重算' }).click();
      await configPage.getByRole('button', { name: '确认重算', exact: true }).click();
      await configPage.getByText('重算任务已登记，原报表仍可查看。').waitFor();
      const late = configPage.getByRole('row').filter({ hasText: '重算 1' });
      for (let attempt = 0; attempt < 18 && !(await late.textContent()).includes('完成'); attempt++) {
        await configPage.getByRole('button', { name: '刷新任务历史' }).click();
        await new Promise(resolve => setTimeout(resolve, 1200));
      }
      assert.match(await late.textContent(), /完成/);
      await late.getByRole('button', { name: '查看组合对照' }).click();
      const drawer = configPage.getByRole('dialog').filter({ hasText: '重算组合对照' });
      await drawer.getByRole('row').filter({ hasText: 'F1' }).getByRole('button', { name: '对照此组合' }).click();
      const diff = drawer.getByRole('region', { name: '单元格差异' });
      await diff.getByRole('cell', { name: 'A-LATE', exact: true }).waitFor();
      await diff.getByRole('cell', { name: '核对改值', exact: true }).waitFor();
    }
    const disabled = await manager.request.put(`${base}/api/automation/schedules/${id}`, { data: { scheduleVersion: 1, enabled: false } });
    assert.ok(disabled.ok(), await disabled.text());
  } finally {
    await browser.close();
  }
});
