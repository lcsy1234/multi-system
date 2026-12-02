import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright-core';
import { readFile } from 'node:fs/promises';
import { unzipSync, strFromU8 } from 'fflate';

test('手动绑定，查核表按行横向填充并在线修订', async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(6000);
    const fields = [
      { key: 'task_code', label: '任务编码' },
      { key: 'item', label: '项目' },
      { key: 'result', label: '结果' },
    ];
    let rows = Array.from({ length: 40 }, (_, i) => ({
      code: 'T' + i,
      values: ['T' + i, i < 22 ? '其他' : '台账', String(i)],
    }));
    await page.route('**/api/inspections/*', (route) => {
      if (route.request().url().endsWith('/meta'))
        return route.fulfill({ json: { id: 'source', name: '巡检', count: 40, fields } });
      const { filters } = route.request().postDataJSON();
      const hits = rows.filter((row) =>
        filters.every((f) => row.values[fields.findIndex((k) => k.key === f.key)] === f.value),
      );
      return route.fulfill({ json: { count: hits.length, rows: hits.slice(0, route.request().postDataJSON().limit) } });
    });
    let calls = 0;
    await page.route('**/api/inspection-mapping', route => { calls++; return route.abort(); });
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page
      .getByLabel('导入 XLSX 原件')
      .setInputFiles(fileURLToPath(new URL('../../../samples/计量器具查核表.xlsx', import.meta.url)));
    await page.getByText(/^命中 40 条/).waitFor();
    const open = page.getByRole('button', { name: '绑定变量', exact: true });
    await open.click();
    await page.getByRole('button', { name: '收起绑定变量' }).click();
    await open.click();
    await page.getByRole('button', { name: '编辑 F5', exact: true }).click();
    const binding = page.getByRole('combobox', { name: '绑定来源字段' });
    await binding.fill('结果');
    await binding.press('Enter');
    assert.equal(calls, 0);
    await page.getByLabel('按筛选记录向右填充').check();
    await page.getByLabel('本行筛选字段').selectOption('item');
    await page.getByLabel('本行筛选值').fill('台账');
    await page.getByRole('button', { name: '确认字段绑定' }).click();
    await page.getByRole('button',{name:'条件格式',exact:true}).click();
    await page.getByRole('button',{name:'编辑 F6',exact:true}).click();
    await page.getByLabel('匹配方式').selectOption('less');await page.getByLabel('比较值').fill('40');
    await page.getByRole('button',{name:'添加规则'}).click();
    await page.getByRole('button', { name: '保存模板', exact: true }).click();
    await page.getByRole('button', { name: '生成本次报表' }).click();
    const report = page.getByRole('table', { name: '本次报表' });
    const cell = (addr) => report.locator('[data-address="' + addr + '"]');
    await cell('R6').getByText('34', { exact: true }).waitFor();
    assert.equal(await cell('W6').innerText(), '39');
    assert.equal(await cell('W6').evaluate(element=>element.style.backgroundColor),'rgb(255, 199, 206)');
    assert.equal(await cell('X6').count(), 0);
    assert.equal(await cell('F6').innerText(), '22');
    assert.equal(await cell('F5').innerText(), '改善完成时间');
    assert.equal(await cell('E5').innerText(), '改善措施');
    assert.equal(await cell('G5').innerText(), '改善完成时间');
    const style = (td) =>
      td.evaluate((el) => [el.style.fontFamily, el.style.fontSize, el.style.borderBottom, el.style.backgroundColor]);
    assert.deepEqual(await style(cell('F6')), await style(cell('R6')));
    for (const [addr, text] of [
      ['F5', '完成日期'],
      ['E7', '=1+2'],
    ]) {
      await report.getByRole('button', { name: '编辑报表 ' + addr, exact: true }).click();
      await page.getByLabel('报表 ' + addr + ' 的值').fill(text);
      await report.getByRole('button', { name: '确认修改' }).click();
    }
    const download = page.waitForEvent('download');
    await page.getByRole('button', { name: '下载完整 Excel' }).click();
    const parts = unzipSync(await readFile(await (await download).path()));
    const xml = strFromU8(parts['xl/worksheets/sheet1.xml']);
    assert.match(xml, /完成日期/);
    const exported = await page.evaluate((xml) => {
      const doc = new DOMParser().parseFromString(xml, 'application/xml');
      const get = (addr) => doc.querySelector('[r="' + addr + '"]');
      return {
        formula: get('E7').getElementsByTagNameNS('*', 'f')[0]?.textContent,
        extended: get('R6').getAttribute('s'),
        anchor: get('F6').getAttribute('s'),
      };
    }, xml);
    assert.equal(exported.formula, '1+2');
    assert.ok(exported.anchor);
    assert.equal(exported.extended, exported.anchor);
    for (const [subset, expected] of [
      [rows.slice(22, 24), ['22', '23']],
      [rows.slice(0, 5), []],
    ]) {
      rows = subset;
      await page.reload();
      await page.getByText(new RegExp('^命中 ' + subset.length + ' 条')).waitFor();
      await page.getByRole('button', { name: '生成本次报表' }).click();
      await report.waitFor();
      assert.equal(await cell('F6').innerText(), expected[0] ?? '');
      assert.equal(await cell('F5').innerText(), '改善完成时间');
      assert.equal(await cell('H6').count(), 0);
      if (expected.length) assert.equal(await cell('G6').innerText(), expected[1]);
      else {
        assert.equal(await cell('G6').count(), 0);
        await report.getByRole('button', { name: '编辑报表 F6', exact: true }).click();
        await page.getByLabel('报表 F6 的值').fill('人工补填');
        await report.getByRole('button', { name: '确认修改' }).click();
        assert.equal(await cell('F6').innerText(), '人工补填');
      }
    }
  } finally {
    await browser.close();
  }
});

test('相同表头默认横向填充，不调用 AI 匹配即可生成', async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(6000);
    const fields = [{ key: 'result', label: '实测值' }];
    await page.route('**/api/inspections/*', (route) =>
      route.fulfill({
        json: route.request().url().endsWith('/meta')
          ? { fields, id: 'source', count: 2, name: '巡检' }
          : {
              count: 2,
              rows: [
                { code: 'A', values: ['0'] },
                { code: 'B', values: ['2'] },
              ],
            },
      }),
    );
    let calls = 0;
    await page.route('**/api/inspection-mapping', (route) => {
      calls++;
      return route.fulfill({ status: 503, json: { error: '服务繁忙' } });
    });
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page
      .getByLabel('导入 XLSX 原件')
      .setInputFiles(fileURLToPath(new URL('../../../samples/计量器具查核表.xlsx', import.meta.url)));
    await page.getByRole('button', { name: '对照原件' }).click();
    await page.getByRole('button', { name: '编辑 D7', exact: true }).click();
    await page.getByLabel('单元格文字').fill('{待确认}');
    await page.getByRole('button', { name: '应用文字', exact: true }).click();
    await page.getByRole('button', { name: '编辑 E5', exact: true }).click();
    await page.getByLabel('单元格文字').fill('查核问题点');
    await page.getByRole('button', { name: '应用文字', exact: true }).click();
    await page.getByRole('button', { name: '绑定变量', exact: true }).click();
    await page.getByRole('button', { name: '编辑 D5', exact: true }).click();
    assert.equal(await page.getByLabel('按筛选记录向右填充').isChecked(), true);
    const binding = page.getByRole('combobox', { name: '绑定来源字段' });
    await binding.fill('实测值');
    await binding.press('Enter');
    await page.getByRole('button', { name: '确认字段绑定' }).click();
    await page.getByRole('button', { name: '保存模板', exact: true }).click();
    await page.getByRole('button', { name: '生成本次报表' }).click();
    const report = page.getByRole('table', { name: '本次报表' });
    await report.waitFor();
    assert.equal(await report.locator('[data-address="D7"]').innerText(), '');
    const styles = await report.locator('td[data-address="D6"],td[data-address="D7"]').evaluateAll(cells=>cells.map(c=>c.style.cssText));
    assert.equal(styles[0],styles[1]);
    assert.equal(await report.locator('[data-address="D5"]').innerText(), '查核问题点');
    assert.equal(await report.locator('[data-address="D6"]').innerText(), '0');
    assert.equal(await report.locator('[data-address="E6"]').innerText(), '2');
    assert.equal(await report.locator('[data-address="G6"]').count(), 0);
    assert.equal(calls, 0);
  } finally {
    await browser.close();
  }
});
