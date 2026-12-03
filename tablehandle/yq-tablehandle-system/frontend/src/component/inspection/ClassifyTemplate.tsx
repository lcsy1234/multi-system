import { useEffect, useState } from 'react';
import { Alert, Button, Modal, Select } from 'antd';
import { currentSource, isTimeField, type SourceField } from '../../services/inspectionStore';
import styles from './ClassifyTemplate.module.less';
import type { TemplateDraft } from '../../services/templateStore';

export default function ClassifyTemplate({ draft, onClose, onSave }: {
  draft: TemplateDraft; onClose: () => void; onSave: (fields: string[]) => Promise<void>;
}) {
  const [fields, setFields] = useState<SourceField[]>([]);
  const [selected, setSelected] = useState(draft.splitFields ?? []);
  const [candidate, setCandidate] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let active = true;
    void currentSource().then(source => {
      if (!active) return;
      setFields(source.fields.filter(field => !isTimeField(field.key)));
    }, reason => { if (active) setError(String(reason.message ?? reason)); });
    return () => { active = false; };
  }, []);
  function moveField(index: number, offset: number) {
    setSelected(previous => {
      const next = [...previous];
      const target = index + offset;
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });
  }
  async function save() {
    setBusy(true);
    try { await onSave(selected); }
    catch (reason) { setError(reason instanceof Error ? reason.message : String(reason)); }
    finally { setBusy(false); }
  }
  return <Modal title="自动拆表项" visible onCancel={onClose} okText="保存拆表字段" confirmLoading={busy}
    okButtonProps={{disabled: !fields.length || !!candidate}} onOk={() => void save()}>
    {error && <Alert message={error} type="error" />}
    <label className={styles.label} htmlFor="inspection-split-field">拆表字段</label>
    <div className={styles.controls}>
      <Select<string> id="inspection-split-field" aria-label="拆表字段" showSearch allowClear
        className={styles.field} value={candidate || undefined} disabled={busy || !fields.length}
        placeholder="搜索字段名称或编码" notFoundContent="没有匹配的拆表字段"
        getPopupContainer={trigger => trigger.parentElement!} dropdownStyle={{zIndex:1500}}
        onChange={key => setCandidate(key ?? '')}
        optionFilterProp="label"
        options={fields.filter(field => !selected.includes(field.key)).map(field => ({
          value: field.key,
          label: field.label + (field.key === 'sku_codes' ? '（品项）' : '') + ' · ' + field.key,
        }))}/>
      <Button disabled={busy || !candidate} onClick={() => {
        setSelected(previous => [...previous, candidate]);
        setCandidate('');
      }}>添加筛选项</Button>
    </div>
    <div className={styles.subheading}>已添加字段 · {selected.length}</div>
    {selected.length ? <ol className={styles.selection} aria-label="已添加的拆表字段">
      {selected.map((key, index) => {
        const name = fields.find(field => field.key === key)?.label ?? key;
        return <li key={key}>
          <div className={styles.row}>
            <div className={styles.fieldName}><strong>{name}</strong><code>{key}</code></div>
            <div className={styles.actions}>
              <Button size="small" type="text" disabled={busy || index === 0} aria-label={'上移' + name}
                onClick={() => moveField(index, -1)}>上移</Button>
              <Button size="small" type="text" disabled={busy || index === selected.length - 1} aria-label={'下移' + name}
                onClick={() => moveField(index, 1)}>下移</Button>
              <Button size="small" type="text" disabled={busy} aria-label={'移除' + name}
                onClick={() => setSelected(previous => previous.filter(field => field !== key))}>移除</Button>
            </div>
          </div>
        </li>;
      })}
    </ol> : <p className={styles.empty}>尚未添加拆表字段</p>}
    <p className={styles.hint}>{candidate ? '点击「添加筛选项」将选中的字段加入列表。' : '执行时自动查找分类值，按列表中的字段顺序拆表。'}</p>
  </Modal>;
}
