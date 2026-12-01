import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFile } from 'node:fs/promises';
import { zipSync, unzipSync, strToU8, strFromU8 } from 'fflate';
import { chromium } from 'playwright-core';

test('735 条命中跨页导出，每行字段对应同一条明细，表尾顺延', async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage();
    const fields = [{key:'task_name',label:'执行项目'},{key:'exec_value',label:'实际值'}];
    const records = Array.from({length:735}, (_,index)=>({code:String(index),values:[`项目${index}`,String(index)]}));
    await page.route('**/api/inspections/*',route=>{
      const {limit=20,offset=0}=route.request().postDataJSON();
      const data=route.request().url().endsWith('/meta') ? {id:'source',name:'巡检',count:records.length,fields} : route.request().url().endsWith('/choices') ? {} : {count:records.length,rows:records.slice(offset,offset+limit)};
      return route.fulfill({json:data});
    });
    const parts = unzipSync(await readFile(new URL('../../../计量器具查核表.xlsx',import.meta.url)));
    parts['xl/worksheets/sheet1.xml']=strToU8(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>${[['执行项目','实际值'],['{明细.变量}','{明细.变量}'],['记录人：']].map((row,index)=>`<row r="${index+1}">${row.map((text,col)=>`<c r="${col?'B':'A'}${index+1}" t="inlineStr"><is><t>${text}</t></is></c>`).join('')}</row>`).join('')}</sheetData><mergeCells count="1"><mergeCell ref="A3:B3"/></mergeCells></worksheet>`);
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:'巡检.xlsx',mimeType:'application/octet-stream',buffer:Buffer.from(zipSync(parts))});
    await page.getByRole('button',{name:'绑定变量',exact:true}).click();
    for (const [index,address] of ['A2','B2'].entries()) {
      await page.getByRole('button',{name:`编辑 ${address}`,exact:true}).click();
      const field=page.getByRole('combobox',{name:'绑定来源字段'});
      await field.fill(fields[index].key);
      await field.press('Enter');
      await page.getByRole('button',{name:'确认字段绑定'}).click();
    }
    await page.getByRole('button',{name:'保存模板',exact:true}).click();
    await page.getByText(/本次填入 735 行/).waitFor();
    await page.getByLabel('预览记录',{exact:true}).selectOption({index:1});
    const download=page.waitForEvent('download');
    await page.getByRole('button',{name:'生成本次报表'}).click();
    const xml=strFromU8(unzipSync(await readFile(await (await download).path()))['xl/worksheets/sheet1.xml']);
    const rows=await page.evaluate(source=>Array.from(new DOMParser().parseFromString(source,'text/xml').querySelectorAll('sheetData > row'),row=>Array.from(row.querySelectorAll('c'),cell=>cell.textContent)),xml);
    assert.deepEqual(rows.slice(0,-1),[['执行项目','实际值'],...records.map(row=>row.values)]);
    assert.equal(rows.at(-1)[0],'记录人：');
    assert.match(xml,/ref="A737:B737"/);
  } finally { await browser.close(); }
});
