export function parseManualFields(template: string) {
  if (!/^(?:\s*(?:记录人|复核人?|审核人?|填写人|签名|日期)\s*[:：]\s*(?:年\s*月\s*日\s*)?)+$/u.test(template)) return [];
  return Array.from(template.matchAll(/(记录人|复核人?|审核人?|填写人|签名|日期)(\s*[:：])(\s*)(年\s*月\s*日)?/gu));
}

export function formatManualField(field: RegExpMatchArray, value: string) {
  if (!value) return field[0];
  const formatted = field[4] ? value.replace(/^(\d+)-(\d+)-(\d+)$/, "$1年$2月$3日") : value;
  return field[1] + field[2] + formatted + field[3];
}

export function formatManualFields(template: string, fields: RegExpMatchArray[], next: string[]) {
  let text = template;
  for (let index = fields.length - 1; index >= 0; index--) {
    const match = fields[index], input = next[index];
    if (!input || match.index === undefined) continue;
    text = text.slice(0, match.index) + formatManualField(match, input) + text.slice(match.index + match[0].length);
  }
  return text;
}
