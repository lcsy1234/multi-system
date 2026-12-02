import { useContext, useEffect, useRef, useState } from "react";
import { Button } from "antd";
import { RequestContext } from "../../service";
import { FETCH_URLS } from "../../config.url.tablehandle";
import type { SourceField } from "../../services/inspectionStore";
import styles from "./InspectionChat.module.less";

type Message = { role: "user" | "assistant"; text: string };
type Context = { sheet?: string; cell?: string; label?: string; binding?: string; fields: SourceField[] };

export default function InspectionChat({ open, setOpen, context }: {
  open: boolean; setOpen: (value: boolean) => void; context: Context;
}) {
  const request = useContext(RequestContext);
  const [messages, setMessages] = useState<Message[]>([]);
  const [question, setQuestion] = useState("");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState(false);
  const input = useRef<HTMLTextAreaElement>(null);
  const log = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const lastRequest = useRef<Context & { messages: Message[] }>();
  useEffect(() => { if (open) input.current?.focus(); }, [open]);
  useEffect(() => { if (log.current) log.current.scrollTop = log.current.scrollHeight; }, [open, messages, pending, error]);
  function close() {
    setOpen(false);
    requestAnimationFrame(() => trigger.current?.focus());
  }
  async function send(retry = false) {
    if (pending) return;
    const text = question.trim();
    if (!retry) {
      if (!text) return;
      const history: Message[] = [...messages, { role: "user", text }];
      lastRequest.current = { ...context, messages: history.slice(-11) };
      setMessages(history);
      setQuestion("");
    }
    if (!lastRequest.current) return;
    setPending(true);
    setError(false);
    try {
      const { answer } = await request<{ answer: string }>(FETCH_URLS.inspectionChat, lastRequest.current);
      if (!answer?.trim()) throw Error("答复为空");
      setMessages(history => [...history, { role: "assistant", text: answer }]);
    } catch {
      setError(true);
    } finally {
      setPending(false);
    }
  }
  if (!open) return <button ref={trigger} className={styles.trigger} aria-expanded={false} onClick={() => setOpen(true)}>AI 对话</button>;
  return <aside className={styles.panel} aria-label="AI 对话" onKeyDown={event => { if (event.key === "Escape" && !event.nativeEvent.isComposing) close(); }}>
    <div className={styles.heading}><strong>AI 对话</strong><Button onClick={close} aria-label="收起 AI 对话">收起</Button></div>
    <div className={styles.context}>{[context.sheet || "填报工作台", context.cell, context.label].filter(Boolean).join(" · ")}</div>
    <div className={styles.log} ref={log} role="log" aria-label="对话记录">
      {!messages.length && <p>可以问我某个字段该绑定哪个变量，或怎样写它的公式。</p>}
      {messages.map((message, index) => <div key={index} className={message.role === "user" ? styles.user : styles.reply}><small>{message.role === "user" ? "你" : "AI"}</small>{message.text}</div>)}
      {pending && <p role="status">正在回复…</p>}
      {error && <p role="alert">暂时没有收到回复。 <Button onClick={() => send(true)}>重试</Button></p>}
    </div>
    <form className={styles.composer} onSubmit={event => { event.preventDefault(); void send(); }}>
      <textarea ref={input} aria-label="对话问题" placeholder="询问当前工作表、字段或公式…" maxLength={4000} value={question} onChange={event => setQuestion(event.target.value)} onKeyDown={event => {
        if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing && event.nativeEvent.keyCode !== 229) { event.preventDefault(); void send(); }
      }} />
      <Button aria-label="发送" htmlType="submit" type="primary" disabled={pending || !question.trim()}>发送</Button>
    </form>
  </aside>;
}
