import { Button, InputNumber } from 'antd';
import { useState } from 'react';

export default function DetailBandSettings({initial,maximum,onChange}:{initial?:{start:number;end:number};maximum:number;onChange:(band?:{start:number;end:number})=>void}) {
  const [start,setStart]=useState<number|null>(initial?.start ?? null);
  const [end,setEnd]=useState<number|null>(initial?.end ?? null);
  return <fieldset><legend>明细重复区域</legend><p>选择一条记录占用的完整行组，不包含表头和表尾。每条筛选记录按此行组依次填入，变量需绑定来源字段。</p>
    <InputNumber aria-label="明细起始行" placeholder="起始行" min={1} max={maximum} precision={0} value={start} onChange={setStart}/> 至 <InputNumber aria-label="明细结束行" placeholder="结束行" min={1} max={maximum} precision={0} value={end} onChange={setEnd}/>{' '}
    <Button disabled={!start || !end || start>end || end>maximum} onClick={()=>start && end && onChange({start,end})}>采用明细区</Button>{' '}
    <Button onClick={()=>{setStart(null);setEnd(null);onChange();}}>恢复自动识别</Button></fieldset>;
}
