import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createServer } from 'vite';

test('相同明细按模板配置生成 14 个独立组合或 7 条级联路径', async () => {
  const server = await createServer({configFile:false, server:{middlewareMode:true, hmr:false}});
  try {
    const {groupReportRows} = await server.ssrLoadModule('/src/utils/groupReportRows.ts');
    const keys = ['factory_name','position_name'];
    const rows = [ ...Array.from('ABCDEF', job => ({values:['江苏厂',job]})),
      ...Array.from({length:14}, () => ({values:['四川厂','电务技术员']})) ];
    const source = {meta:{fields:keys.map(key => ({key}))}, rows};
    const groups = groupReportRows(source, rows, keys, []);
    assert.equal(groups.length, 14);
    assert.equal(groups.filter(group => !group.selection.count).length, 7);
    assert.equal(groups.find(group => group.dimensions.join('/') === '四川厂/电务技术员').selection.count, 14);
    assert.equal(groups.find(group => group.dimensions.join('/') === '江苏厂/电务技术员').selection.count, 0);
    assert.equal(groupReportRows(source, rows, keys, keys).length, 7);
  } finally { await server.close(); }
});
