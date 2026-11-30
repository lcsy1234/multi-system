import test from 'node:test';
import assert from 'node:assert/strict';
import { EventEmitter, once } from 'node:events';
import { PassThrough } from 'node:stream';
import { runner, argumentsFor } from './runner.mjs';

const task={script:'whole-package',mode:'order',code:'SCDD123',buckets:5,changeover:'常规换产',confirmed:true};
test('仅允许登记的脚本及参数，已有产程不传新建设置',()=>{
  assert.deepEqual(argumentsFor(task),['--auth','manual','--order','SCDD123','--buckets','5','--changeover','常规换产']);
  assert.deepEqual(argumentsFor({...task,mode:'campaign'}),['--auth','manual','--campaign','SCDD123']);
  for(const patch of [{script:'custom'},{mode:'hq'},{code:'--url'},{buckets:0},{changeover:''}])assert.throws(()=>argumentsFor({...task,...patch}));
});
test('未授权、未确认和并发请求不会启动脚本，完成结果由执行器回传',async context=>{
  const token='test',origin='http://127.0.0.1:5175';let starts=0;
  const child=Object.assign(new EventEmitter(),{stdin:new PassThrough(),stdout:new PassThrough(),stderr:new PassThrough()});
  const server=runner({token,origin,entry:'fixture',launch:()=>{starts++;return child;}}).listen(0,'127.0.0.1');await once(server,'listening');context.after(()=>server.close());
  const request=(route,data,extra={})=>fetch(`http://127.0.0.1:${server.address().port}/${route}`,{method:data?'POST':'GET',headers:{origin,Authorization:`Bearer ${token}`,...extra},body:data?JSON.stringify(data):undefined});
  assert.equal((await request('run',task,{origin:'https://other.invalid'})).status,403);
  assert.equal((await request('run',task,{Authorization:''})).status,401);
  assert.equal((await request('run',{...task,confirmed:false})).status,400);assert.equal(starts,0);
  assert.equal((await request('run',task)).status,202);assert.equal((await request('run',task)).status,409);assert.equal(starts,1);
  child.stdout.write('[5] 准备完成：任务已生成\n查看完后按回车退出');assert.equal(child.stdin.read().toString(),'\n');child.emit('close',0);
  assert.equal((await (await request('status')).json()).job.status,'已完成');
});
