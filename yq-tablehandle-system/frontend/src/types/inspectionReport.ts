import type { SheetView } from "../utils/templateSheet";

export type GeneratedReport = {
  url: string; name: string; date: string; code: string; original: Blob;
  values: Record<string, Record<string, string>>; sheets: SheetView[]; missing: string[];
  notes: string[];
  list?: {columns:string[];rows:string[][]};
};
