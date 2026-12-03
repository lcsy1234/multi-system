import { useContext, useEffect, useState } from 'react';
import { Alert, Checkbox, Input, Modal, Select, Space, Spin } from 'antd';
import { RequestContext } from '../../service';
import { currentSource, isTimeField, readFilterChoices, type FilterChoice, type SourceField } from '../../services/inspectionStore';
import { deriveTemplates } from '../../services/reportLedger';
import type { TemplateDraft } from '../../services/templateStore';
import { classificationHeaderCells } from '../../utils/classificationDraft';
import type { SheetView } from '../../utils/templateSheet';

export default function ClassifyTemplate({ draft, sheets, onClose, onDone }: {
  draft: TemplateDraft; sheets: SheetView[]; onClose: () => void; onDone: (count: number) => void;
}) {
  const request = useContext(RequestContext);
  const [fields, setFields] = useState<SourceField[]>([]);
  const [key, setKey] = useState('');
  const [choices, setChoices] = useState<FilterChoice[]>([]);
  const [selected, setSelected] = useState<FilterChoice[]>([]);
  const [search, setSearch] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let active = true;
    void currentSource().then(source => {
      if (!active) return;
      const eligible = source.fields.filter(field =>
        !isTimeField(field.key) && !['sku_codes','sku_names'].includes(field.key) &&
        !(field.key.endsWith('_name') && source.fields.some(item=>item.key===field.key.replace(/_name$/,'_code'))) &&
        classificationHeaderCells(draft,sheets,field.key).length);
      setFields(eligible);
      setKey(eligible.some(field=>field.key==='line_code') ? 'line_code' : eligible[0]?.key ?? '');
      if (!eligible.length) setError('请先绑定至少一个表头变量，例如线别绑定到产线名称。');
    }, reason=>{if(active)setError(String(reason.message ?? reason));});
    return () => { active = false; };
  }, [draft,sheets]);

  useEffect(() => {
    if (!key) return;
    const controller = new AbortController();
    setLoading(true);
    const timer = window.setTimeout(() => {
      void readFilterChoices([key],search,controller.signal).then(result => {
        if (!controller.signal.aborted) setChoices(result[key] ?? []);
      }, reason => { if (!controller.signal.aborted) setError(String(reason.message ?? reason)); })
        .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    }, search ? 200 : 0);
    return () => { window.clearTimeout(timer); controller.abort(); };
  }, [key,search]);

  async function derive() {
    if (!draft.version || !key || !selected.length || busy) return;
    setBusy(true);
    setError('');
    try {
      const result = await deriveTemplates(request,draft.id,draft.version,key,selected.map(item=>item.value));
      onDone(result.ids.length);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  }

  return <Modal title="自动拆表项 · 派生分类模板" visible onCancel={onClose} cancelButtonProps={{disabled:busy}}
    okText="派生模板" confirmLoading={busy} okButtonProps={{disabled: !key || !selected.length}} onOk={()=>void derive()}>
    <Space direction="vertical" style={{width:'100%'}}>
      {error && <Alert message={error} type="error" />}
      <Select aria-label="拆分字段" placeholder="选择拆分字段" value={key || undefined} disabled={busy}
        style={{width:'100%'}} dropdownStyle={{zIndex:1500}} options={fields.map(field=>({value:field.key,label:field.label}))}
        onChange={value=>{setKey(value);setSearch('');setSelected([]);setChoices([]);setError('');}} />
      <Input aria-label="搜索分类值" placeholder="按编码或名称搜索分类值" value={search}
        disabled={!key || busy} onChange={event=>setSearch(event.target.value)} />
      <div role="group" aria-label="分类值" style={{maxHeight:240,overflowY:'auto'}}>
        <Spin spinning={loading}>
          <Space direction="vertical">
            {[...new Map([...selected,...choices].map(item=>[item.value,item])).values()].map(item=>
              <Checkbox key={item.value} checked={selected.some(choice=>choice.value===item.value)}
                disabled={busy || (selected.length>=100 && !selected.some(choice=>choice.value===item.value))}
                onChange={event=>setSelected(previous=>event.target.checked ? [...previous,item] : previous.filter(choice=>choice.value!==item.value))}>
                {item.label}
              </Checkbox>)}
            {!choices.length && !selected.length && !loading && <span>没有匹配的分类值</span>}
          </Space>
        </Spin>
      </div>
    </Space>
  </Modal>;
}
