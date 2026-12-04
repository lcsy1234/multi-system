import { useEffect, useRef, useState } from 'react';
import { Alert, Button, Modal } from 'antd';
import { currentSource, isTimeField, type SourceField } from '../../services/inspectionStore';
import styles from './ClassifyTemplate.module.less';
import { cascadeGroups, legacyParents, splitCountFormula, splitGroupConfig } from '../../utils/splitPaths';
import type { SourceSelection } from '../../types/sourceSelection';
import { recordPrefix } from '../../utils/recordPrefix';
import { groupReportRows } from '../../utils/groupReportRows';
import type { TemplateDraft } from '../../services/templateStore';

function NodePicker({fields, disabled, name, onPick}: {
  fields: SourceField[]; disabled: boolean; name: string; onPick: (key: string) => void;
}) {
  const [search, setSearch] = useState('');
  const input = useRef<HTMLInputElement>(null);
  const term = search.trim().toLowerCase();
  const options = term ? fields.filter(field => `${field.key} ${field.label} ${field.key === 'sku_codes' ? '品项' : ''}`.toLowerCase().includes(term)) : [];
  function pick(key: string) { setSearch(''); onPick(key); input.current?.focus(); }
  return <div><input className={styles.searchBox} type="search" ref={input} aria-label={name} placeholder="输入字段名称或编码，点击结果添加节点"
    value={search} disabled={disabled} onChange={event => setSearch(event.target.value)}
    onKeyDown={event => {if (event.key === 'Enter' && !event.nativeEvent.isComposing && options.length === 1) {event.preventDefault(); pick(options[0].key);}}}/>
    {term && <div className={styles.results}>{options.length ? options.map(field => <Button key={field.key} type="text" disabled={disabled}
      onClick={() => pick(field.key)}>{field.label} · {field.key}</Button>) : '没有匹配字段'}</div>}</div>;
}

export default function ClassifyTemplate({ draft, selection, take, onClose, onSave }: {
  selection?: SourceSelection; take: number;
  draft: TemplateDraft; onClose: () => void; onSave: (fields: string[], parents: string[]) => Promise<void>;
}) {
  const [fields, setFields] = useState<SourceField[]>([]);
  const [groups, setGroups] = useState(() => {
    const keys = draft.splitFields ?? [];
    return cascadeGroups(keys, draft.splitParents ?? legacyParents(keys, draft.cascadeFields)).map((nodes,id) =>
      ({nodes,id}));
  });
  const nextId = useRef(groups.length);
  const config = splitGroupConfig(groups.map(group => group.nodes));
  function addGroup() {
    const group = {id:nextId.current++,nodes:[] as string[]};
    setGroups(previous => [...previous,group]);
  }
  const label = (key: string) => fields.find(field => field.key === key)?.label ?? key;
  function updateGroup(index: number, keys: string[]) {
    setGroups(previous => previous.map((group, pos) => pos === index ? {...group,nodes:keys} : group));
  }
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [preview, setPreview] = useState('');
  useEffect(() => setPreview(''), [groups, selection, take]);
  async function countGroups() {
    if (!selection || !config.fields) return;
    setBusy(true); setError(''); setPreview('');
    try {
      const page = await recordPrefix(selection,take,selection.loadRows);
      let factors: number[] = [];
      const groups = groupReportRows(selection,page.rows,config.fields,undefined,config.parents,false,counts => { factors = counts; });
      const filled = groups.filter(group => group.selection.count).length;
      const product = factors.map(count => count >= 12001 ? '≥12001' : String(count)).join(' × ');
      const total = `生成表数：${product}${factors.length > 1 ? ` = ${groups.length}` : ''} 张`;
      setPreview(`本次 ${page.count} 行，${total}；有明细 ${filled} 张，空表：${groups.length} − ${filled} = ${groups.length-filled} 张。`);
    } catch (reason) { setError(reason instanceof Error ? reason.message : String(reason)); }
    finally { setBusy(false); }
  }
  useEffect(() => {
    let active = true;
    void currentSource().then(source => {
      if (!active) return;
      setFields(source.fields.filter(field => !isTimeField(field.key)));
    }, reason => { if (active) setError(String(reason.message ?? reason)); });
    return () => { active = false; };
  }, []);
  async function save() {
    if (!config.fields) return;
    setBusy(true);
    try { await onSave(config.fields, config.parents); }
    catch (reason) { setError(reason instanceof Error ? reason.message : String(reason)); }
    finally { setBusy(false); }
  }
  return <Modal title="自动拆表项" width={680} visible onCancel={onClose} okText="保存拆表字段" confirmLoading={busy}
    okButtonProps={{disabled: !fields.length || !!config.error}} onOk={() => void save()}>
    {error && <Alert message={error} type="error" />}
    <div className={styles.controls}><Button onClick={addGroup} disabled={busy}>添加级联组</Button></div>
    <p className={styles.hint}>组内只选一个字段时，按该字段独立拆表；选多个字段时，按添加顺序级联。</p>
    {groups.map(({nodes:group,id}, index) => <section className={styles.group} key={id} aria-label={`级联组 ${index + 1}`}>
      <div className={styles.row}><strong>级联组 {index + 1}</strong>
        <Button className={styles.actions} size="small" type="text" disabled={busy}
          onClick={() => setGroups(previous => previous.filter((_, pos) => pos !== index))}>删除组</Button></div>
      {!!group.length && <ol className={styles.selection}>{group.map(key => <li key={key}><div className={styles.row}>
        <span>{label(key)} · {key}</span><Button size="small" type="text" className={styles.actions} disabled={busy}
          aria-label={'移除'+label(key)} onClick={() => updateGroup(index,group.filter(node => node !== key))}>移除</Button></div></li>)}</ol>}
      <NodePicker name={`级联组 ${index + 1} 的字段`}
        fields={fields.filter(field => !group.includes(field.key))} disabled={busy || !fields.length}
        onPick={key => updateGroup(index,[...group,key])}/>
    </section>)}
    {config.error && <Alert message={config.error} type="info"/>}
    {groups.length > 0 && <div className={styles.summary} aria-live="polite"><strong>拆表数量（含空表）</strong><br/>
      {config.fields && <p><strong>生成表数 = </strong>{splitCountFormula(config.fields,config.parents,false,label)}</p>}
      <div><Button disabled={!selection || busy || !!config.error} onClick={() => void countGroups()}>试算本次表数</Button> {preview || (!selection && '请先在巡检数据源选择本次记录。')}</div></div>}
  </Modal>;
}
