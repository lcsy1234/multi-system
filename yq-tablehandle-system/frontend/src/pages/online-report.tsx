import TemplateWorkbench from '../component/inspection/TemplateWorkbench';
import { useState } from 'react';
import { Button } from 'antd';
import OnlineWorkbook from '../component/inspection/OnlineWorkbook';
import { latestWorkbook, type SavedWorkbook } from '../services/onlineSnapshot';

export default function OnlineReport() {
  const [saved, setSaved] = useState<SavedWorkbook>();
  const [notice, setNotice] = useState('');
  return <main><div className="eyebrow">工厂工作台 / 智能填报</div><h1>在线表格填报</h1>
    <p>上传 XLSX，绑定变量后按筛选结果填报。复杂表头可保留；一条记录占多行时，请在「绑定变量」指定明细区。图表、透视表、宏和打印版式不保证在线还原。</p>
    <Button onClick={async () => {
      if (saved) { setSaved(undefined); return; }
      try { const book = await latestWorkbook(); setSaved(book); setNotice(book ? '' : '本机尚无已保存的在线报表。'); }
      catch { setNotice('无法读取本机报表。'); }
    }}>{saved ? '返回填报' : '打开最近保存的报表'}</Button><p role="status">{notice}</p>
    {saved && <><h2>{saved.name}</h2><OnlineWorkbook snapshot={saved.snapshot} name={saved.name} /></>}
    <div hidden={!!saved}><TemplateWorkbench online /></div></main>;
}
