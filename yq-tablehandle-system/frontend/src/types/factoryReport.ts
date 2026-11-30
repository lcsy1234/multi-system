export type Options = {
  factories: string[];
  lines: string[];
  skus: string[];
  start: string;
  end: string;
  mode: string;
};
export type Filters = {
  Factory: string;
  Start: string;
  End: string;
  Line: string;
  SKU: string;
  Note: string;
};
export type Upload = { id: string; sheets: string[]; name: string };
export type Step = { tool: string; message: string };
export type Report = {
  Mapping: Record<string, string>;
  Rows: number;
  Source: string;
  Sheet: string;
  Headers: string[];
  Filters: Filters;
  Warnings: string[] | null;
  Preview: Record<string, string>[] | null;
  Download: string;
};
