type Evaluate = (read: (key: string) => string) => string | number;
const priority: Record<string, number> = { "&": 1, "+": 2, "-": 2, "*": 3, "/": 3 };

function numeric(value: string | number) {
  if (String(value).trim() === "" || !Number.isFinite(Number(value))) throw Error("参与运算的值不是有效数字");
  return Number(value);
}

export function compileFormula(source: string) {
  if (source.length > 2000) throw Error("公式过长");
  const tokens = source.match(/\[[^\]\r\n]+\]|"[^"\r\n]*"|\d+(?:\.\d+)?|\S/g) ?? [];
  if (tokens.length > 250) throw Error("公式过于复杂");
  const fields = new Set<string>();
  let position = 0;
  function expression(minimum: number): Evaluate {
    const token = tokens[position++];
    let left: Evaluate;
    if (token === "(") {
      left = expression(1);
      if (tokens[position++] !== ")") throw Error("缺少右括号");
    } else if (token === "-") {
      const operand = expression(4);
      left = read => -numeric(operand(read));
    } else if (token?.startsWith("[") && token.endsWith("]")) {
      const key = token.slice(1, -1);
      fields.add(key);
      left = read => read(key);
    } else if (token?.startsWith('"') && token.length >= 2) left = () => token.slice(1, -1);
    else if (token && /^\d/.test(token)) left = () => numeric(token);
    else throw Error("请输入字段、数字、双引号文本或括号");
    while ((priority[tokens[position]] ?? 0) >= minimum) {
      const operator = tokens[position++];
      const right = expression(priority[operator] + 1);
      const previous = left;
      left = read => {
        const first = previous(read), second = right(read);
        if (operator === "&") return String(first) + String(second);
        const lhs = numeric(first), rhs = numeric(second);
        if (operator === "/" && rhs === 0) throw Error("除数不能为零");
        return numeric(operator === "+" ? lhs + rhs : operator === "-" ? lhs - rhs : operator === "*" ? lhs * rhs : lhs / rhs);
      };
    }
    return left;
  }
  const evaluate = expression(1);
  if (tokens[position]?.startsWith("[") && tokens[position - 1]?.endsWith("]")) throw Error("两个字段之间缺少运算符；要拼接数值和单位，请在中间加 &");
  if (position !== tokens.length) throw Error("请检查运算符和括号");
  return { fields: [...fields], evaluate };
}
