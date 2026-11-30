export async function checked(response: Response) {
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw Error(body.error || "服务连接失败，请检查后端");
  }
  return response;
}
export async function readEvents(
  res: Response,
  handle: (kind: string, data: string) => void,
) {
  if (!res.body) throw Error("浏览器未提供数据流");
  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
  let buffer = "";
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += value;
      let boundary: number;
      while ((boundary = buffer.indexOf("\n\n")) >= 0) {
        const block = buffer.slice(0, boundary);
        buffer = buffer.slice(boundary + 2);
        const lines = block.split("\n");
        handle(
          lines[0].slice(7),
          lines
            .slice(1)
            .map((s) => s.slice(6))
            .join("\n"),
        );
      }
    }
  } finally {
    reader.releaseLock();
  }
}
