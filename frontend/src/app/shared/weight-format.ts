// O DatePipe/DecimalPipe do app rodam em en-US (não há LOCALE_ID), então o peso
// é formatado aqui para sair com vírgula: 83.5 → "83,5 kg".
const weightFormat = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1 });

export function formatWeight(kg: number): string {
  return `${weightFormat.format(kg)} kg`;
}
