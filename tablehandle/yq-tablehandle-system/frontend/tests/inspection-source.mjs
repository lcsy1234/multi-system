import assert from "node:assert/strict";
import { test } from "node:test";
import { chromium } from "playwright-core";
import { unzipSync, strFromU8 } from "fflate";
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";

test("巡检从后端读取，默认跨日期查数；仅应用手动添加的筛选项", async () => {
  const browser = await chromium.launch({ channel: "chrome" });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(5000);

    const rows = [
      [
        "task_code (任务编码)",
        "plan_start_time (计划时间)",
        "task_name (巡检项目)",
        "exec_value (实测值)",
        "is_on_time (是否按时)",
        "cycle_value (周期数值)", "cycle_unit_name (周期单位名称)", "first_exec_time (首次执行时间)",
      ],
      ["T-001", "2025-10-30 08:00:00", "压力检查", "0", "1", "2", "小时", "2025-11-02 08:00:00"],
      ["T-002", "2025-10-31 09:00:00", "压力检查", "17", "0", "3", "天", "2025-11-03 09:00:00"],
    ];
    let records = rows.slice(1);
    const fields = rows[0].map(header => { const [,key,label] = header.match(/^(\w+) \((.*)\)$/); return {key,label}; });
    const column = key => fields.findIndex(field => field.key === key);
    await page.route("**/api/inspections/*", async route => {
      const action = route.request().url().split("/").pop();
      const input = route.request().postDataJSON();
      if (action === "meta") return route.fulfill({json:{id:"test",name:"巡检表",count:records.length,fields}});
      if (action === "choices") return route.fulfill({json:Object.fromEntries(input.keys.map(key => [key, records.map(row => ({value:row[column(key)], label:row[column(key)]}))]))});
      const hits = records.filter(row => input.filters.every(({key,start,end,value}) => start ? row[column(key)] >= start && row[column(key)] < end : row[column(key)] === value) && [row[0],row[2]].some(value => value.toLowerCase().includes(input.keyword.toLowerCase())));
      return route.fulfill({json:{count:hits.length, rows:hits.slice(0,20).map(values => ({source:"test",code:values[0],date:values[7].slice(0,10),values}))}});
    });
    await page.goto(process.env.WORKBENCH_URL || "http://127.0.0.1:5175");
    await page.getByText("共 2 条巡检记录", { exact: true }).waitFor();
    await page.reload();
    await page.getByText("共 2 条巡检记录", { exact: true }).waitFor();
    assert.equal(await page.getByLabel("巡检计划日期").count(), 0);
    assert.equal(await page.getByLabel("任务编码（可选）").count(), 0);
    const period = page.getByLabel(/巡检执行时间范围/);
    assert.equal(await period.inputValue(), "不限");
    await page.clock.setFixedTime(new Date("2025-11-02T17:00:00Z"));
    for (const [option, total] of [["当天", 1], ["本周", 1], ["本月", 2], ["本年", 2], ["不限", 2]]) {
      await period.selectOption(option);
      await page.getByText(new RegExp(`^命中 ${total} 条`)).waitFor();
    }
    await period.selectOption('自定义');
    await page.getByPlaceholder('开始时间').click();
    const day=page.locator('.ant-picker-cell-in-view[title="2025-11-02"]');
    await day.click();
    const customQuery=page.waitForRequest(request=>request.url().endsWith('/query') && request.postDataJSON().filters.some(filter=>filter.key==='first_exec_time' && filter.start==='2025-11-02' && filter.end==='2025-11-03'));
    await day.click();
    await customQuery;
    await page.getByText(/^命中 1 条/).waitFor();
    await period.selectOption('不限');
    await page.getByText(/^命中 2 条/).waitFor();
    const bindingSummary = page.getByText("已绑定变量与当前记录值", {exact:true});
    assert.equal(await page.getByText("当前模板尚未绑定变量。").isVisible(), false);
    await bindingSummary.click();
    await page.getByText("当前模板尚未绑定变量。").waitFor();
    await page
      .getByLabel("导入 XLSX 原件")
      .setInputFiles(
        fileURLToPath(new URL("../../../samples/计量器具查核表.xlsx", import.meta.url)),
      );
    await page.getByRole("button", { name: "对照原件" }).click();
    await page.getByRole("button", { name: "编辑 D6", exact: true }).click();
    await page.getByLabel("单元格文字").waitFor();
    const selectedText = await page.getByLabel("单元格文字").inputValue();
    assert.equal(await page.getByRole("combobox", { name: /绑定来源字段/ }).count(), 0);
    await page.getByRole("button", { name: "取消", exact: true }).click();
    await page.getByRole("button", { name: "编辑 D8", exact: true }).click();
    await page.getByLabel("单元格文字").fill("任务：{任务编码}");
    await page.getByRole("button", { name: "应用文字", exact: true }).click();
    await page.getByRole("button", { name: "编辑 D9", exact: true }).click();
    await page.getByLabel("单元格文字").fill("记录人：      复核：      日期：   年  月  日");
    await page.getByRole("button", { name: "应用文字", exact: true }).click();

    await page.getByRole("button", { name: "绑定变量", exact: true }).click();
    await page.getByRole("button", { name: "编辑 D6", exact: true }).click();
    assert.equal(await page.getByLabel("单元格文字").count(), 0);
    await page.getByText(`当前模板字段：${selectedText || "空白单元格"}（D6）`, { exact: true }).waitFor();
    await page.getByText(/当前工作表还没有已确认的绑定/).waitFor();
    const binding = page.getByRole("combobox", { name: /绑定来源字段/ });
    await binding.fill("不存在的字段");
    await page.getByText("没有匹配的字段").waitFor();
    await binding.fill("实测");
    await binding.press("Enter");
    await page.getByRole("button", { name: "确认字段绑定" }).click();
    const removeValue = page.getByRole("button", { name: "取消绑定 D6", exact: true });
    await removeValue.click();
    await page.getByText("D6 已取消绑定，请保存模板", { exact: true }).waitFor();
    assert.equal(await removeValue.count(), 0);
    await page.getByRole("button", { name: "编辑 D6", exact: true }).click();
    await binding.fill("实测");
    await binding.press("Enter");
    await page.getByRole("button", { name: "确认字段绑定" }).click();
    await page.getByRole("button", { name: "编辑 D7", exact: true }).click();
    await binding.fill("ON_TIME");
    await binding.press("Enter");
    await page.getByRole("button", { name: "确认字段绑定" }).click();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    const preview = page.getByRole("table", { name: "模板草稿" });
    const firstBinding = preview.locator('[data-address="D6"]');
    const editFirst = firstBinding.getByRole("button", { name: "编辑 D6", exact: true });
    const templateText = await editFirst.textContent();
    const boundTable = page.getByRole("table", {name:"巡检字段对照"});
    if (!(await boundTable.isVisible())) await bindingSummary.click();
    await boundTable.waitFor();
    await boundTable.locator("tbody tr").nth(1).waitFor();
    assert.equal(await boundTable.locator("tbody tr").count(), 2);
    const measured = boundTable.getByRole("row").filter({hasText:"exec_value"});
    assert.equal(await measured.locator("td").nth(1).textContent(), "0");
    assert.match(await measured.locator("td").nth(2).textContent(), /查核问题点.*D6/);
    assert.match(await firstBinding.innerText(), /实测值\s+exec_value/);
    assert.equal(await firstBinding.getByText(/^取值：/).count(), 0);
    assert.equal(await page.getByRole("table", { name: "原件" }).getByText("exec_value").count(), 0);
    assert.equal(
      await page.getByRole("button", { name: "生成本次报表" }).isDisabled(),
      true,
    );
    await page.getByRole("button", { name: "选用这条记录" }).click();
    await firstBinding.getByText("取值：0", { exact: true }).waitFor();
    await page.getByLabel("预览记录", {exact:true}).selectOption({label:"T-002 · 压力检查"});
    await measured.getByText("17", {exact:true}).waitFor();
    assert.equal(await page.getByRole("button", {name:"生成本次报表"}).isDisabled(), true);
    await page.getByRole("button", { name: "选用这条记录" }).click();
    const pickedDownload = page.waitForEvent("download");
    await page.getByRole("button", {name:"生成本次报表"}).click();
    assert.match((await pickedDownload).suggestedFilename(), /T-002\.xlsx$/);
    await page.getByRole("table", {name:"本次报表"}).locator('[data-address="D6"]').getByText("17", {exact:true}).waitFor();
    await page.getByRole("button", { name: "添加筛选项" }).click();
    await page.getByRole("button", { name: "添加筛选项" }).click();
    const selectField = async (index, key) => {
      const search = page.getByRole('combobox',{name:`筛选字段 ${index}`,exact:true});
      await search.click();
      await search.fill(key);
      const visible = await search.evaluate(input => { const box=input.getBoundingClientRect(); return document.elementFromPoint(box.x+box.width/2,box.y+box.height/2) === input; });
      assert.ok(visible,'搜索输入框没有被菜单遮挡');
      await search.press('Enter');
    };
    await selectField(2,'is_on_time');
    await selectField(1,'exec_value');
    const filterValue = page.getByRole("combobox", { name: "筛选值 1" });
    await filterValue.click();
    const option = page.locator('.ant-select-item-option[title="17"]');
    await option.waitFor();
    await filterValue.fill("7");
    await option.click();
    assert.equal(await filterValue.inputValue(), "17");
    await page.getByLabel("筛选值 2").fill("1");
    await page.getByText("未找到记录，请核对筛选条件。").waitFor();
    await page.getByText("模板或筛选项有未保存的修改，请先点「保存模板」。").waitFor();
    assert.equal(await page.getByRole("button", { name: "生成本次报表" }).isDisabled(), true);
    await page.getByLabel("筛选值 2").fill("0");
    await firstBinding.getByText("取值：17", { exact: true }).waitFor();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    const downloading = page.waitForEvent("download");
    await page.getByRole("button", { name: "生成本次报表" }).click();
    const download = await downloading.catch(async error => { throw Error(`${error.message}\n${await page.getByRole("status").allTextContents()}`); });
    assert.match(download.suggestedFilename(), /T-002\.xlsx$/);
    const parts = unzipSync(await readFile(await download.path()));
    const original = unzipSync(await readFile(new URL("../../../samples/计量器具查核表.xlsx", import.meta.url)));
    assert.deepEqual(Object.keys(parts).sort(), Object.keys(original).sort());
    assert.deepEqual(parts["xl/styles.xml"], original["xl/styles.xml"]);
    assert.doesNotMatch(strFromU8(parts["xl/worksheets/sheet1.xml"]), /任务：T-002/);
    await page.getByRole("table", { name: "本次报表" }).locator('[data-address="D6"]').getByText("17", { exact: true }).waitFor();
    await page.getByRole("button", { name: "移除筛选项 2" }).click();
    await page.getByRole("button", { name: "移除筛选项 1" }).click();
    await page.getByRole("button", { name: "添加筛选项" }).click();
    await selectField(1,'first_exec_time');
    await page.getByLabel("筛选值 1").selectOption({label:"本周（2025-11-03 至 2025-11-09）"});
    await firstBinding.getByText("取值：17", { exact: true }).waitFor();
    await selectField(1,'task_code');
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    await page.getByLabel("筛选值 1").fill("T-002");
    await firstBinding.getByText("取值：17", { exact: true }).waitFor();
    assert.equal(await editFirst.textContent(), templateText);
    await preview.locator('[data-address="D7"]').getByText("取值：0", { exact: true }).waitFor();
    await page.getByRole("button", { name: "收起绑定变量" }).click();
    await page.getByRole("button", { name: "生成本次报表" }).click();
    const report = page.getByRole("table", { name: "本次报表" });
    await report
      .locator('[data-address="D6"]')
      .getByText("17", { exact: true })
      .waitFor();
    assert.equal(
      await report.locator('[data-address="D7"]').textContent(),
      "0",
    );
    await page.getByLabel("筛选值 1").fill("T-001");
    await page.getByText("命中 1 条。", { exact: true }).waitFor();
    assert.equal(await firstBinding.textContent(), templateText);
    await page.getByRole("button", { name: "生成本次报表" }).click();
    await report
      .locator('[data-address="D7"]')
      .getByText("1", { exact: true })
      .waitFor();
    assert.equal(
      await report.locator('[data-address="D6"]').textContent(),
      "0",
    );
    assert.equal(await firstBinding.textContent(), templateText);
    const exportReport = page.getByRole("button", { name: "下载完整 Excel" });
    const editReportCell = report.getByRole("button", { name: "编辑报表 D6", exact: true });
    await editReportCell.click();
    await page.getByLabel("报表 D6 的值").fill("取消的值");
    await report.getByRole("button", {name:"取消修改"}).click();
    assert.equal(await editReportCell.textContent(), "0");
    await editReportCell.click();
    await page.getByLabel("报表 D6 的值").fill("人工核对值");
    assert.equal(await exportReport.isDisabled(), true);
    await report.getByRole("button", {name:"确认修改"}).click();
    assert.equal(await editReportCell.textContent(), "人工核对值");
    assert.equal(await firstBinding.textContent(), templateText);
    assert.equal(await report.locator('input').count(), 0);
    const recorder = report.getByRole('button', {name:'编辑记录人', exact:true});
    await recorder.click();
    await report.getByLabel("记录人", {exact:true}).fill("李青");
    await report.getByLabel("记录人", {exact:true}).press('Enter');
    assert.match(await recorder.innerText(), /李青/);
    await recorder.click();
    await report.getByLabel("记录人", {exact:true}).fill("取消的姓名");
    await report.getByLabel("记录人", {exact:true}).press('Escape');
    assert.match(await recorder.innerText(), /李青/);
    await report.getByRole('button', {name:'编辑复核', exact:true}).click();
    await report.getByLabel("复核", {exact:true}).fill("陈明");
    await report.getByRole('button', {name:'编辑日期', exact:true}).click();
    await report.getByLabel("日期", {exact:true}).fill("2026-11-30");
    const editedDownload = page.waitForEvent("download");
    await exportReport.click();
    const editedParts = unzipSync(await readFile(await (await editedDownload).path()));
    assert.match(strFromU8(editedParts["xl/worksheets/sheet1.xml"]), /人工核对值/);
    assert.match(strFromU8(editedParts["xl/worksheets/sheet1.xml"]), /记录人：李青\s+复核：陈明\s+日期：2026年11月30日/);
    assert.deepEqual(editedParts["xl/styles.xml"], original["xl/styles.xml"]);
    await page.getByLabel("筛选值 1").fill("T-not-in-file");
    await page.getByText("未找到记录，请核对筛选条件。").waitFor();
    assert.equal(await page.getByRole("button", { name: "生成本次报表" }).isDisabled(), true);
    assert.equal(await page.getByText("下载完整 Excel").count(), 0);
    assert.equal(await page.getByLabel("导入巡检数据文件").count(), 0);
    await page.getByLabel("筛选值 1").fill("T-001");
    await page.getByText("命中 1 条。", { exact: true }).waitFor();
    await page.getByRole("button", { name: "绑定变量", exact: true }).click();
    await page.getByRole("button", { name: "编辑 D6", exact: true }).click();
    let releaseFormula;
    const formulaGate = new Promise(resolve=>{releaseFormula=resolve;});
    await page.route("**/api/inspection-formula", async route=>{
      const input=route.request().postDataJSON();
      assert.ok(input.label && input.fields.length);
      assert.deepEqual(Object.keys(input).sort(),["fields","label"]);
      await formulaGate;
      await route.fulfill({json:{formula:'[cycle_value] & [cycle_unit_name]'}});
    });
    await binding.fill("使用公式");
    await binding.press("Enter");
    const expression = page.getByLabel("公式表达式");
    await expression.fill("[cycle_value][cycle_unit_name]");
    await page.getByText(/两个字段之间缺少运算符/).waitFor();
    await page.getByText("AI 正在推荐公式，可继续编辑").waitFor();
    releaseFormula();
    const adoptFormula=page.getByRole("button",{name:"采用此公式"});
    await adoptFormula.waitFor();
    assert.equal(await expression.inputValue(),"[cycle_value][cycle_unit_name]");
    await adoptFormula.click();
    assert.equal(await expression.inputValue(),"[cycle_value] & [cycle_unit_name]");
    assert.equal(await page.getByRole("button", { name: /使用执行周期公式/ }).count(), 0);
    await page.getByText("试算结果：2小时", { exact: true }).waitFor();
    await page.getByRole("button", { name: "确认字段绑定" }).click();
    await page.getByRole("button", { name: "编辑 D6", exact: true }).click();
    assert.equal(await expression.inputValue(), "[cycle_value] & [cycle_unit_name]");
    await expression.fill("[unknown] + 1");
    assert.equal(await page.getByRole("button", { name: "确认字段绑定" }).isDisabled(), true);
    await expression.fill("[is_on_time] / [exec_value]");
    await page.getByText("除数不能为零", { exact: true }).waitFor();
    await expression.fill('([exec_value] + [is_on_time]) * 3 & "小时"');
    await page.getByText("试算结果：3小时", { exact: true }).waitFor();
    await page.getByRole("button", { name: "确认字段绑定" }).click();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    await page.getByText("已保存到本浏览器", { exact: true }).waitFor();
    await page.reload();
    await page.getByLabel("筛选值 1").fill("T-002");
    await page.getByRole("button", { name: "生成本次报表" }).click();
    await report.locator('[data-address="D6"]').getByText("51小时", { exact: true }).waitFor();
    const search = page.getByLabel("搜索预览记录");
    await search.fill("t-001");
    await page.getByText(/当前筛选范围内没有匹配/).waitFor();
    await page.getByLabel("筛选值 1").fill("");
    await page.getByText("命中 1 条。", {exact:true}).waitFor();
    assert.match(await page.getByLabel("预览记录",{exact:true}).innerText(), /T-001/);
    await search.fill("压力");
    await page.getByText(/^命中 2 条。/).waitFor();
    await search.fill("");
    records = Array.from({length:25}, (_, index) => [`R-${String(index + 1).padStart(3, "0")}`, ...rows[1].slice(1)]);
    await page.reload();
    await page.getByText(/^命中 25 条。/).waitFor();
    const candidates = page.getByLabel("预览记录", {exact:true});
    assert.equal(await candidates.locator("option").count(), 20);
    await search.fill("r-025");
    await page.getByText("命中 1 条。", {exact:true}).waitFor();
    assert.match(await candidates.innerText(), /R-025/);
  } finally {
    await browser.close();
  }
});
