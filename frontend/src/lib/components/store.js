// src/lib/stores/ws.js
import { writable } from 'svelte/store';

export const wsStore = writable(/** @type {WebSocket | null} */ (null));
