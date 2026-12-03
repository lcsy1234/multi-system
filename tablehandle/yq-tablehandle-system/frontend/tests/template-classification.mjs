import assert from 'node:assert/strict';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const base = process.env.CLASSIFICATION_WORKBENCH_URL;
test('通用模板按产线派生，固定筛选同时约束手动和定时取数', {skip: !base}, async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage({viewport:{width:1536,height:900}});
    page.setDefaultTimeout(10000);
    const id = `classification-e2e-${Date.now()}`;
    const condition = {range:'B3',mode:'greater',value:'9',color:'#FFC7CE'};
    const name = `巡检通用模板 ${id}`;
    const template = new ExcelJS.Workbook();
    const sheet = template.addWorksheet('巡检');
    sheet.addRows([['线别：{线别变量}'],['项目','实测值','核对'],['{明细.任务变量}','{明细.实测值变量}',{formula:'B3+1'}]]);
    sheet.mergeCells('A1:C1');
    const create = await page.request.post(`${base}/api/report-templates`,{multipart:{
      metadata:JSON.stringify({id,name,filename:'巡检.xlsx',config:{
        edits:{}, bindings:{巡检:{A1:'line_name',A3:'task_name',B3:'exec_value'}},
        detailBands:{巡检:{start:3,end:3}}, conditions:{巡检:[condition]},
        filterFields:['position_code'],
      }}),
      file:{name:'巡检.xlsx',mimeType:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',buffer:Buffer.from(await template.xlsx.writeBuffer())},
    }});
    assert.equal(create.status(),200,await create.text());
    await page.goto(`${base}/#online-report`);
    const templateRow = page.getByRole('row').filter({hasText:name});
    await templateRow.getByRole('button',{name:'编辑',exact:true}).click();
    await page.getByRole('button',{name:'自动拆表项',exact:true}).click();
    const values = page.getByRole('textbox',{name:'搜索分类值',exact:true});
    for (const [index,line] of ['四川一线','四川二线','四川三线','四川四线'].entries()) {
      await values.fill(line);
      await page.getByRole('checkbox',{name:`L${index+1}（${line}）`,exact:true}).check();
    }
    await page.getByRole('button',{name:'派生模板',exact:true}).click();
    await page.locator('p:visible').getByText('已派生或匹配 4 张分类模板',{exact:true}).waitFor();
    const getChildren=async()=>{
      const response=await page.request.get(`${base}/api/report-templates?parent=${id}`);
      return (await response.json()).items;
    };
    const children=await getChildren();
    assert.equal(children.length,4);
    const repeated=await page.request.post(`${base}/api/report-templates/${id}/classifications`,{data:{version:1,key:'line_code',values:['L1','L2','L3','L4']}});
    assert.equal(repeated.status(),200,await repeated.text());
    assert.deepEqual((await getChildren()).map(item=>item.id).sort(),children.map(item=>item.id).sort());

    const signIn=await page.request.post(`${base}/api/automation/session`,{data:{token:'development-fixture-token-20261203'}});
    assert.equal(signIn.status(),200);
    for(const [line,code,position] of [['四川一线','L1','QA'],['四川二线','L2','OPS']]) {
      if(code==='L2') await page.getByRole('button',{name:'模板列表',exact:true}).click();
      const row=page.getByRole('row').filter({hasText:`${name} · ${line}`});
      await row.getByRole('button',{name:'配置固定筛选',exact:true}).click();
      await page.getByText(new RegExp(`分类条件.*${line}`)).waitFor();
      await page.getByLabel('筛选值 1',{exact:true}).fill(position);
      await page.getByRole('button',{name:'将当前字段值设为模板默认值'}).click();
      await page.getByRole('button',{name:'保存当前模板'}).click();
      const result=page.getByRole('region',{name:'生成的完整报表'});
      await result.locator('iframe').waitFor();
      await page.getByRole('button',{name:'采用本次结果'}).click();
      const downloading=page.waitForEvent('download');
      await result.getByRole('button',{name:'导出 Excel'}).click();
      const workbook=new ExcelJS.Workbook();
      await workbook.xlsx.readFile(await (await downloading).path());
      const output=workbook.getWorksheet('巡检');
      assert.equal(output.getCell('A1').text,`线别：${line}`);
      assert.equal(output.getCell('A3').text,`${line}-${position}`);
      assert.equal(output.getCell('A4').text,'');
      assert.equal(output.getCell('C3').formula,'B3+1');
      assert.ok(output.getCell('C1').isMerged);
      assert.equal(output.conditionalFormattings[0].ref,'B3');
      await result.getByRole('button',{name:'保存在线报表'}).click();
      await result.getByText('在线报表已保存到报表记录。',{exact:true}).waitFor();

      const current=(await getChildren()).find(item=>item.classification.value===code);
      const dailyTime=new Intl.DateTimeFormat('en-GB',{timeZone:'Asia/Shanghai',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).format(new Date(Date.now()+180000));
      const layout={name:'巡检',width:3,height:3,conditions:[condition],detail:{start:3,end:3,bindings:{A3:'task_name',B3:'exec_value'},edits:{A1:`线别：${line}`}}};
      const input={templateCode:current.id,templateVersion:current.version,dailyTime,windowHours:2,enabled:true,
        rules:{timeField:'first_exec_time',factories:['F1'],splitFields:['factory_code'],sheets:[layout],filters:[]}};
      const preview=await page.request.post(`${base}/api/automation/preview`,{data:input});
      assert.equal(preview.status(),200,await preview.text());
      const data=await preview.json();
      assert.equal(data.matched,1);
      const planned=new ExcelJS.Workbook();
      await planned.xlsx.load(Buffer.from(data.sample,'base64'));
      assert.equal(planned.getWorksheet('巡检').getCell('A3').text,`${line}-${position}`);
      assert.equal(planned.getWorksheet('巡检').getCell('A1').text,`线别：${line}`);
      assert.equal(planned.getWorksheet('巡检').conditionalFormattings[0].ref,'B3:B3');
      const conflict=await page.request.post(`${base}/api/automation/preview`,{data:{...input,rules:{...input.rules,filters:[{key:'line_code',value:'OTHER'}]}}});
      assert.equal(conflict.status(),400);
      const emptyTime=new Intl.DateTimeFormat('en-GB',{timeZone:'Asia/Shanghai',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).format(new Date(Date.now()+3*3600000));
      const empty=await page.request.post(`${base}/api/automation/preview`,{data:{...input,dailyTime:emptyTime}});
      assert.equal(empty.status(),200,await empty.text());
      assert.equal((await empty.json()).coverage.F1.Matched,0);
      const publish=await page.request.put(`${base}/api/automation/schedules/${current.id}`,{data:input});
      assert.equal(publish.status(),200,await publish.text());
    }
    const records=await page.request.get(`${base}/api/report-runs?factory=F1&line=L2&rule=OPS&template=${encodeURIComponent(name)}`);
    assert.equal((await records.json()).total,1);
  } finally { await browser.close(); }
});
