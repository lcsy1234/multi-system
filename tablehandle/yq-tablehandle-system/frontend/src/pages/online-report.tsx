import { useEffect, useState } from 'react';
import { Button, Tabs } from 'antd';
import TemplateWorkbench from '../component/inspection/TemplateWorkbench';
import ArchiveTable from '../component/inspection/ArchiveTable';
import AutomationSchedule from '../component/inspection/AutomationSchedule';
import OnlineWorkbook from '../component/inspection/OnlineWorkbook';
import { listReports, readReport, type SavedWorkbook } from '../services/onlineSnapshot';
import styles from './online-report.module.less';

const sections = ['模板列表', '巡检数据源', '报表记录', '自动巡检计划'] as const;
export type ReportSection = typeof sections[number] | '报表模版';

function LegacyHistory() {
  const [records, setRecords] = useState<Awaited<ReturnType<typeof listReports>>>();
  const [saved, setSaved] = useState<SavedWorkbook>();
  const [error, setError] = useState('');
  useEffect(() => { void listReports().then(setRecords, () => setError('无法读取本机报表记录。')); }, [saved]);
  return <section><h2>报表记录</h2>{error && <p role="alert">{error}</p>}{saved ? <><Button onClick={() => setSaved(undefined)}>返回记录列表</Button><h3>{saved.name}</h3><OnlineWorkbook readonly name={saved.name} snapshot={saved.snapshot}/></> : !records ? !error && '正在读取…' : !records.length ? <p>暂无报表记录。复核排版后，在报表中点「保存在线报表」。</p> : <ol>{records.map(record => <li key={record.id}><Button type="link" onClick={() => void readReport(record.id).then(setSaved, () => setError('无法打开这份报表。'))}>{record.name}</Button>{record.time && new Date(record.time).toLocaleString()}</li>)}</ol>}</section>;
}

export default function OnlineReport() {
  const [section, setSection] = useState<ReportSection>('模板列表');
  const [legacy,setLegacy]=useState(false);
  return <main className={styles.page}><div className="eyebrow">工厂工作台 / 智能填报</div><h1>在线表格填报</h1>
    <div className={styles.layout}><nav aria-label="填报模块">{sections.map(item => <button key={item} aria-current={section === item ? 'page' : undefined} onClick={() => setSection(item)}>{item === '巡检数据源' ? '固定筛选' : item}</button>)}</nav>
      <div className={styles.content}><div hidden={section === '报表记录' || section === '自动巡检计划'}><TemplateWorkbench online section={section} onSection={setSection}/></div>{section === '自动巡检计划' && <AutomationSchedule />}{section === '报表记录' && <Tabs defaultActiveKey="automatic" items={[
        { key: 'automatic', label: '自动生成', children: <AutomationSchedule resultsOnly /> },
        { key: 'manual', label: '手工填报', children: legacy
          ? <><Button onClick={() => setLegacy(false)}>返回手工报表记录</Button><LegacyHistory /></>
          : <ArchiveTable runs active onLegacy={() => setLegacy(true)} /> },
      ]} />}</div></div></main>;
}
