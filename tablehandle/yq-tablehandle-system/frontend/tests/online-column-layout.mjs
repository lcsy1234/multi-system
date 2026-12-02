import assert from 'node:assert/strict';
import {test} from 'node:test';
import {chromium} from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('非标准动态列：框选、按批次和编码预览、重开、导出，重复项目拒绝覆盖',async()=>{
  const browser=await chromium.launch({channel:'chrome'});
  try {
    const page=await browser.newPage();
    const records=[['Y','T','15'],['X','P','7'],['Y','P','6'],['X','OTHER','99'],['Y','P','9']];
    await page.route('**/api/inspections/*',route=>{
      const {offset=0,limit=20}=route.request().postDataJSON();
      const data=route.request().url().endsWith('/meta') ? {id:'s',name:'巡检',count:5,fields:['批次','项目','读数'].map(key=>({key,label:key}))} : route.request().url().endsWith('/query') ? {count:5,rows:records.slice(offset,offset+limit).map((values,index)=>({code:`R${index+offset}`,values}))} : {};
      return route.fulfill({json:data});
    });
    const book=new ExcelJS.Workbook();book.addWorksheet('批次记录').addRows([['巡检报告'],['','项目','','保留'],['','压力'],['','温度']]);
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page.getByRole('menuitem',{name:'在线表格填报',exact:true}).click();
    await page.getByRole('button',{name:'新建模板',exact:true}).click();
    await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled'));
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:'非标准.xlsx',mimeType:'application/octet-stream',buffer:Buffer.from(await book.xlsx.writeBuffer())});
    const button=name=>page.getByRole('button',{name,exact:true});
    await button('绑定变量').click();await button('配置动态列').click();
    const grid=page.getByRole('table',{name:'框选动态区域'});
    await grid.locator('[data-address="B2"]').dragTo(grid.locator('[data-address="C4"]'));
    const pick=async(label,value)=>{const input=page.getByRole('combobox',{name:label,exact:true});await input.fill(value);await input.press('Enter');};
    await pick('巡检批次字段','批次');await pick('项目编码字段','项目');await pick('结果值字段','读数');
    await page.getByLabel('第 3 行项目编码').fill('P');await page.getByLabel('第 4 行项目编码').fill('T');
    assert.ok(await button('确认采用规则').isDisabled());await button('预览前 3 条记录').click();
    const preview=page.getByRole('table',{name:'动态列样本预览'});
    assert.deepEqual(await preview.locator('td').allTextContents(),['Y','X','6','7','15','—']);
    await button('确认采用规则').click();await button('条件格式').click();
    await button('编辑 C3').click();await page.getByLabel('本批候选值').getByText(/批次 Y 的项目 P 有多条记录/).waitFor();
    assert.equal(await page.getByRole('button',{name:'移除规则'}).count(),0);
    await page.getByLabel('匹配方式').selectOption('greater');await page.getByLabel('比较值').fill('6');await button('添加规则').click();
    await button('保存模板').click();await page.getByText('已保存到模板台账',{exact:true}).filter({visible:true}).first().waitFor();
    await page.reload();await button('模板列表').click();
    await page.getByRole('row').filter({hasText:'非标准.xlsx'}).first().getByRole('button',{name:'去填报',exact:true}).click();
    const take=page.getByLabel('本次截取条数',{exact:true});await take.fill('4');await take.press('Tab');
    await page.getByText(/按巡检批次生成 2 列，未配置项目 1 条/).waitFor();await button('采用本次结果').click();
    const editor=await page.locator('iframe[title="在线报表"]').elementHandle();
    const frame=await editor.contentFrame();
    await frame.waitForFunction(()=>Array.from(document.querySelectorAll('canvas')).some(canvas=>{
      if(!canvas.width || !canvas.height) return false;
      const pixels=canvas.getContext('2d')?.getImageData(0,0,canvas.width,canvas.height).data;
      if(!pixels) return false;
      let matches=0;for(let pos=0;pos<pixels.length;pos+=4) if(pixels[pos]===255 && pixels[pos+1]===199 && pixels[pos+2]===206 && ++matches>100) return true;
      return false;
    }),undefined,{timeout:10000,polling:250});
    const download=page.waitForEvent('download');await button('导出 Excel').click();
    const exported=new ExcelJS.Workbook();await exported.xlsx.readFile(await (await download).path());const sheet=exported.worksheets[0];
    assert.equal(sheet.conditionalFormattings[0].ref,'C3:D3');assert.match(sheet.conditionalFormattings[0].rules[0].formulae[0],/C3>6/);
    assert.deepEqual(['C2','E2','D2','C3','D3','C4'].map(key=>sheet.getCell(key).value),['Y','保留','X','6','7','15']);assert.ok(!sheet.getCell('D4').value);
    await take.fill('5');await take.press('Tab');await page.getByText(/批次 Y 的项目 P 有多条记录/).waitFor();
    await button('调整动态列排版').click();
    await page.getByLabel('一列代表什么').selectOption('record');await pick('列头字段','批次');await pick('第 3 行字段','项目');await pick('第 4 行字段','读数');
    await button('预览前 3 条记录').click();assert.deepEqual(await preview.locator('td').allTextContents(),['Y','X','Y','T','P','P','15','7','6']);
    await button('确认采用规则').click();await page.getByText(/按记录生成 5 列/).waitFor();await button('保存为模板规则').click();
  } finally {await browser.close();}
});
