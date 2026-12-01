import { lazy, Suspense, useEffect, useState } from "react";
import { render } from "react-dom";
import Locale from '../preview/Locale';
import { Drawer, Menu } from "antd";
import "./assets/style/global.less";
import ReportPage from "./pages/report";
import { JsonConverter } from "./JsonConverter";
import { ShrimpConverter } from "./ShrimpConverter";
import ScriptManager from "./pages/script-manager";

const TemplateWorkbench = lazy(() => import("./component/inspection/TemplateWorkbench"));
const OnlineReport = lazy(() => import('./pages/online-report'));
const showWorkbench = !("__pangu" in window) && (
  document.documentElement.hasAttribute("data-workbench-preview") ||
  ["localhost", "127.0.0.1", "[::1]"].includes(location.hostname)
);
const menuItems = [
  { key: "reports", label: "智能填报", children: [
    { key: "#report", label: "工厂数据智能填报" },
    ...(showWorkbench ? [{ key: '#online-report', label: '在线表格填报' }] : []),
    ...(showWorkbench ? [{ key: "#production-report", label: "工厂生产日报" }] : []),
  ] },
  { key: "scripts", label: "AI 脚本", children: [
    { key: "#script-manager", label: "脚本管理" },
    { key: "#json", label: "AI 优化脚本" },
    { key: "#script-json", label: "脚本转 JSON" },
    { key: "#shrimp-json", label: "元气小虾米转 JSON" },
  ] },
];
function App() {
  const [mode, setMode] = useState("连接中");
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [page, setPage] = useState(location.hash);
  const [optimization, setOptimization] = useState({sample:"", revision:0});
  const converter = page === "#json";
  const script = page === "#script-json";
  const shrimp = page === "#shrimp-json";
  const manager = page === "#script-manager";
  const production = showWorkbench && page === "#production-report";
  const online = showWorkbench && page === '#online-report';
  const inspection = showWorkbench && !online && !production && !manager && !converter && !script && !shrimp;
  const navigation = (
    <nav aria-label="工作台模块">
      <Menu mode="inline" items={menuItems} defaultOpenKeys={["reports", "scripts"]}
        selectedKeys={[converter || script || shrimp || manager || production || online ? page : "#report"]}
        onClick={({ key }) => { location.hash = key; setDrawerOpen(false); }} />
    </nav>
  );
  useEffect(() => {
    const navigate = () => setPage(location.hash);
    window.addEventListener("hashchange", navigate);
    return () => window.removeEventListener("hashchange", navigate);
  }, []);
  return (
    <div className="pangu-plugin-tablehandle">
      <header>
        <div className="brand">
          <button className="nav-toggle" aria-label="打开工作台菜单" aria-expanded={drawerOpen} onClick={() => setDrawerOpen(true)}>☰</button>
          <b className="mark">元</b>
          <strong>元气森林</strong>
          <i />
          工厂数据工作台
        </div>
        <span className="online">
          <em />
          {manager ? "脚本管理" : shrimp ? "元气小虾米" : script ? "本地脚本" : converter ? "DeepSeek" : inspection ? "巡检填报" : mode}
        </span>
      </header>
      <div className="workbench-layout">
          <div className="module-sidebar">{navigation}</div>
          <Drawer title="工作台菜单" placement="left" width={240} open={drawerOpen}
            bodyStyle={{ padding: 0 }} onClose={() => setDrawerOpen(false)}>{navigation}</Drawer>
      <div className="workbench-content">
      <div hidden={!shrimp}><ShrimpConverter /></div>
      <div hidden={!converter}><JsonConverter key={optimization.revision} initial={optimization.sample} /></div>
      <div hidden={!script}><JsonConverter local onOptimize={sample => { setOptimization(prev => ({sample, revision:prev.revision + 1})); location.hash = "json"; }} /></div>
        <div hidden={!manager}><ScriptManager /></div>
        {online && <Suspense fallback={<p>正在打开在线表格…</p>}><OnlineReport /></Suspense>}
        {showWorkbench && !online && <main hidden={!inspection}>
          <div className="eyebrow">工厂工作台　/　智能填报</div>
          <h1>工厂数据智能填报</h1>
          <Suspense fallback={<p>正在加载模板校对…</p>}><TemplateWorkbench /></Suspense>
        </main>}
        <div hidden={online || inspection || manager || converter || script || shrimp}><ReportPage onMode={setMode} /></div>
      </div>
      </div>
    </div>
  );
}
render(<Locale><App /></Locale>, document.getElementById("root"));
