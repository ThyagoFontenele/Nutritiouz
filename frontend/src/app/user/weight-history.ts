export enum WeightEntrySource {
  /** Peso do cadastro (ou da carga inicial do histórico). Não trava a edição. */
  Initial = 1,
  /** Alteração feita pelo paciente no perfil. Trava novas alterações por 7 dias. */
  PatientUpdate,
}

export interface WeightEntry {
  id: number;
  weight: number;
  source: WeightEntrySource;
  createdAt: string;
}

export interface WeightHistory {
  /** Em ordem cronológica, do mais antigo ao mais recente. */
  entries: WeightEntry[];
  /** Quando o peso volta a poder ser alterado; null se já pode. */
  nextChangeAt: string | null;
}
