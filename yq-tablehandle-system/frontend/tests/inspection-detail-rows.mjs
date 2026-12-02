import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFile } from 'node:fs/promises';
import { zipSync, unzipSync, strToU8, strFromU8 } from 'fflate';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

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
    const original=new ExcelJS.Workbook();original.addWorksheet('巡检');
    const parts = unzipSync(await original.xlsx.writeBuffer());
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
    await page.getByRole('button',{name:'条件格式',exact:true}).click({timeout:3000});
    const panel=page.getByRole('region',{name:'模板条件格式'});
    await panel.getByLabel('应用区域').fill('A3');await panel.getByRole('button',{name:'推荐规则'}).click();
    assert.equal(await panel.getByRole('button',{name:'移除规则'}).count(),0);
    await panel.getByLabel('比较值').fill('记录人：');await panel.getByLabel('背景色').selectOption('#C6EFCE');
    await panel.getByRole('button',{name:'添加规则'}).click();
    await panel.getByLabel('应用区域').fill('B2');
    await panel.getByLabel('匹配方式').selectOption('greater');
    await panel.getByLabel('比较值').fill('未知');await panel.getByRole('button',{name:'添加规则'}).click();
    await panel.getByText('请输入有效的数值阈值').waitFor();
    await panel.getByLabel('背景色').selectOption('#FFC7CE');
    await panel.getByLabel('比较值').fill('733');
    await panel.getByRole('button',{name:'添加规则'}).click();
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
    const book=new ExcelJS.Workbook(); await book.xlsx.readFile(await (await download).path());
    const [footer,format]=book.worksheets[0].conditionalFormattings;
    assert.equal(footer.ref,'A737');assert.match(footer.rules[0].formulae[0],/EXACT\(A737,"记录人："\)/);
    assert.equal(format.ref,'B2:B736');
    assert.match(format.rules[0].formulae[0],/B2.*>733/);
    assert.equal(format.rules[0].style.fill.bgColor.argb,'FFFFC7CE');
    const grid=page.getByRole('table',{name:'本次报表',exact:true});
    assert.equal(await grid.locator('[data-address="A737"]').evaluate(cell=>getComputedStyle(cell).backgroundColor),'rgb(198, 239, 206)');
    assert.equal(await grid.locator('[data-address="B736"]').evaluate(cell=>getComputedStyle(cell).backgroundColor),'rgb(255, 199, 206)');
    assert.notEqual(await grid.locator('[data-address="B735"]').evaluate(cell=>getComputedStyle(cell).backgroundColor),'rgb(255, 199, 206)');
    await grid.getByRole('button',{name:'编辑报表 B736',exact:true}).click();
    await grid.getByLabel('报表 B736 的值').fill('0');await grid.getByRole('button',{name:'确认修改'}).click();
    assert.notEqual(await grid.locator('[data-address="B736"]').evaluate(cell=>getComputedStyle(cell).backgroundColor),'rgb(255, 199, 206)');
  } finally { await browser.close(); }
});
