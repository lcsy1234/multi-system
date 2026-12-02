import http from 'node:http';
import { randomUUID } from 'node:crypto';
import { spawn } from 'node:child_process';
import { existsSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const script = 'whole-package';
function requireValue(ok, message) { if (!ok) throw Error(message); }
export function argumentsFor(task) {
  requireValue(task.script === script && ['order','campaign'].includes(task.mode), '未知脚本或模式');
  requireValue(typeof task.code === 'string' && /^[A-Za-z0-9_][A-Za-z0-9_-]{0,79}$/.test(task.code), '请填写有效编号');
  const args = ['--auth','manual', task.mode === 'order' ? '--order' : '--campaign',task.code];
  if (task.mode === 'order') {
    requireValue(Number.isSafeInteger(task.buckets) && task.buckets > 0, '桶数必须为正整数');
    requireValue(typeof task.changeover === 'string' && /^[^\x00-\x1f\x7f]{1,60}$/u.test(task.changeover) && task.changeover.trim(), '请填写页面中的换产方式名称');
    args.push('--buckets',String(task.buckets),'--changeover',task.changeover.trim());
  }
  return args;
}

async function plan(text) {
  requireValue(typeof text === 'string' && text.trim() && text.length <= 2000,'请填写不超过 2000 字的任务描述');
  requireValue(process.env.DEEPSEEK_API_KEY,'未配置 AI 密钥，仍可手动选择脚本');
  const response = await fetch(`${(process.env.DEEPSEEK_BASE_URL || 'https://api.deepseek.com').replace(/\/$/,'')}/chat/completions`, {method:'POST',signal:AbortSignal.timeout(45000),headers:{'Content-Type':'application/json',Authorization:`Bearer ${process.env.DEEPSEEK_API_KEY}`},body:JSON.stringify({model:process.env.DEEPSEEK_MODEL || 'deepseek-flash',response_format:{type:'json_object'},messages:[{role:'system',content:'你只负责匹配脚本和抽取参数，不执行任务。唯一脚本 whole-package 用于 MES 整包备料准备，支持订单 order 或已有产程 campaign。未知或超范围任务返回 {"script":null}。匹配则返回 JSON {script,mode,code,buckets,changeover}。只填用户明确提供的值，其他用 null，不猜编号或换产方式。'},{role:'user',content:text}]})});
  requireValue(response.ok,'AI 服务不可用，请稍后重试或手动选择');
  const draft = JSON.parse((await response.json()).choices[0].message.content);
  requireValue(draft?.script === script,'没有匹配的已登记脚本');
  return {script,mode:['order','campaign'].includes(draft.mode)?draft.mode:'', code:typeof draft.code==='string' && text.includes(draft.code)?draft.code:'', buckets:Number.isSafeInteger(draft.buckets)?draft.buckets:null,changeover:typeof draft.changeover==='string' && text.includes(draft.changeover)?draft.changeover:''};
}

export function runner({entry,origin,token,launch=spawn}) {
  let job;
  return http.createServer(async (req,res) => {
    function reply(status,data) { res.writeHead(status,{'Content-Type':'application/json','Cache-Control':'no-store'}); res.end(JSON.stringify(data)); }
    if(req.headers.host!==`127.0.0.1:${req.socket.localPort}` || req.headers.origin!==origin) return reply(403,{error:'来源未授权'});
    res.setHeader('Access-Control-Allow-Origin',origin); res.setHeader('Access-Control-Allow-Headers','Authorization, Content-Type'); res.setHeader('Access-Control-Allow-Methods','GET, POST, OPTIONS');res.setHeader('Access-Control-Allow-Private-Network','true');
    if(req.method==='OPTIONS') return reply(204,null);
    if(req.headers.authorization!==`Bearer ${token}`) return reply(401,{error:'连接码不正确，请查看本机执行器终端'});
    try {
      if(req.method==='GET' && req.url==='/status') return reply(200,{job,ai:!!process.env.DEEPSEEK_API_KEY});
      if(req.method!=='POST' || !['/plan','/run'].includes(req.url)) return reply(404,{error:'未知操作'});
      let body='';req.setEncoding('utf8');for await(const chunk of req){body+=chunk;requireValue(body.length<=8192,'请求过长');}
      const task=JSON.parse(body);
      if(req.url==='/plan') return reply(200,await plan(task.text));
      requireValue(task.confirmed===true,'需要确认业务写入');const args=argumentsFor(task);
      if(job?.status==='运行中') return reply(409,{error:'已有任务运行中'});
      const child=launch(process.execPath,[entry,...args],{stdio:['pipe','pipe','pipe'],env:Object.fromEntries(Object.entries(process.env).filter(([key])=>!key.startsWith('DEEPSEEK_') && !key.startsWith('MES_PREPARE_')))});
      const current=job={id:randomUUID(),code:task.code,status:'运行中',step:'正在启动 Chrome，请在新窗口登录 MES 测试账号'};
      let success=false,exitedPrompt=false,tail='';
      child.stdout.setEncoding('utf8');child.stderr.resume();child.stdin.on('error',()=>{});
      child.stdout.on('data',chunk=>{tail=(tail+chunk).slice(-12000);const stages=[...tail.matchAll(/\[(\d+)\] ([^\r\n]+)[\r\n]/g)];const last=stages.at(-1);if(last)current.step=last[2].slice(0,200);if(tail.includes('准备完成：任务已生成')) success=true;
        if(!exitedPrompt && (tail.includes('查看完后按回车退出') || tail.includes('按回车退出；输入 r'))){exitedPrompt=true;child.stdin.write('\n');}});
      child.on('error',()=>{current.status='启动失败';});child.on('close',code=>{current.status=code===0 && success?'已完成':'未完成，请核对 MES 和脚本本地记录，勿直接重试';});
      return reply(202,current);
    } catch(error) {return reply(400,{error:error.message});}
  });
}
if(process.argv[1] && path.resolve(process.argv[1])===fileURLToPath(import.meta.url)) {
  const entry=path.resolve(process.argv[2] || '', 'scripts/whole-package-prepare/browser.cjs');
  requireValue(existsSync(entry),'请传入整包备料源码目录');const token=randomUUID();const origin=process.env.WORKBENCH_ORIGIN || 'http://127.0.0.1:5175';
  runner({entry,origin,token}).listen(8192,'127.0.0.1',()=>console.log(`脚本执行器已启动，允许来源 ${origin}\n本次连接码：${token}`));
}
