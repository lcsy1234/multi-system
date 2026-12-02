import { useContext, useState } from 'react';
import { Alert, Button, Input, Modal, Space } from 'antd';
import { RequestContext } from '../../service';
import { downloadFile } from '../../utils/download';
import OnlineWorkbook, { type WorkbookCellEdit } from './OnlineWorkbook';

type Review = {
  revision: number; version: number; state: string; workbook?: string; reason?: string; actor?: string; confirmedAt?: string;
};

const asBlob = (book: string) => new Blob([Uint8Array.from(atob(book), char => char.charCodeAt(0))],
  { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' });

export default function AutomationReviewWorkbook({ path, name, onChanged }: { path: string; name: string; onChanged: () => void }) {
  const request = useContext(RequestContext);
  const [review, setReview] = useState<Review>();
  const [file, setFile] = useState<Blob>();
  const [latest, setLatest] = useState(0);
  const [reason, setReason] = useState('');
  const [editingReason, setEditingReason] = useState(false);
  const [busy, setBusy] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  async function read(revision?: number) {
    const target = await request<Review>(`${path}/review${revision ? `?revision=${revision}` : ''}`);
    if (!target.workbook) throw Error('工作簿内容缺失');
    setFile(asBlob(target.workbook));
    setReview(target);
    if (!revision) setLatest(target.revision);
  }

  async function act(operation: () => Promise<void>) {
    setBusy(true);
    setError('');
    try { await operation(); }
    catch (reason) { setError(reason instanceof Error ? reason.message : String(reason)); }
    finally { setBusy(false); }
  }

  async function save(edits: WorkbookCellEdit[]) {
    if (!review) return;
    setSaving(true);
    try {
      setReview(await request<Review>(`${path}/review`, { revision: review.revision, version: review.version, edits }, undefined, 'put'));
      onChanged();
    } finally { setSaving(false); }
  }

  const editable = !!review && review.revision === latest && review.state === 'PENDING_REVIEW';
  return <section aria-label="自动报表在线核对">
    {error && <Alert type="error" showIcon message={error} />}
    {!review && <Button type="primary" loading={busy} onClick={() => void act(() => read())}>在线核对</Button>}
    {review && file && <>
      <h4>核对版本 {review.revision} · {editable ? '待核对' : '已确认'}</h4>
      {review.reason && <p>订正原因 {review.reason}</p>}
      {review.actor && review.confirmedAt && <p>确认人 {review.actor} · {new Date(review.confirmedAt).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai' })}</p>}
      {editable && <p>可填写单元格值。确认前请先保存改值。</p>}
      <Space wrap>
        {editable && <Button type="primary" disabled={saving} loading={busy} onClick={() => void act(async () => {
          await request(`${path}/review/confirm`, { revision: review.revision, version: review.version });
          await read();
          onChanged();
        })}>确认已保存版本</Button>}
        {!editable && review.revision === latest && <Button onClick={() => setEditingReason(true)}>发起订正</Button>}
        {review.revision > 1 && <Button loading={busy} onClick={() => void act(() => read(review.revision - 1))}>查看上一版</Button>}
        {review.revision !== latest && <Button loading={busy} onClick={() => void act(() => read())}>返回最新版本</Button>}
        <Button disabled={saving} loading={busy} onClick={() => void act(async () => {
          const target = await request<Review>(`${path}/review?revision=${review.revision}`);
          if (!target.workbook) throw Error('工作簿内容缺失');
          const url = URL.createObjectURL(asBlob(target.workbook));
          downloadFile(url, `${name}-核对V${target.revision}.xlsx`);
          setTimeout(() => URL.revokeObjectURL(url), 1000);
        })}>下载核对版本</Button>
      </Space>
      <OnlineWorkbook key={`${review.revision}/${review.state}`} file={file} name={name} readonly={!editable}
        readonlyTitle="已确认工作簿" onCellEdits={editable ? save : undefined} />
      <Modal title="发起订正" visible={editingReason} confirmLoading={busy} okText="创建订正版"
        okButtonProps={{ disabled: !reason.trim() }} onCancel={() => setEditingReason(false)}
        onOk={() => void act(async () => {
          await request(`${path}/review/amend`, { revision: review.revision, version: review.version, reason: reason.trim() });
          setReason('');
          setEditingReason(false);
          await read();
          onChanged();
        })}>
        <label>订正原因 <Input.TextArea aria-label="订正原因" value={reason} maxLength={300} onChange={event => setReason(event.target.value)} /></label>
      </Modal>
    </>}
  </section>;
}
