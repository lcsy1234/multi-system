import type { SourceMeta, InspectionRecord } from "../services/inspectionStore";

export type SourceSelection = {
  appliedQuery?: ReturnType<typeof import('../services/inspectionStore').inspectionFilters>;
  query?: ReturnType<typeof import('../services/inspectionStore').inspectionFilters>;
  meta: SourceMeta;
  row?: InspectionRecord;
  count: number;
  rows: InspectionRecord[];
  loadRows: (limit:number,offset?:number) => Promise<{rows:InspectionRecord[];count:number}>;
  queryRow: (key:string,value:string,limit?:number,offset?:number) => Promise<{rows:InspectionRecord[];count:number}>;
};
