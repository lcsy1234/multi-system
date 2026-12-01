export function detailFormula(formula:string, end:number, extra:number, copyOffset:number, footer:boolean) {
  return formula.split(/("(?:[^"]|"")*")/g).map((part,index)=>{
    if(index%2) return part;
    if (/[![\]#]/.test(part) || /\b(?:INDIRECT|OFFSET)\s*\(|\$?\d+\s*:\s*\$?\d+/i.test(part)) throw Error('明细展开暂不支持跨表、间接或整行公式引用');
    return part.replace(/(?<![\w.])(\$?[A-Z]{1,3})(\$?)([1-9]\d*)(?![\w.(])/gi,(match,column,anchor,digits,position)=>{
      const row=Number(digits);
      const expandRange=footer && row===end && /:\s*$/.test(part.slice(0,position));
      return column+anchor+(row+(row>end||expandRange ? extra : 0)+(anchor ? 0 : copyOffset));
    });
  }).join('');
}
