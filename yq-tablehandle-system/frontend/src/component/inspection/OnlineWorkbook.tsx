import { useEffect, useRef, useState } from 'react';
import { Button } from 'antd';
import { saveWorkbook } from '../../services/onlineSnapshot';
import styles from './OnlineWorkbook.module.less';

const editor = new URL('../../../workbook-engine/dist/editor.htm', import.meta.url).href;
type Props = { url?: string; file?: Blob; snapshot?: object; name: string; readonly?: boolean };

export default function OnlineWorkbook({ url, file, snapshot, name, readonly = false }: Props) {
  const frame = useRef<HTMLIFrameElement>(null);
  const channel = useRef<MessagePort>();
  const [ready, setReady] = useState(false);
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
        if (data.kind === 'error') setNotice(data.message);
        if (data.kind === 'snapshot') {
          try { await saveWorkbook({ name, snapshot: data.snapshot }); setNotice('在线报表已保存到本机。'); }
          catch { setNotice('保存失败，请检查浏览器存储空间并重试。'); }
        }
      };
      frame.current?.contentWindow?.postMessage({ kind: 'open-sheet', bytes, snapshot, name, readonly }, new URL(editor).origin, [port2, ...(bytes ? [bytes] : [])]);
    } catch { setNotice('读取工作簿失败，请重新打开。'); }
  }
  return <section aria-label={readonly ? '在线模板预览' : '在线报表编辑器'}>
    {!readonly && <Button disabled={!ready} onClick={() => channel.current?.postMessage('save')}>保存在线报表</Button>}
    <p role="status">{notice}</p><iframe ref={frame} title={readonly ? '模板原件' : '在线报表'} src={editor} className={styles.frame} onLoad={connect} />
  </section>;
}
