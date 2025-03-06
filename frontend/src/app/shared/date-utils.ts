export class DateUtils {
  static getIsoDate(date: Date): string {
    const newDate = new Date(date);

    const monthPart = (newDate.getUTCMonth() + 1).toString().padStart(2, '0');
    const dayPart = newDate
      .getUTCDate()
      .toString()
      .padStart(2, '0');

    return `${newDate.getUTCFullYear()}-${monthPart}-${dayPart}`;
  }

  static getIsoMonth(month: any): string {
    const monthDate = new Date(month);

    return `${monthDate.getUTCFullYear()}-${monthDate.getUTCMonth() + 1}-1`;
  }

  static getDateFromIsoDate(isoDate: any): Date {
    const date = new Date(isoDate.substring(0, 10));

    return new Date(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate());
  }
}
