<script>
  // @ts-nocheck

  import favicon from '$lib/assets/favicon.svg';
  import { onMount, tick } from 'svelte';
  import { userState } from '$lib/components/state.svelte';
  import { contacts } from '$lib/js/Messagesfunction';
  let { children } = $props();
  let ws;
  onMount(async () => {
    try {
      await tick();

      ws = new WebSocket(`ws://localhost:8080/api/ws`);
      ws.onopen = () => {
        console.log('open ws');
      };
      ws.onclose = () => {
        console.log('close ws');
      };
      ws.onmessage = (event) => {
        const msg = JSON.parse(event.data);
        switch (msg.type) {
          case 'private':
            userState.update((s) => ({ ...s, lastMessage: msg }));
            break;
          case 'group':
            userState.update((s) => ({ ...s, lastMessage: msg }));
            break;
          case 'log':
            contacts.update((list) => {
              let contact = [];
              for (let user of list) {
                if (String(user.id) === String(msg.id)) {
                  user.online = msg.updateUi;
                  user.loggedin = msg.updateUi;
                  contact.push(user);
                } else {
                  contact.push(user);
                }
              }

              return [...contact];
            });

            break;
        }
      };
    } catch (e) {
      console.error(e);
    }
  });
</script>

<svelte:head>
  <link rel="icon" href={favicon} />
</svelte:head>
{@render children()}

<style global>
  @import '../app.css';
</style>
