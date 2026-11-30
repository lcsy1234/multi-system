import { useEffect, useState } from 'react';

type Draft = {mode:string; code:string; buckets:number|null; changeover:string};
type Job = {id:string;code:string;status:string;step:string};
const blank:Draft={mode:'order',code:'',buckets:null,changeover:''};
async function call<Result>(token:string,route:string,data?:unknown):Promise<Result> {
  const result=await fetch(`http://127.0.0.1:8192/${route}`,{method:data?'POST':'GET',headers:{Authorization:`Bearer ${token}`,...(data?{'Content-Type':'application/json'}:{})},body:data?JSON.stringify(data):undefined,signal:AbortSignal.timeout(route==='plan'?50000:5000)});
  const payload=await result.json();if(!result.ok)throw Error(payload.error || '执行器请求失败');return payload;
}
export default function ScriptManager(){
  const [key,setKey]=useState(''),[token,setToken]=useState(''),[online,setOnline]=useState(false),[ai,setAI]=useState(false),[job,setJob]=useState<Job>(),[text,setText]=useState(''),[draft,setDraft]=useState<Draft>(),[busy,setBusy]=useState(false),[error,setError]=useState(''),[review,setReview]=useState(false);
  function changed(value:Draft){setDraft(value);setReview(false);setError('');}
  useEffect(()=>{if(!token)return;let live=true;let timer:ReturnType<typeof setTimeout>;
    async function poll(){try{const status=await call<{job?:Job;ai:boolean}>(token,'status');if(live){setJob(status.job);setAI(status.ai);setOnline(true);}}catch{if(live)setOnline(false);}finally{if(live)timer=setTimeout(poll,2000);}}
    void poll();return()=>{live=false;clearTimeout(timer);};},[token]);
  async function action(work:()=>Promise<void>){setBusy(true);setError('');try{await work();}catch(reason){setError(reason instanceof TypeError?'无法连接本机执行器，请检查启动状态、允许来源和浏览器本地网络权限。':String(reason instanceof Error?reason.message:reason));}finally{setBusy(false);}}
  const valid=draft && ['order','campaign'].includes(draft.mode) && /^[A-Za-z0-9_][A-Za-z0-9_-]{0,79}$/.test(draft.code) && (draft.mode==='campaign'||(Number.isSafeInteger(draft.buckets) && Number(draft.buckets)>0 && draft.changeover.trim()));
  return <main><div className="eyebrow">工厂工作台　/　AI 脚本</div><h1>脚本管理</h1><p className="lead">描述任务或直接选择脚本。两种方式都先核对参数，再在本机 Chrome 中执行。</p>
    <section className="card"><h2>本机执行器 · {online?'已连接':'未连接'}</h2><label>执行器终端显示的连接码<input type="password" autoComplete="off" value={key} onChange={event=>setKey(event.target.value)}/></label><button disabled={busy || !key.trim()} onClick={()=>void action(async()=>{const status=await call<{job?:Job;ai:boolean}>(key.trim(),'status');setToken(key.trim());setJob(status.job);setAI(status.ai);setOnline(true);})}>连接本机</button></section>
    <section className="card"><h2>描述任务</h2><label>仅任务描述会发给配置的 AI 服务，请勿填写凭证。<textarea value={text} maxLength={2000} onChange={event=>setText(event.target.value)} placeholder="给订单 SCDD… 做整包备料，5 桶，常规换产"/></label><button disabled={!online || !ai || busy || !text.trim()} onClick={()=>void action(async()=>changed(await call<Draft>(token,'plan',{text})))}>识别脚本和参数</button>{online && !ai && <p>未配置 AI，可直接选择脚本。</p>}</section>
    <section className="card"><h2>脚本库</h2><strong>MES 整包备料准备</strong><p>按订单准备或复用已有产程；可能新建产程、领料及签收。</p><button disabled={busy} onClick={()=>changed({...blank})}>选择此脚本</button></section>
    {draft && <section className="card"><h2>执行卡 · 整包备料</h2><label>输入类型<select value={draft.mode} onChange={event=>changed({...draft,mode:event.target.value})}><option value="">请选择</option><option value="order">订单</option><option value="campaign">已有产程</option></select></label><label>编号<input value={draft.code} maxLength={80} onChange={event=>changed({...draft,code:event.target.value.trim()})}/></label>
      {draft.mode==='order' && <><label>生产桶数<input type="number" min="1" value={draft.buckets??''} onChange={event=>changed({...draft,buckets:event.target.value?Number(event.target.value):null})}/></label><label>换产方式<input value={draft.changeover} maxLength={60} placeholder="填写 MES 页面选项名称" onChange={event=>changed({...draft,changeover:event.target.value})}/></label></>}
      {review && <p role="alert">将操作 MES 测试环境的{draft.mode==='order'?`订单 ${draft.code}（新建时 ${draft.buckets} 桶，${draft.changeover}）`:`已有产程 ${draft.code}（保留原设置）`}，可能产生领料及签收记录。</p>}
      <button className="primary" disabled={!online || busy || !valid || job?.status==='运行中'} onClick={()=>{if(!review){setReview(true);return;}setReview(false);void action(async()=>setJob(await call<Job>(token,'run',{...draft,script:'whole-package',confirmed:true})));}}>{review?'确认并执行':'核对执行参数'}</button></section>}
    {error && <p role="alert">{error}</p>}{job && <section className="card"><h2>最近一次运行 · {job.status}</h2><p>{job.code}　{job.step}</p>{!online && <p>连接中断，以上为最后已知状态。请先恢复连接，不要重复执行。</p>}</section>}</main>;
}
