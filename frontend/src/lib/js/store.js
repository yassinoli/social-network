import { writable } from 'svelte/store';

// Keep contacts in Messagesfunction.js — don't use this one
export const messages = writable([]);
export const friendId = writable(null);
export const myId = writable(null);
