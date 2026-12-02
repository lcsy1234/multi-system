export type ColumnLayout = {
  mode: 'batch' | 'record' | 'block';
  start: string;
  end: string;
  header: string;
  item: string;
  value: string;
  lines: Record<number,string>;
  blockWidth?: number;
  blockBindings?: Record<string,string>;
};
