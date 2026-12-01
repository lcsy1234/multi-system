import type { SourceMeta, InspectionRecord } from "../services/inspectionStore";

export type SourceSelection = {
  meta: SourceMeta;
  row?: InspectionRecord;
  count: number;
  rows: InspectionRecord[];
  queryRow: (key:string,value:string) => Promise<{rows:InspectionRecord[];count:number}>;
};
