export enum ConsultationStatus {
  InProgress = 1,
  Finished = 2,
}

export interface Consultation {
  id: number;
  nutritionistId: number;
  patientId: number;
  status: ConsultationStatus;
  title: string;
  notes: string;
  observations: string;
  nextSteps: string;
  weight: number;
  measurements: string;
  aiSummary: string;
  consultationDate: string;
  createdAt: string;
}

export interface ConsultationListItem {
  id: number;
  title: string;
  status: ConsultationStatus;
  weight: number;
  hasSummary: boolean;
  consultationDate: string;
  createdAt: string;
}

export interface ConsultationSummaryCard {
  summary: string;
  consultationId: number | null;
  title: string;
  consultationDate: string | null;
}

export interface ConsultationUpsertPayload {
  title: string;
  notes?: string;
  observations?: string;
  nextSteps?: string;
  weight?: number;
  measurements?: string;
  consultationDate?: string;
}
