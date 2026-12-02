import type { SourceMeta, InspectionRecord } from "../services/inspectionStore";

export type SourceSelection = {
  meta: SourceMeta;
  row?: InspectionRecord;
  count: number;
  rows: InspectionRecord[];
  loadRows: (limit:number,offset?:number) => Promise<{rows:InspectionRecord[];count:number}>;
  queryRow: (key:string,value:string,limit?:number,offset?:number) => Promise<{rows:InspectionRecord[];count:number}>;
};
