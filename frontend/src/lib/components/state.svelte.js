import { writable } from "svelte/store";
export const userState = writable({
  fn: 'name',
  ln: 'lname',
  friendid: '0',
  messages: [],
  lastMessage: null,
});