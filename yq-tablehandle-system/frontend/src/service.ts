import { createContext } from 'react';

export type JsonRequest = <Result>(url: string, data?: unknown, signal?: AbortSignal, method?: 'put') => Promise<Result>;

const previewRequest: JsonRequest = async (url, data, signal, method) => {
  const form = data instanceof FormData;
  const response = await fetch(url, {
    signal,
    method: method ?? (data === undefined ? 'GET' : 'POST'),
    headers: data === undefined || form ? undefined : { 'Content-Type': 'application/json' },
    body: form ? data : JSON.stringify(data),
  });
  if (!response.ok) {
    const payload = await response.json().catch(() => null);
    throw Error(payload?.error || `接口请求失败（HTTP ${response.status}）`);
  }
  return response.json();
};

export const RequestContext = createContext<JsonRequest>(previewRequest);
