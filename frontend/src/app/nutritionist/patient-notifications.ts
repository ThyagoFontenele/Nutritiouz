/**
 * O que há de novo em um paciente, do ponto de vista do nutricionista:
 * mensagens dele no chat ainda não lidas e interações com a IA feitas depois da
 * última vez que a aba Histórico de IA foi aberta.
 */
export interface PatientNotifications {
  patientId: number;
  unreadChat: number;
  newAiHistory: number;
}

export function emptyPatientNotifications(patientId: number): PatientNotifications {
  return { patientId, unreadChat: 0, newAiHistory: 0 };
}
