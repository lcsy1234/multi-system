import assert from 'node:assert/strict';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const base = process.env.INSPECTION_ACCEPTANCE_URL;
test('手动生成按工厂和产线拆表，三个工作簿逐份导出', { skip: !base }, async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage();
    const pkg = 'SBDJ251102000031';
    const filters = [{key:'pkg_code', value:pkg}, {key:'first_exec_time', start:'2025-11-02', end:'2025-11-03'}];
    const api = async (action, data) => (await page.request.post(base+'/api/inspections/'+action, {data})).json();
    const {fields} = await api('meta', {});
    const {rows} = await api('query', {filters, limit:20});
    const col = key => fields.findIndex(field => field.key === key);
    const byTask = new Map(rows.map(({values}) => [values[col('task_name')], values[col('task_code')]]));
    assert.equal(byTask.size, 7);
    await page.goto(base+'/#online-report');
    const row = page.getByRole('row').filter({hasText:'品保一线制程巡检日报表（导入版）.xlsx'}).first();
    await row.getByRole('button',{name:'去填报'}).click();
    await page.getByLabel('巡检执行时间范围', {exact:false}).selectOption('自定义');
    for (const placeholder of ['开始时间','结束时间']) {
      const input = page.getByPlaceholder(placeholder);
      await input.click();
      await input.fill('2025-11-02');
      await input.press('Enter');
    }
    await page.getByLabel('筛选值 1',{exact:true}).fill(pkg);
    await page.getByText(/命中 7 条/).first().waitFor();
    await page.getByRole('button',{name:'生成本次报表',exact:true}).click({timeout:4000});
    const panel = page.getByRole('region',{name:'生成的完整报表'});
    const labels = ['江苏厂 / 江苏厂一线（3）','江苏厂 / 江苏二线（3）','四川自有工厂 / 其他（1）'];
    await panel.getByRole('tab',{name:labels[0]}).waitFor();
    assert.deepEqual(await panel.getByRole('tab').allTextContents(), labels);
    assert.equal(await panel.getByRole('tab',{name:labels[0]}).getAttribute('aria-selected'),'true');
    const codes = [];
    const runs = [];
    const snapshots = new Map();
    // Exercise the save buttons without adding acceptance records to the user's ledger.
    await page.route('**/api/report-runs', route => {
      runs.push(route.request().postDataJSON());
      return route.fulfill({json:{}});
    });
    await page.route('**/api/report-runs/*/workbook', route => {
      const id = route.request().url().split('/').at(-2);
      snapshots.set(id, route.request().postDataJSON().snapshot);
      return route.fulfill({json:{}});
    });
    for (const [i, label] of labels.entries()) {
      await panel.getByRole('tab',{name:label}).click();
      const download = page.waitForEvent('download');
      await panel.getByRole('button',{name:'导出 Excel'}).click();
      const file = await download;
      const [factory,line] = label.split('（')[0].split(' / ');
      assert.ok(file.suggestedFilename().includes(factory+'-'+line));
      const book = new ExcelJS.Workbook();
      await book.xlsx.readFile(await file.path());
      const sheet = book.getWorksheet('模版');
      assert.ok(sheet.getCell('E3').text.includes(line));
      assert.ok(!sheet.getCell('E3').text.includes('、'));
      const group = [];
      sheet.eachRow((row, index) => {
        if (index < 5 || !byTask.has(row.getCell(3).text)) return;
        assert.equal(row.getCell(2).text,line);
        group.push(byTask.get(row.getCell(3).text));
      });
      assert.equal(group.length,i===2 ? 1 : 3);
      codes.push(...group);
      await panel.getByRole('button',{name:'保存在线报表'}).click();
      await panel.getByText('在线报表已保存到报表记录。',{exact:true}).filter({visible:true}).waitFor();
      const run = runs[i];
      assert.equal(run.name, file.suggestedFilename());
      assert.deepEqual(run.filters.filters.slice(-2), [
        {key:'factory_name',value:factory}, {key:'line_name',value:line},
      ]);
      assert.equal(run.filled, group.length);
      assert.ok(snapshots.get(run.id));

    }
    assert.equal(snapshots.size, 3);
    assert.deepEqual(codes.sort(), [...byTask.values()].sort());
  } finally { await browser.close(); }
});

test('保存全部报表包含未打开的分组，并单独重试保存失败的工作簿', {skip: !base}, async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage();
    const runs = new Map();
    const attempts = [];
    const snapshots = new Map();
    // Keep acceptance reports out of the user's report ledger.
    await page.route('**/api/report-runs', route => {
      const run = route.request().postDataJSON();
      runs.set(run.id, run);
      return route.fulfill({json:{}});
    });
    await page.route('**/api/report-runs/*/workbook', route => {
      const id = route.request().url().split('/').at(-2);
      attempts.push(id);
      if (attempts.length === 2) return route.fulfill({status:503, json:{error:'测试保存失败'}});
      snapshots.set(id, route.request().postDataJSON().snapshot);
      return route.fulfill({json:{}});
    });
    await page.goto(base+'/#online-report');
    await page.getByRole('row').filter({hasText:'品保一线制程巡检日报表（导入版）.xlsx'}).first()
      .getByRole('button',{name:'去填报'}).click();
    const panel = page.getByRole('region',{name:'生成的完整报表'});
    const save = panel.getByRole('button',{name:'保存全部报表'});
    await save.waitFor();
    const tabs = panel.getByRole('tab');
    const total = await tabs.count();
    assert.ok(total > 1);
    await panel.getByRole('button',{name:'保存在线报表'}).click({trial:true});
    const canvas = panel.frameLocator('iframe[title="在线报表"]').locator('canvas[id^="univer-sheet-main-canvas"]');
    await canvas.click({position:{x:85,y:35}});
    await page.keyboard.press('Control+Home');
    await page.keyboard.type('BatchSaveEdit');
    await page.keyboard.press('Enter');
    await save.click();
    const retry = panel.getByRole('button',{name:'重试失败报表（1）'});
    await retry.waitFor({timeout:90000});
    assert.equal(runs.size,total);
    assert.equal(snapshots.size,total-1);
    await retry.click();
    await panel.getByText(`已保存 ${total} / ${total} 份报表`,{exact:true}).waitFor();
    assert.equal(attempts.length,total+1);
    assert.equal(attempts.at(-1),attempts[1]);
    assert.equal(await tabs.first().getAttribute('aria-selected'),'true');
    assert.ok(JSON.stringify(snapshots.get(attempts[0])).includes('BatchSaveEdit'));
    for(const [id, run] of runs) {
      const snapshot = snapshots.get(id);
      assert.equal(snapshot.name,run.name);
      assert.ok(snapshot.sheetOrder.length);
    }
  } finally {await browser.close();}
});
