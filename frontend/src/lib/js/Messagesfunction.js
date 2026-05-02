// @ts-nocheck
import { writable } from 'svelte/store';

export const contacts = writable(/** @type {any[]} */ ([]));
export const messagerealtime = writable(/** @type {Record<string, any>} */ ({}));

export function formatTime(timestamp, daterecent) {
  const date = new Date(timestamp);
  const now = new Date();
  const diffMs = now - date;
  const diffMinutes = Math.floor(diffMs / 1000 / 60);
  if (date.getFullYear() == 0) {
    return '';
  }
  const isToday = date.getDate() === now.getDate() && date.getMonth() === now.getMonth() && date.getFullYear() === now.getFullYear();

  // Less than 1 minute ago → "now"
  if (diffMinutes < 1) {
    return 'now';
  }

  if (isToday) {
    // show HH:MM AM/PM
    const hours24 = date.getHours();
    const minutes = date.getMinutes().toString().padStart(2, '0');
    const period = hours24 >= 12 ? 'PM' : 'AM';
    const hours12 = hours24 % 12 || 12; // convert 0 → 12
    return `${hours12}:${minutes} ${period}`;
  } else {
    // show DD/MM/YY
    const day = date.getDate().toString().padStart(2, '0');
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const year = date.getFullYear().toString().slice(-2);
    return `${day}/${month}/${year}`;
  }
}
