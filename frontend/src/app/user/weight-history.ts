export enum WeightEntrySource {
  /** Peso do cadastro (ou da carga inicial do histórico). Não trava a edição. */
  Initial = 1,
  /** Alteração feita pelo paciente (perfil ou histórico). Um registro por dia. */
  PatientUpdate,
}

export interface WeightEntry {
  id: number;
  weight: number;
  source: WeightEntrySource;
  createdAt: string;
}

export interface WeightHistory {
  /** Em ordem cronológica, do mais antigo ao mais recente; no máximo um por dia. */
  entries: WeightEntry[];
}

export interface WeightUpdate {
  weight: number;
  /** Meta recalculada a partir do novo peso; 0 mantém a atual. */
  caloriesBurned: number;
}
