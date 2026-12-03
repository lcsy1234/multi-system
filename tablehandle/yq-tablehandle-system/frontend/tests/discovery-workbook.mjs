import assert from 'node:assert/strict';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const base = process.env.DISCOVERY_WORKBENCH_URL;
test('拆表字段从模板保存至执行，逐本导出核对 24 个组合', {skip: !base}, async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage();
    const id = 'discover-'+Date.now();
    const sheetName='巡检';
    const wb=new ExcelJS.Workbook();
    wb.addWorksheet(sheetName).addRows([['工厂：{厂}','产线：{线}','品项：{品}'],['任务编码'],['{明细.任务}']]);
    const bindings={A1:'factory_name',B1:'line_name',C1:'sku_names',A3:'task_code'};
    const create=await page.request.post(base+'/api/report-templates',{multipart:{
      metadata:JSON.stringify({id,name:id,filename:'巡检.xlsx',config:{edits:{},bindings:{巡检:bindings},detailBands:{巡检:{start:3,end:3}}}}),
      file:{name:'巡检.xlsx',mimeType:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',buffer:Buffer.from(await wb.xlsx.writeBuffer())}
    }});
    assert.equal(create.status(),200,await create.text());
    await page.goto(base+'/#online-report');
    await page.getByRole('row').filter({hasText:id}).getByRole('button',{name:'编辑',exact:true}).click();
    await page.getByRole('button',{name:'自动拆表项',exact:true}).click();
    const selector=page.getByRole('combobox',{name:'拆表字段'});
    const dialog=page.getByRole('dialog',{name:'自动拆表项'});
    assert.equal(await dialog.getByRole('checkbox').count(),0);
    const meta = await (await page.request.post(base+'/api/inspections/meta',{data:{}})).json();
    const labels = Object.fromEntries(meta.fields.map(({key,label}) => [key,label]));
    for (const key of ['factory_name','line_name']) {
      await selector.fill(key);
      await dialog.getByText(labels[key]+' · '+key,{exact:true}).waitFor();
    }
    for (const key of ['factory_code','line_code','sku_codes']) {
      await selector.fill(key);
      await dialog.locator('.ant-select-item-option-content').filter({hasText:key}).click();
      await dialog.getByRole('button',{name:'添加筛选项'}).click();
      assert.equal(await dialog.getByRole('listitem').count(),['factory_code','line_code','sku_codes'].indexOf(key)+1);
    }
    await page.getByRole('button',{name:'保存拆表字段'}).click();
    await page.locator('p:visible').getByText('已保存拆表字段',{exact:true}).waitFor();
    await page.getByRole('button',{name:'自动拆表项',exact:true}).click();
    assert.deepEqual(await dialog.locator('li strong').allTextContents(),['factory_code','line_code','sku_codes'].map(key => labels[key]));
    await dialog.getByRole('button',{name:/取.*消/}).click();
    const login=await page.request.post(base+'/api/automation/session',{data:{token:process.env.DISCOVERY_TEST_TOKEN}});
    assert.equal(login.status(),200);
    await page.getByRole('button',{name:'自动巡检计划',exact:true}).click();
    const templateSelector=page.getByRole('combobox',{name:'选择已保存模板'});
    await templateSelector.fill(id);
    await page.locator('.ant-select-item-option-content').getByText(id+' · V2',{exact:true}).click();
    const response=page.waitForResponse(res=>res.url().endsWith('/automation/trigger'));
    await page.getByRole('button',{name:'立即触发'}).click();
    const submitted=await response;
    assert.equal(submitted.status(),200,await submitted.text());
    const job=(await submitted.json()).id;
    const retry=await page.request.post(base+'/api/automation/trigger',{data:submitted.request().postDataJSON()});
    assert.equal((await retry.json()).id,job);
    let batch;
    for(let n=0;n<45;n++){
      const history=await (await page.request.get(base+'/api/automation/schedules/'+id+'/jobs')).json();
      const item=history.items.find(row=>row.id===job);
      if(item?.state==='DONE'){batch=item.summary.discovery;break;}
      assert.ok(!['FAILED','PARTIAL','SOURCE_FAILED'].includes(item?.state),JSON.stringify(item));
      await new Promise(resolve=>setTimeout(resolve,1000));
    }
    assert.ok(batch);
    assert.deepEqual([batch.total,batch.created,batch.filled,batch.empty],[24,24,7,17]);
    const children=await (await page.request.get(base+'/api/report-templates?parent='+id+'&pageSize=100')).json();
    assert.equal(children.total,24);
    const details=new Map([['A1a','1'],['A1b','1'],['A2b','2'],['A2c','2'],['B2a','3'],['B2d','3'],['B3c','4']]);
    for(const child of children.items){
      const path=base+'/api/automation/results/'+job+'/'+child.id;
      const result=await (await page.request.get(path)).json();
      const [f,l,s]=result.dimensions;
      const expected=details.get(f+l+s) ?? '';
      const exported=await (await page.request.get(path+'/workbook')).json();
      const output=new ExcelJS.Workbook();await output.xlsx.load(Buffer.from(exported.workbook,'base64'));
      const sheet=output.getWorksheet(sheetName);
      assert.deepEqual(['A1','B1','C1','A3'].map(addr=>sheet.getCell(addr).text),['工厂：厂'+f,'产线：线'+l,'品项：品'+s,expected]);
      assert.equal(result.match ?? '',expected?'':'无匹配数据');
      const rows=await (await page.request.get(path+'/rows')).json();
      assert.equal(rows.total,expected?1:0);
    }
    await page.getByRole('tab',{name:'生成结果'}).click();
    await page.getByRole('button',{name:'查看详情'}).first().click();
    await page.getByRole('button',{name:'打开自动工作簿'}).click();
    const download=page.waitForEvent('download');
    await page.getByRole('button',{name:'下载基准 XLSX'}).click();
    const downloaded=new ExcelJS.Workbook();
    await downloaded.xlsx.readFile(await (await download).path());
    assert.ok(downloaded.getWorksheet(sheetName).getCell('A1').text.startsWith('工厂：厂'));
  }finally{await browser.close();}
});
