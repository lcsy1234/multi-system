import assert from 'node:assert/strict';
import {test} from 'node:test';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('B3 只列执行时间；结果格随筛选换批，不把试色写入规则', async()=>{
  const browser=await chromium.launch({channel:'chrome'});
  try {
    const page=await browser.newPage();
    const fields=[{key:'first_exec_time',label:'执行时间'},{key:'result',label:'结果'}];
    const rows=[{code:'ok',values:['46023','合格']},{code:'ng',values:['46024','不合格']}];
    await page.route('**/api/inspections/*',route=>{
      const {keyword=''}=route.request().postDataJSON();
      const filtered=rows.filter(row=>row.code.includes(keyword));
      return route.fulfill({json:route.request().url().endsWith('/meta')?{id:'sample',name:'巡检',count:2,fields}:route.request().url().endsWith('/query')?{count:filtered.length,rows:filtered}:{}});
    });
    const book=new ExcelJS.Workbook();book.addWorksheet('明细').addRows([['巡检'],['项目','执行时间','结果'],['测试','{明细.时间}','{明细.结果}']]);
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    const button=name=>page.getByRole('button',{name,exact:true});
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:'试色.xlsx',mimeType:'application/octet-stream',buffer:Buffer.from(await book.xlsx.writeBuffer())});
    const toggle=button('数据预览'),samples=page.getByRole('region',{name:'当前筛选数据'}),sheet=page.getByRole('table',{name:'模板草稿',exact:true});
    await button('绑定变量').waitFor();assert.equal(await toggle.count(),0);
    await page.setViewportSize({width:1600,height:900});
    await button('绑定变量').click();await toggle.click();
    const assertRight=async()=>{const left=await sheet.locator('..').boundingBox(),right=await samples.boundingBox();assert.ok(right.x>=left.x+left.width,'样例在模板右侧');assert.ok(Math.abs(left.y+left.height-right.y-right.height)<=1,'预览底部跟随模板');};
    await assertRight();
    await page.setViewportSize({width:390,height:844});
    const upper=await sheet.boundingBox(),lower=await samples.boundingBox();
    assert.ok(lower.y>=upper.y+upper.height,'窄屏改为上下排列');
    await page.setViewportSize({width:1600,height:900});
    for(const [address,query] of [['B3','first_exec_time'],['C3','不合格']]){
      await button(`编辑 ${address}`).click();const field=page.getByRole('combobox',{name:'绑定来源字段'});
      await field.fill(query);await field.press('Enter');await button('确认字段绑定').click();
    }
    await button('条件格式').click();assert.equal(await samples.count(),0);
    await toggle.click();await assertRight();await toggle.click();await button('编辑 B3').click();
    const panel=page.getByRole('region',{name:'模板条件格式'}),options=panel.getByLabel('本批候选值');
    await panel.getByText(/数据来源：明细 · 执行时间/).waitFor();
    await options.getByRole('button').first().waitFor();
    assert.deepEqual(await options.getByRole('button').allTextContents(),['2026-01-01 00:00:00','2026-01-02 00:00:00']);
    await button('编辑 C3').click();await options.getByRole('button',{name:'不合格',exact:true}).click();
    await panel.getByText('本批命中 1 格').waitFor();
    await page.getByLabel('搜索预览记录').fill('ok');await panel.getByText('本批命中 0 格').waitFor();
    assert.deepEqual(await options.getByRole('button').allTextContents(),['合格']);
    await page.getByLabel('搜索预览记录').fill('empty');await panel.getByText(/预览 0 条，共命中 0/).waitFor();
    await panel.getByText('本批没有可用样例，可手动输入比较值。').waitFor();
    assert.equal(await button('移除规则').count(),0);await button('添加规则').click();await button('移除规则').waitFor();
  } finally {await browser.close();}
});

test('真实杀菌机模板：B3 的候选与同批巡检时间一致', {skip:!process.env.INSPECTION_SAMPLE_DIR}, async()=>{
  const browser=await chromium.launch({channel:'chrome'});
  try {
    const page=await browser.newPage();const base=process.env.WORKBENCH_URL || 'http://127.0.0.1:5175';
    const read=async(endpoint,data)=>(await page.request.post(`${base}/api/inspections/${endpoint}`,{data})).json();
    const meta=await read('meta',{}),batch=await read('query',{limit:20});
    const position=meta.fields.findIndex(field=>field.key==='first_exec_time');assert.ok(position>=0);
    const times=[...new Set(batch.rows.map(row=>row.values[position]).filter(Boolean))];assert.ok(times.length);
    await page.goto(base);const button=name=>page.getByRole('button',{name,exact:true});
    await page.getByRole('menuitem',{name:'在线表格填报',exact:true}).click();
    await page.getByRole('button',{name:'新建模板',exact:true}).click();
    await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled'));
    await page.getByLabel('导入 XLSX 原件').setInputFiles(join(process.env.INSPECTION_SAMPLE_DIR,'杀菌机无菌巡检记录（动态列） .xlsx'));
    await button('绑定变量').click();await button('编辑 B3').click();
    await button('数据预览').click();
    const grid=page.getByRole('region',{name:'滚动查看预览数据'});
    await page.setViewportSize({width:1600,height:900});
    await grid.getByRole('cell').first().waitFor();
    const sheetBottom=await page.getByRole('table',{name:'模板草稿',exact:true}).locator('..').evaluate(element=>element.getBoundingClientRect().bottom);
    const previewBottom=await page.getByRole('region',{name:'当前筛选数据'}).evaluate(element=>element.getBoundingClientRect().bottom);
    assert.ok(Math.abs(sheetBottom-previewBottom)<=1,'模板与数据预览底部对齐');
    assert.ok(await grid.evaluate(element=>{element.scrollTop=element.scrollHeight;return element.scrollTop>0;}),'多出的记录在表格内滚动');
    const maxHeight=await grid.locator('tbody tr').evaluateAll(rows=>Math.max(...rows.map(row=>row.getBoundingClientRect().height)));
    assert.ok(maxHeight<=34,`预览数据行过高：${maxHeight}px`);
    assert.ok(await grid.evaluate(element=>{element.scrollLeft=element.scrollWidth;return element.scrollLeft>0;}),'宽表可以横向滚动');
    await button('数据预览').click();
    const field=page.getByRole('combobox',{name:'绑定来源字段'});await field.fill('first_exec_time');await field.press('Enter');await button('确认字段绑定').click();
    await button('条件格式').click();await button('编辑 B3').click();
    const options=page.getByLabel('本批候选值').getByRole('button');await options.first().waitFor();
    assert.deepEqual(await options.allTextContents(),times);await options.first().click();await page.getByText('本批命中 1 格').waitFor();
    assert.equal(await button('移除规则').count(),0);
  } finally {await browser.close();}
});
