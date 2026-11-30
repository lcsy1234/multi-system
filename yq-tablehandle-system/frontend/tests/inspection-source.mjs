import assert from "node:assert/strict";
import { test } from "node:test";
import { chromium } from "playwright-core";
import { zipSync, strToU8 } from "fflate";
import { fileURLToPath } from "node:url";

test("巡检导入一次，按计划日期查数；空日期不冒用历史数据", async () => {
  const browser = await chromium.launch({ channel: "chrome" });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(5000);
    await page.goto(process.env.WORKBENCH_URL || "http://127.0.0.1:5175");
    const rows = [
      [
        "task_code (任务编码)",
        "plan_start_time (计划时间)",
        "task_name (巡检项目)",
        "exec_value (实测值)",
        "is_on_time (是否按时)",
      ],
      ["T-001", "2025-11-02 08:00:00", "压力检查", "0", "1"],
      ["T-002", "2025-11-02 09:00:00", "压力检查", "17", "0"],
    ];
    const data = rows
      .map(
        (row, index) =>
          `<row>${row.map((value, column) => `<c r="${String.fromCharCode(65 + column)}${index + 1}" t="inlineStr"><is><t>${value}</t></is></c>`).join("")}</row>`,
      )
      .join("");
    await page.getByLabel("导入巡检数据文件").setInputFiles({
      name: "inspection.xlsx",
      mimeType: "application/octet-stream",
      buffer: Buffer.from(
        zipSync({
          "xl/workbook.xml": strToU8(
            '<workbook><sheets><sheet name="ads_inspection_task_detail"/></sheets></workbook>',
          ),
          "xl/worksheets/sheet1.xml": strToU8(
            `<worksheet><sheetData>${data}</sheetData></worksheet>`,
          ),
        }),
      ),
    });
    await page.getByText("已导入 2 条巡检记录", { exact: true }).waitFor();
    await page.reload();
    await page.getByText("已导入 2 条巡检记录", { exact: true }).waitFor();
    await page
      .getByText("当前导出文件没有该日期的数据", { exact: true })
      .waitFor();
    await page.getByLabel("巡检计划日期").fill("2025-11-02");
    await page.getByText("压力检查", { exact: true }).first().waitFor();
    assert.match(
      await page.getByRole("table", { name: "巡检字段对照" }).innerText(),
      /exec_value\s+实测值\s+0/,
    );
    await page
      .getByLabel("导入 XLSX 原件")
      .setInputFiles(
        fileURLToPath(new URL("../../../计量器具查核表.xlsx", import.meta.url)),
      );
    await page.getByRole("button", { name: "对照原件" }).click();
    await page.getByRole("button", { name: "编辑 D6", exact: true }).click();
    await page.getByLabel("单元格文字").waitFor();
    const selectedText = await page.getByLabel("单元格文字").inputValue();
    assert.equal(await page.getByRole("combobox", { name: /绑定来源字段/ }).count(), 0);
    await page.getByRole("button", { name: "取消", exact: true }).click();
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
    await page.getByRole("button", { name: "编辑 D7", exact: true }).click();
    await binding.fill("ON_TIME");
    await binding.press("Enter");
    await page.getByRole("button", { name: "确认字段绑定" }).click();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    const preview = page.getByRole("table", { name: "模板草稿" });
    const firstBinding = preview.locator('[data-address="D6"]');
    const templateText = await firstBinding.getByRole("button").textContent();
    assert.match(await firstBinding.innerText(), /实测值\s+exec_value/);
    assert.equal(await firstBinding.getByText(/^取值：/).count(), 0);
    assert.equal(await page.getByRole("table", { name: "原件" }).getByText("exec_value").count(), 0);
    assert.equal(
      await page.getByRole("button", { name: "生成本次报表" }).isDisabled(),
      true,
    );
    await page.getByRole("button", { name: "添加筛选项" }).click();
    await page.getByRole("button", { name: "添加筛选项" }).click();
    assert.deepEqual(await page.getByLabel("筛选字段 1").inputValue(), "exec_value");
    await page.getByLabel("巡检计划日期").fill("2025-11-03");
    await page.getByText("当前导出文件没有该日期的数据", { exact: true }).waitFor();
    const filterValue = page.getByRole("combobox", { name: "筛选值 1" });
    await filterValue.click();
    const option = page.locator('.ant-select-item-option[title="17"]');
    await option.waitFor();
    await filterValue.fill("7");
    await option.click();
    assert.equal(await filterValue.inputValue(), "17");
    await page.getByLabel("巡检计划日期").fill("2025-11-02");
    await page.getByLabel("筛选值 2").fill("1");
    await page.getByText("未找到记录，请核对筛选条件。").waitFor();
    await page.getByLabel("筛选值 2").fill("0");
    await firstBinding.getByText("取值：17", { exact: true }).waitFor();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    await page.getByRole("button", { name: "生成本次报表" }).click();
    await page.getByRole("table", { name: "本次报表" }).locator('[data-address="D6"]').getByText("17", { exact: true }).waitFor();
    await page.getByRole("button", { name: "移除筛选项 2" }).click();
    await page.getByRole("button", { name: "移除筛选项 1" }).click();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    await page.getByLabel("任务编码（可选）").fill("T-002");
    await firstBinding.getByText("取值：17", { exact: true }).waitFor();
    assert.equal(await firstBinding.getByRole("button").textContent(), templateText);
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
    await page.getByLabel("任务编码（可选）").fill("T-001");
    await page.getByText("命中 1 条。", { exact: true }).waitFor();
    await page
      .getByRole("table", { name: "模板草稿" })
      .getByText("0", { exact: true })
      .waitFor();
    await page.getByRole("button", { name: "生成本次报表" }).click();
    await report
      .locator('[data-address="D7"]')
      .getByText("1", { exact: true })
      .waitFor();
    assert.equal(
      await report.locator('[data-address="D6"]').textContent(),
      "0",
    );
    await page.getByLabel("任务编码（可选）").fill("T-not-in-file");
    await page.getByText("没有同时匹配日期和任务编码的记录").waitFor();
    await page.getByRole("button", { name: "生成本次报表" }).click();
    await page.getByText(/未找到记录，请核对：.*D6/).waitFor();
    assert.equal(await report.locator('[data-address="D6"]').textContent(), "");
    await page.getByLabel("导入巡检数据文件").setInputFiles({
      name: "invalid.xlsx",
      mimeType: "application/octet-stream",
      buffer: Buffer.from(
        zipSync({
          "xl/workbook.xml": strToU8(
            '<workbook><sheet name="ads_inspection_task_detail"/></workbook>',
          ),
          "xl/worksheets/sheet1.xml": strToU8(
            `<worksheet>${data.replace("2025-11-02 08:00:00", "not-a-date")}</worksheet>`,
          ),
        }),
      ),
    });
    await page.getByRole("alert").filter({ hasText: "日期无效" }).waitFor();
    await page.getByLabel("任务编码（可选）").fill("T-001");
    await page.getByText("命中 1 条。", { exact: true }).waitFor();
  } finally {
    await browser.close();
  }
});
