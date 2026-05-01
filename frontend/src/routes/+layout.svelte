<script>
  // @ts-nocheck

  import favicon from '$lib/assets/favicon.svg';
  import { onMount, tick } from 'svelte';
  import { userState } from '$lib/components/state.svelte';
  import { contacts } from '$lib/js/Messagesfunction';
  let { children } = $props();
</script>

<svelte:head>
  <link rel="icon" href={favicon} />
</svelte:head>
{@render children()}

<style global>
  @import '../app.css';
</style>
