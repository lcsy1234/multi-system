export type ColumnLayout = {
  mode: 'batch' | 'record';
  start: string;
  end: string;
  header: string;
  item: string;
  value: string;
  lines: Record<number,string>;
};
