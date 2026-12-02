export function coords(address:string):{row:number;col:number} {
  const match=/^([A-Z]{1,3})([1-9]\d{0,6})$/.exec(address);
  if(!match) throw Error('工作表包含无效坐标');
  return {row:Number(match[2]),col:Array.from(match[1]).reduce((value,char)=>value*26+char.charCodeAt(0)-64,0)};
}

export function colName(column:number):string {
  return (column>26 ? colName(Math.floor((column-1)/26)) : '') + String.fromCharCode(65+(column-1)%26);
}
