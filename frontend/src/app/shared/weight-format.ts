// O DatePipe/DecimalPipe do app rodam em en-US (não há LOCALE_ID), então o peso
// é formatado aqui para sair com vírgula: 83.5 → "83,5 kg".
const weightFormat = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1 });

/** Só o número, para quando a unidade é desenhada à parte. */
export function formatWeightValue(kg: number): string {
  return weightFormat.format(kg);
}

export function formatWeight(kg: number): string {
  return `${formatWeightValue(kg)} kg`;
}
