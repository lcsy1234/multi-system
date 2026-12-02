import { useContext, useEffect, useRef, useState } from 'react';
import { Button, Space } from 'antd';
import { downloadFile } from '../../utils/download';
import {RequestContext} from '../../service';
import {FETCH_URLS} from '../../config.url.tablehandle';
import styles from './OnlineWorkbook.module.less';

const editor = new URL('../../../workbook-engine/dist/editor.htm', import.meta.url).href;
type Props = { url?: string; file?: Blob; snapshot?: object; name: string; readonly?: boolean;runId?:string };

export default function OnlineWorkbook({ url, file, snapshot, name, readonly = false,runId }: Props) {
  const request=useContext(RequestContext);
  const frame = useRef<HTMLIFrameElement>(null);
  const channel = useRef<MessagePort>();
  const [ready, setReady] = useState(false);
  const [exporting,setExporting]=useState(false);
  const [notice, setNotice] = useState('正在还原工作簿…');
  useEffect(() => () => { channel.current?.close(); channel.current = undefined; }, []);
  async function connect() {
    channel.current?.close();
    const { port1, port2 } = new MessageChannel(); channel.current = port1;
    try {
      const bytes = file ? await file.arrayBuffer() : url ? await (await fetch(url)).arrayBuffer() : undefined;
      if (channel.current !== port1) return;
      port1.onmessage = async ({ data }) => {
        if (data.kind === 'ready') { setReady(true); setNotice(''); }
        if (data.kind === 'error') {setExporting(false);setNotice(data.message);}
        if (data.kind === 'exported') {
          setExporting(false);
          const link=URL.createObjectURL(new Blob([data.bytes],{type:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'}));
          try {downloadFile(link,name.replace(/\.xlsx$/i,'')+'.xlsx'); setNotice('已导出当前报表。');}
          finally {window.setTimeout(()=>URL.revokeObjectURL(link),1000);}
        }
        if (data.kind === 'snapshot') {
          if(!runId||readonly)return;
          try { await request(`${FETCH_URLS.runs}/${runId}/workbook`,{snapshot:data.snapshot},undefined,'put'); setNotice('在线报表已保存到报表记录。'); }
          catch(error) { setNotice(`保存失败，请重试：${String(error)}`); }
        }
      };
      frame.current?.contentWindow?.postMessage({ kind: 'open-sheet', bytes, snapshot, name, readonly }, new URL(editor).origin, [port2, ...(bytes ? [bytes] : [])]);
    } catch { setNotice('读取工作簿失败，请重新打开。'); }
  }
  return <section aria-label={readonly ? '在线模板预览' : '在线报表编辑器'}>
    {!readonly && <Space><Button disabled={!ready} onClick={() => channel.current?.postMessage('save')}>保存在线报表</Button>
      <Button disabled={!ready} loading={exporting} onClick={()=>{setExporting(true);channel.current?.postMessage('export');}}>导出 Excel</Button></Space>}
    <p role="status">{notice}</p><iframe ref={frame} title={readonly ? '模板原件' : '在线报表'} src={editor} className={styles.frame} onLoad={connect} />
  </section>;
}
