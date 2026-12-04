import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createServer } from 'vite';

test('厂内与全局分支、行归属、空分支和实际搭配', async () => {
  const server = await createServer({configFile:false,server:{middlewareMode:true,hmr:false}});
  try {
    const {groupReportRows} = await server.ssrLoadModule('/src/utils/groupReportRows.ts');
    const {cascadeGroups,splitGroupConfig,splitCountFormula} = await server.ssrLoadModule('/src/utils/splitPaths.ts');
    const label = key => key;
    assert.equal(splitCountFormula(['厂','线','部','岗'],['','厂','','部'],false,label),'去重数（厂 → 线） × 去重数（部 → 岗）');
    assert.equal(splitCountFormula(['厂','线','品'],['','厂','厂'],false,label),'按厂分别求和〔去重数（线） × 去重数（品）〕');
    assert.equal(splitCountFormula(['厂','岗'],['',''],true,label),'完整明细中（厂、岗）的去重组合数');
    const keys = ['factory','line','post','sku_codes','dept','job'];
    const parents = ['','factory','line','factory','','dept'];
    const groups = [['factory','line','post'],['factory','sku_codes'],['dept','job']];
    assert.deepEqual(splitGroupConfig(groups),{fields:keys,parents});
    assert.deepEqual(cascadeGroups(keys,parents),groups);
    for (const invalid of [[[]],[['factory'],['factory','line']],[['line'],['line']],[['factory','post'],['dept','post']]])
      assert.ok(splitGroupConfig(invalid).error);
    const records = [['A','1','P','X,X','D1','J1'],['A','1','P','X','D1','J1'],['A','2','P','Y','D1','J2'],['B','1','P','Z','D2','J1']];
    const split = (data, actualOnly=false) => groupReportRows({meta:{fields:keys.map(key => ({key}))}},data.map(values => ({values})),keys,undefined,parents,actualOnly);
    const all = split(records);
    groupReportRows({meta:{fields:keys.map(key => ({key}))}},records.map(values => ({values})),keys,undefined,parents,false,counts => assert.deepEqual(counts,[5,3]));
    assert.equal(all.length,15);
    assert.equal(all.filter(group => !group.selection.count).length,12);
    assert.equal(split(records,true).length,3);
    assert.equal(all[0].selection.count,2);
    assert.ok(all.every(({dimensions:[factory,,,sku,dept,job]}) => (factory==='B')===(sku==='Z') && !(dept==='D2' && job==='J2')));
    assert.equal(split([['A','1','P','','D1','J'],['A','','','X','','']]).length,1);
    assert.equal(split([['B','1','P','','D1','J'],['A','','','X','','']]).length,0);
    assert.throws(() => groupReportRows({meta:{fields:keys.map(key => ({key}))}},[],keys,undefined,['line','factory','line','factory','','dept']));
  } finally { await server.close(); }
});
