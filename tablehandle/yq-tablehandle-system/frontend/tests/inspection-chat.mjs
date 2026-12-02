import {fileURLToPath} from 'node:url';
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { chromium } from 'playwright-core';

test('等待 AI 时可以操作工作表，收起对话后可以继续追问', async () => {
  const browser = await chromium.launch({channel: 'chrome'});
  try {
    const page = await browser.newPage({viewport: {width: 1500, height: 900}});
    page.setDefaultTimeout(7000);
    const calls = [];
    let release;
    const gate = new Promise(resolve => { release = resolve; });
    await page.route('**/api/inspection-chat', async route => {
      calls.push(route.request().postDataJSON());
      await gate;
      await route.fulfill({json: {answer: `回答 ${calls.length}`}});
    });
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page.getByLabel('导入 XLSX 原件').setInputFiles(fileURLToPath(new URL('../../../samples/计量器具查核表.xlsx', import.meta.url)));
    const compare = page.getByRole('button', {name: '对照原件', exact: true});
    await compare.waitFor();
    const open = page.getByRole('button', {name: 'AI 对话', exact: true});
    await open.click();
    const input = page.getByLabel('对话问题');
    await input.fill('执行周期的公式怎么写？');
    await input.press('Enter');
    await page.getByText('正在回复…').waitFor();
    await compare.click();
    await page.getByRole('button', {name: '收起 AI 对话'}).click();
    release();
    await open.click();
    await page.getByText('回答 1', {exact: false}).waitFor();
    await input.fill('再解释一下');
    await page.getByRole('button', {name: '发送', exact: true}).click();
    await page.getByText('回答 2', {exact: false}).waitFor();
    assert.ok(calls[0].sheet);
    assert.deepEqual(calls[1].messages.map(message => message.text), ['执行周期的公式怎么写？', '回答 1', '再解释一下']);
  } finally { await browser.close(); }
});
