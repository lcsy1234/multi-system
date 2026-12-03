import { rowNumberColumn } from './rowNumberColumn';
import { useContext, useEffect, useRef, useState } from 'react';
import { Alert, Button, Space, Table } from 'antd';
import { RequestContext } from '../../service';
import { FETCH_URLS } from '../../config.url.tablehandle';
import type { SourceField } from '../../services/inspectionStore';

type Props = {
  slots: Record<string, string>; fields: SourceField[];
  onAccept: (bindings: Record<string, string>) => void;
};

export default function MappingSuggestions({ slots, fields, onAccept }: Props) {
  const request = useContext(RequestContext);
  const [matches, setMatches] = useState<Record<string, string>>();
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const active = useRef(true);
  useEffect(() => { active.current = true; return () => { active.current = false; }; }, []);
  async function recommend() {
    setLoading(true); setError(''); setMatches(undefined);
    try {
      const result = await request<unknown>(FETCH_URLS.inspectionMapping, { slots, fields });
      if (!result || typeof result !== 'object' || Array.isArray(result)) throw Error('返回的字段映射无效');
      const valid = Object.fromEntries(Object.entries(result).filter(([address, key]) =>
        Object.hasOwn(slots, address) && fields.some(field => field.key === key)));
      if (active.current) setMatches(valid);
    } catch (cause) { if (active.current) setError(cause instanceof Error ? cause.message : '匹配失败，请重试或手动绑定'); }
    finally { if (active.current) setLoading(false); }
  }
  const rows = Object.entries(matches ?? {}).map(([address, key]) => ({ address, label: slots[address], field: fields.find(field => field.key === key)?.label ?? key, key }));
  return <section aria-label="小虾米字段匹配"><Space wrap>
    <Button disabled={!Object.keys(slots).length || !fields.length} loading={loading} onClick={recommend}>小虾米匹配变量</Button>
    {!!rows.length && <Button onClick={() => onAccept(matches!)}>采用 {rows.length} 项映射</Button>}
  </Space>
    {error && <Alert type="warning" message={error} />}
    {matches && !rows.length && <p role="status">未找到可靠匹配，可在草稿中手动绑定。</p>}
    {!!rows.length && <Table size="small" rowKey="address" dataSource={rows} pagination={false} columns={[
          rowNumberColumn(),
      { title: '位置', dataIndex: 'address' }, { title: '变量', dataIndex: 'label' }, { title: '推荐字段', dataIndex: 'field' }, { title: '字段编码', dataIndex: 'key' },
    ]} />}
  </section>;
}
