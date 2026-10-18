export type PostponementPerson = { id: string; name: string };
export type PostponementStage = { code: string; label: string; certain: boolean; evidence: string };
export type PostponementEvent = {
  executors: PostponementPerson[];
  supervisors: PostponementPerson[];
  milestones: { label: string; date: string }[];
  stage: PostponementStage;
  history: { sourceId: string; date: string; old: string; new: string; reason: string }[];
};
export type PostponementPersonCount = PostponementPerson & { events: number; instruments: number };
export type PostponementReview = {
  events: number; instruments: number; repeatedInstruments: number;
  frequency: { events: number; instruments: number }[];
  executors: PostponementPersonCount[];
  stages: (Omit<PostponementStage, "evidence"> & { events: number })[];
  personEventPairs: number; sharedEvents: number; unidentifiedEvents: number; boundedStageEvents: number;
  monthly: { month: string; events: number }[];
  extensionBins: { label: string; events: number }[];
  medianExtensionDays: number | null; extensionEvents: number; undatedEvents: number;
  firstDate: string; lastDate: string; lastMonthPartial: boolean;
};
