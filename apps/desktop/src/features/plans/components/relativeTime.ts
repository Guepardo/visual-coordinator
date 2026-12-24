const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

function parseDate(value: string): Date | null {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

/** Formats an ISO timestamp as a short pt-BR relative label, falling back to date/time. */
export function formatRelativeTime(value: string, now = Date.now()): string {
  const date = parseDate(value);
  if (!date) return value;

  const diff = now - date.getTime();
  if (diff < MINUTE) return 'agora mesmo';
  if (diff < HOUR) {
    const minutes = Math.floor(diff / MINUTE);
    return `há ${minutes} min`;
  }
  if (diff < DAY) {
    const hours = Math.floor(diff / HOUR);
    return `há ${hours} h`;
  }
  if (diff < 7 * DAY) {
    const days = Math.floor(diff / DAY);
    return `há ${days} d`;
  }
  return date.toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });
}

/** Full pt-BR timestamp used for tooltips and accessible labels. */
export function formatDateTime(value: string): string {
  const date = parseDate(value);
  if (!date) return value;
  return date.toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });
}
