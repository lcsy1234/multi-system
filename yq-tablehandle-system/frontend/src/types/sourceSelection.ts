import type { SourceMeta, InspectionRecord } from "../services/inspectionStore";

export type SourceSelection = {
  meta: SourceMeta;
  row?: InspectionRecord;
  count: number;
};
