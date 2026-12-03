import { templateTitle, templateNames } from '../../utils/reportTemplateNames';
import { useEffect, useRef, useState } from 'react';
import { Button, Tabs } from 'antd';
import OnlineWorkbook from './OnlineWorkbook';
import styles from './TemplateWorkbench.module.less';

function GroupTabScroll({ children }: { children: React.ReactNode }) {
  const strip = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const element = strip.current;
    if (!element) return;
    function scrollWithWheel(event: WheelEvent) {
      if (!element || event.ctrlKey || event.shiftKey || event.deltaX || !event.deltaY) return;
      const before = element.scrollLeft;
      const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? element.clientWidth : 1;
      element.scrollLeft += event.deltaY * unit;
      if (element.scrollLeft !== before) event.preventDefault();
    }
    element.addEventListener('wheel', scrollWithWheel, { passive: false });
    return () => element.removeEventListener('wheel', scrollWithWheel);
  }, []);
  return <div ref={strip} className={styles.groupTabScroll}>{children}</div>;
}

type Group = { meta: { id: string }; dimensions?: string[]; count: number; name: string; url: string };

export default function GroupReportTabs<T extends Group>({ outputs, templateName, saveBlocker, active, onChange, register }: {
  outputs: T[]; templateName: string; saveBlocker?: string; active: number; onChange: (index: number) => void; register: (item: T) => Promise<void>;
}) {
  const [visited, setVisited] = useState(new Set([active]));
  const [queue, setQueue] = useState<number[]>([]);
  const [failed, setFailed] = useState<{index: number; reason: string}[]>([]);
  const [saved, setSaved] = useState(0);
  const busy = queue.length > 0;
  function start(indices: number[]) {
    setSaved(outputs.length - indices.length);
    setFailed([]);
    setQueue(indices);
  }
  function finished(index: number, error?: string) {
    if (error) setFailed(previous => [...previous, {index, reason: error}]);
    else setSaved(previous => previous + 1);
    setQueue(previous => previous.slice(1));
  }
  return <>
    {saveBlocker && <p role="alert">{saveBlocker}</p>}
    <Button disabled={busy || !!saveBlocker} onClick={() => start(outputs.map((_, index) => index))}>保存全部报表（共 {outputs.length} 份）</Button>
    {!!failed.length && !busy && <Button disabled={!!saveBlocker} onClick={() => start(failed.map(item => item.index))}>重试失败报表（{failed.length}）</Button>}
    {(saved > 0 || busy || !!failed.length) && <p role="status">
      {busy ? '正在保存' : '已保存'} {saved} / {outputs.length} 份报表
      {!!failed.length && '。保存失败：' + failed.map(({index, reason}) => outputs[index].dimensions?.join(' / ') + '（' + reason + '）').join('；')}
    </p>}
    <Tabs renderTabBar={(props, TabBar) => <GroupTabScroll><TabBar {...props} /></GroupTabScroll>}
      activeKey={String(active)} onChange={key => {
        const index = Number(key);
        setVisited(previous => new Set(previous).add(index));
        onChange(index);
      }}
      items={outputs.map((item, i) => ({
        key: String(i), forceRender: queue[0] === i,
        label: `${item.dimensions!.map(value => value || '空值').join(' / ')}（${item.count}）`,
        children: (visited.has(i) || queue[0] === i) && <div><p>通用模板：{templateTitle(templateName)}</p><h3>分类模板：{templateNames(templateName, item.dimensions ?? []).classified}</h3>
          <OnlineWorkbook url={item.url} name={item.name} runId={item.meta.id}
            beforeSave={() => register(item)} batchBusy={busy || !!saveBlocker}
            onBatchSave={queue[0] === i ? error => finished(i, error) : undefined} /></div>,
      }))} />
  </>;
}
