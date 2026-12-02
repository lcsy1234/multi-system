import assert from "node:assert/strict";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright-core";

test("班长校对真实查核表、保存重开，原件保持不变", async () => {
  const browser = await chromium.launch({ channel: "chrome", headless: true });
  try {
    const page = await browser.newPage({ viewport: { width: 1920, height: 980 } });
    await page.goto(process.env.WORKBENCH_URL || "http://127.0.0.1:5175");
    await page
      .getByLabel("导入 XLSX 原件")
      .setInputFiles(
        fileURLToPath(new URL("../../../samples/计量器具查核表.xlsx", import.meta.url)),
      );
    const original = page.getByRole("table", { name: "原件" });
    const draft = page.getByRole("table", { name: "模板草稿" });
    await draft.waitFor();
    assert.equal(await original.count(), 0);
    const fullWidth = (await draft.locator("..").boundingBox()).width;
    await page.getByRole("button", { name: "对照原件" }).click();
    await original.waitFor();
    assert.ok((await draft.boundingBox()).x < (await original.boundingBox()).x);
    await page.getByRole("button", { name: "绑定变量", exact: true }).click();
    assert.equal(await original.count(), 0);
    assert.equal((await draft.locator("..").boundingBox()).width, fullWidth);
    await page.getByRole("button", { name: "收起绑定变量" }).click();
    await page.getByRole("button", { name: "对照原件" }).click();
    await original.getByText("计量器具查核表", { exact: true }).waitFor();
    assert.equal((await original.locator('[colspan="6"]').count()) > 0, true);
    await original.getByText("品保经理：", { exact: true }).waitFor();
    const uploadHeading = page.getByRole("heading", { name: /上传 Excel 模板/ });
    assert.equal(await uploadHeading.count(), 0);
    await page.getByRole("menuitem", { name: "工厂生产日报" }).click();
    await uploadHeading.waitFor();
    assert.equal(await draft.count(), 0);
    await page.goBack();
    await draft.waitFor();
    const viewport = draft.locator("..");
    const comparedWidth = (await viewport.boundingBox()).width;
    assert.ok(comparedWidth > 700);
    await page.getByRole("button", { name: "返回草稿预览" }).click();
    assert.ok((await viewport.boundingBox()).width >= comparedWidth * 2);
    await page.getByRole("button", { name: "对照原件" }).click();
    await original.getByRole("button", { name: "编辑对应草稿 D6", exact: true }).click();
    await page.getByLabel("单元格文字").fill("问题记录");
    await page.getByRole("button", { name: "应用文字" }).click();
    await page.getByRole("button", { name: "保存模板", exact: true }).click();
    await page.getByText("已保存到本浏览器", { exact: true }).waitFor();
    await page.reload();
    await page.locator('summary').filter({hasText: '模板校对'}).click();
    await draft.getByText("问题记录", { exact: true }).waitFor();
    assert.equal(await original.count(), 0);
    await page.getByRole("button", { name: "对照原件" }).click();
    assert.equal(await original.getByText("问题记录").count(), 0);
    await original.getByRole("button", { name: "编辑对应草稿 D6", exact: true }).click();
    assert.equal(await page.getByLabel("单元格文字").inputValue(), "问题记录");
  } finally {
    await browser.close();
  }
});
