import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFile } from 'node:fs/promises';
import { zipSync, unzipSync, strToU8, strFromU8 } from 'fflate';
import { chromium } from 'playwright-core';

test('从未绑定的 ADS 字段筛选，逐列写入同一执行时间的明细，最多导出 100 条', async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage();
    const names = ['工厂','产线','岗位','执行时间','标准值','实际值','设备编码'];
    const fields = names.map((label,index)=>({key:'field_'+index,label}));
    const records = Array.from({length:102},(_,index)=>({code:String(index),values:['工厂甲','线一','巡检员','08:00','10',String(index),index ? '设备甲' : '设备乙']}));
    await page.route('**/api/inspections/*', route=>{
      const {limit,filters=[],keys=[]} = route.request().postDataJSON();
      const hits = records.filter(row=>filters.every(filter=>row.values[fields.findIndex(field=>field.key===filter.key)]===filter.value));
      const data = route.request().url().endsWith('/meta') ? {id:'source',name:'巡检',count:records.length,fields} : route.request().url().endsWith('/choices') ? Object.fromEntries(keys.map(key=>[key,[]])) : {count:hits.length,rows:hits.slice(0,limit)};
      return route.fulfill({json:data});
    });
    let calls = 0;
    await page.route('**/api/inspection-mapping', route => { calls++; return route.abort(); });
    const parts = unzipSync(await readFile(new URL('../../../samples/计量器具查核表.xlsx',import.meta.url)));
    const rows = [['工厂：{变量}','产线：{变量}','岗位：{变量}'],['项目明细','{明细.执行时间变量}','{明细.执行时间变量}'],['{明细.标准值变量}'],['{明细.实际值变量}']];
    parts['xl/worksheets/sheet1.xml'] = strToU8(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>${rows.map((row,index)=>`<row r="${index+1}">${row.map((value,col)=>`<c r="${String.fromCharCode(65+col)}${index+1}" t="inlineStr"><is><t>${value}</t></is></c>`).join('')}</row>`).join('')}</sheetData></worksheet>`);
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:'动态列.xlsx',mimeType:'application/octet-stream',buffer:Buffer.from(zipSync(parts))});
    await page.getByRole('button',{name:'绑定变量',exact:true}).click();
    for (const [index,address] of ['A1','B1','C1','B2','A3','A4'].entries()) {
      await page.getByRole('button',{name:`编辑 ${address}`,exact:true}).click();
      const field = page.getByRole('combobox',{name:'绑定来源字段'});
      await field.fill(fields[index].key);
      await field.press('Enter');
      await page.getByRole('button',{name:'确认字段绑定'}).click();
    }
    assert.equal(await page.getByLabel(/^筛选字段 \d/).count(),0);
    await page.getByText('从 ADS 字段列表添加筛选项').click();
    const equipment = page.getByRole('row').filter({hasText:'field_6'});
    await page.getByRole('table',{name:'本批记录'}).getByRole('cell',{name:'设备乙',exact:true}).first().waitFor();
    await equipment.getByRole('button',{name:'加入筛选'}).click();
    await page.getByLabel('筛选值 1',{exact:true}).fill('设备甲');
    await page.getByRole('button',{name:'保存模板',exact:true}).click();
    await page.getByText(/本次填入 100 条/).waitFor();
    await page.getByText(/命中 101 条，每条记录/).waitFor();
    const download = page.waitForEvent('download');
    await page.getByRole('button',{name:'生成本次报表'}).click();
    const report = page.getByRole('table',{name:'本次报表'});
    for (const [address,text] of Object.entries({A1:'工厂：工厂甲',A3:'标准值',A4:'实际值',B2:'08:00',C2:'08:00',B4:'1',C4:'2',CW4:'100'})) {
      assert.equal(await report.locator(`[data-address="${address}"]`).innerText(),text);
    }
    const xml = strFromU8(unzipSync(await readFile(await (await download).path()))['xl/worksheets/sheet1.xml']);
    assert.match(xml, /r="CW4"[^>]*><is><t[^>]*>100</);
    assert.doesNotMatch(xml,/r="CX4"/);
    assert.equal(calls,0);
    assert.match(xml, /r="A4"[^>]*><is><t[^>]*>实际值</);
  } finally { await browser.close(); }
});
