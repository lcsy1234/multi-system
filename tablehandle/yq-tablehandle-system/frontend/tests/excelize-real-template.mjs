import assert from 'node:assert/strict';
import {test} from 'node:test';
import {mkdir} from 'node:fs/promises';
import {randomUUID} from 'node:crypto';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('真实动态列模板：八条记录经 Go 生成，固定签字栏及样式保留，在线导出一致', {skip:!process.env.INSPECTION_SAMPLE_DIR,timeout:150000}, async()=>{
  const browser=await chromium.launch({channel:'chrome'});
  try {
    const page=await browser.newPage({viewport:{width:1500,height:960}});
    const base=process.env.WORKBENCH_URL || 'http://127.0.0.1:5175';
    assert.ok((await page.request.get(`${base}/api/health`)).ok(),'后端服务必须启动');
    const meta=await (await page.request.post(`${base}/api/inspections/meta`,{data:{}})).json();
    const source=await (await page.request.post(`${base}/api/inspections/query`,{data:{limit:8}})).json();
    assert.equal(source.rows.length,8);
    const index=meta.fields.findIndex(field=>field.key==='task_code');
    assert.ok(index>=0);
    const original=new ExcelJS.Workbook();
    const automationToken=process.env.AUTOMATION_E2E_TOKEN;
    const templateName=`动态列打印验证-${randomUUID().slice(0,8)}.xlsx`;
    const path=join(process.env.INSPECTION_SAMPLE_DIR,'杀菌机无菌巡检记录（动态列） .xlsx');
    await original.xlsx.readFile(path);
    original.worksheets[0].pageSetup.printArea='A1:J9';
    original.worksheets[0].pageSetup.orientation='landscape';
    original.worksheets[0].getCell('J5').value='记录人：                      复核：                      日期：        年    月    日';
    await page.goto(`${base}/#online-report`);
    await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled'));
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:templateName,mimeType:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',buffer:Buffer.from(await original.xlsx.writeBuffer())});
    const button=name=>page.getByRole('button',{name,exact:true});
    await button('绑定变量').click();
    for(const address of ['B3','A4','A5','A6','A7','A8']) {
      await button(`编辑 ${address}`).click();
      const picker=page.getByRole('combobox',{name:'绑定来源字段'});
      const computed=automationToken && address==='A8';
      await picker.fill(computed ? '使用公式' : 'task_code');await picker.press('Enter');
      if(computed) await page.getByLabel('公式表达式').fill('[task_code] & " / 已巡检"');
      await button('确认字段绑定').click();
    }
    await button('保存模板').click();
    await button('固定筛选').click();
    const take=page.getByLabel('本次截取条数',{exact:true});
    const generatedResponse=page.waitForResponse(response=>response.url().endsWith('/api/column-reports') && response.request().postDataJSON().take===8);
    await take.fill('8');await take.press('Tab');
    const response=await generatedResponse;
    const requestBody=response.request().postDataJSON();
    if(automationToken) assert.ok(requestBody.fields.some(key=>key.endsWith('_A8')));
    else {
      assert.ok(requestBody.query, '正式生成应提交筛选条件交由后端取数');
      assert.equal(requestBody.records,undefined,'不应把浏览器记录作为数据库来源');
    }
    assert.equal(response.status(),200,await response.text());
    const payload=await response.json();
    const generated=new ExcelJS.Workbook();await generated.xlsx.load(Buffer.from(payload.workbook,'base64'));
    const columns=[2,3,4,5,6,7,8,9];
    const verify=(book,edited=false)=>{
      const sheet=book.worksheets[0];
      for(const [position,column] of columns.entries()) for(let row=3;row<=8;row++) assert.equal(
        sheet.getCell(row,column).value,source.rows[position].values[index]+(automationToken && row===8 ? ' / 已巡检' : ''),`${row}/${column}`);
      assert.equal(sheet.getCell('L5').value,edited ? '记录人：' : original.worksheets[0].getCell('J5').value);
      if(edited) { assert.equal(sheet.getCell('M5').value,'张三');assert.equal(sheet.getCell('N5').value,'复核：');assert.equal(sheet.getCell('P5').value,'日期：'); }
      assert.ok(sheet.model.merges.includes('F1:I1'));
      assert.ok(sheet.model.merges.includes('E2:I2'));
      assert.equal(sheet.getColumn(8).width,sheet.getColumn(2).width);
      assert.deepEqual(sheet.getCell('H4').border,sheet.getCell('B4').border);
      assert.equal(sheet.pageSetup.printArea,'A1:L9');
      assert.equal(sheet.pageSetup.orientation,'landscape');
    };
    verify(generated);
    await button('采用本次结果').click();
    await page.frameLocator('iframe[title="在线报表"]').locator('canvas').first().waitFor();
    await page.waitForFunction(()=>[...document.querySelectorAll('button')].some(button=>button.textContent==='导出 Excel' && !button.disabled));
    let manual;
    if(automationToken) {
      const manualDownload=page.waitForEvent('download');
      await button('导出 Excel').click();
      manual=new ExcelJS.Workbook();
      await manual.xlsx.readFile(await (await manualDownload).path());
    }
    if(process.env.E2E_ARTIFACT_DIR) {
      await mkdir(process.env.E2E_ARTIFACT_DIR,{recursive:true});
      await generated.xlsx.writeFile(join(process.env.E2E_ARTIFACT_DIR,'excelize-eight-records.xlsx'));
      await page.locator('iframe[title="在线报表"]').scrollIntoViewIfNeeded();
      await page.screenshot({path:join(process.env.E2E_ARTIFACT_DIR,'excelize-eight-records.png')});
    }
    await button('保存在线报表').click({trial:true});
    const canvas=page.frameLocator('iframe[title="在线报表"]').locator('canvas[id^="univer-sheet-main-canvas"]');
    await canvas.click({position:{x:85,y:35}});
    await page.keyboard.press('Control+Home');
    for(let step=0;step<4;step++) await page.keyboard.press('ArrowDown');
    for(let step=0;step<12;step++) await page.keyboard.press('ArrowRight');
    await page.keyboard.press('F2');
    await page.keyboard.type('Z');await page.keyboard.press('Backspace');await page.keyboard.insertText('张三');await page.keyboard.press('Enter');
    const savedResponse=page.waitForResponse(response=>response.url().endsWith('/workbook') && response.request().method()==='PUT');
    await button('保存在线报表').click();
    const save=await savedResponse;
    assert.ok(save.ok(),await save.text());
    await page.getByText('在线报表已保存到报表记录。').waitFor();
    const saved = await (await page.request.get(save.url())).json();
    const savedSheet=saved.sheets[saved.sheetOrder[0]];
    assert.equal(savedSheet.cellData[4][12].v,'张三');
    assert.equal(savedSheet.cellData[4][13].v,'复核：');
    assert.equal(savedSheet.cellData[4][15].v,'日期：');
    assert.ok(savedSheet.columnCount>14,'签字长文本后应保留可横向滚动的显示空间');
    await page.reload();await button('报表记录').click();
    await page.getByRole('tab',{name:'手工填报'}).click();
    const reportRow=page.getByRole('row').filter({hasText:templateName.replace('.xlsx','')}).filter({has:page.getByRole('button',{name:'打开报表',exact:true})}).first();
    await reportRow.getByRole('button',{name:'打开报表',exact:true}).click();
    const download=page.waitForEvent('download');await button('导出 Excel').click();
    const exported=new ExcelJS.Workbook();await exported.xlsx.readFile(await (await download).path());verify(exported,true);
    if(automationToken) {
      await button('自动巡检计划').click();
      await page.getByLabel('自动巡检访问密钥').fill(automationToken);
      await button('登录自动巡检').click();
      await page.getByRole('combobox',{name:'选择已保存模板'}).fill(templateName);
      await page.getByText(`${templateName} · V1`,{exact:true}).click();
      const next=new Date(Math.floor((Date.now()+15000)/60000)*60000+60000);
      const dailyTime=new Intl.DateTimeFormat('en-GB',{
        timeZone:'Asia/Shanghai',hour:'2-digit',minute:'2-digit',hourCycle:'h23',
      }).format(next);
      const timePicker=page.getByLabel('每天触发时刻',{exact:true});
      await timePicker.fill(dailyTime);
      await timePicker.press('Tab');
      await button('预览下一次取数').click();
      await page.getByRole('region',{name:'自动取数预览'}).getByText(/8 条记录 · 1 张结果表/).waitFor();
      assert.equal(await timePicker.inputValue(),dailyTime);
      await page.waitForFunction(()=>[...document.querySelectorAll('button')]
        .some(element=>element.textContent==='发布并启用' && !element.disabled && !element.classList.contains('ant-btn-loading')));
      const publish=page.locator('button').filter({hasText:/^发布并启用$/});
      await publish.waitFor({state:'visible',timeout:8000});
      const [publication]=await Promise.all([
        page.waitForResponse(res=>res.url().includes('/api/automation/schedules/') && res.request().method().toUpperCase()==='PUT',{timeout:8000}),
        publish.click(),
      ]).catch(async error=>{
        throw Error(`${error.message}\n页面提示：${await page.getByRole('alert').allTextContents()}`,{cause:error});
      });
      assert.equal(publication.request().postDataJSON().dailyTime,dailyTime);
      assert.ok(publication.ok(),await publication.text());
      const preview=page.waitForEvent('download');
      await page.getByText('下载样表',{exact:true}).click();
      const auto=new ExcelJS.Workbook();
      await auto.xlsx.readFile(await (await preview).path());
      verify(auto);
      const left=auto.worksheets[0], right=manual.worksheets[0];
      const value=(sheet,address)=>sheet.getCell(address).value ?? '';
      assert.equal(value(left,'L5'),value(generated.worksheets[0],'L5'));
      assert.equal(value(right,'L5'),'记录人：');
      assert.equal(value(right,'N5'),'复核：');
      assert.equal(value(right,'P5'),'日期：');
      for(let row=1;row<=9;row++) for(let column=1;column<=12;column++) {
        const address=left.getCell(row,column).address;
        if(address==='L5') continue; // Manual editing separates the signature widgets.
        assert.deepEqual(value(left,address),value(right,address),address);
      }
      assert.deepEqual([...left.model.merges].sort(),[...right.model.merges].sort());
      assert.equal(left.pageSetup.printArea,right.pageSetup.printArea);

      await page.getByRole('tab',{name:'生成结果'}).click();
      const item=page.getByRole('row').filter({hasText:templateName});
      for(let attempt=0;attempt<52 && await item.count()===0;attempt++) {
        await button('刷新结果').click();
        await page.waitForTimeout(1800);
      }
      await item.getByRole('button',{name:'查看详情'}).click({timeout:5000});
      await button('打开自动工作簿').click();
      const baseline=page.waitForEvent('download');
      await button('下载基准 XLSX').click();
      const produced=new ExcelJS.Workbook();
      await produced.xlsx.readFile(await (await baseline).path());
      verify(produced);
      assert.deepEqual(produced.worksheets[0].getSheetValues(),left.getSheetValues());
      if(process.env.AUTOMATION_E2E_RESULT_LINE) {
        await page.locator('.ant-drawer-close').click();
        await page.getByRole('combobox',{name:'结果工厂'}).click();
        await page.getByText('F1',{exact:true}).last().click();
        await page.getByLabel('结果产线编码').fill(process.env.AUTOMATION_E2E_RESULT_LINE);
        await page.getByLabel('结果筛选规则').fill(templateName);
        const filtered=page.waitForResponse(res=>res.url().includes('/api/automation/results?') && res.url().includes('line='));
        await button('查询结果').click();
        const result=await (await filtered).json();
        assert.equal(result.total,1);
        assert.equal(result.items[0].templateName,templateName);
        assert.ok(result.items[0].lines.includes(process.env.AUTOMATION_E2E_RESULT_LINE));
        assert.equal(result.items[0].lines.length,2);
      }
    }
  } finally {await browser.close();}
});
