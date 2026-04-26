<script>
  import { page } from '$app/state';
  import Chatpage from '../../../lib/components/chatpage.svelte';
</script>
<Chatpage friendId={page.params.id} type="private" />



<!-- 

foor group
<script>
  // @ts-nocheck
  import { page } from '$app/state';
  import Chatpage from '$lib/components/ChatPage.svelte';
</script>
 
<ChatPage friendId={page.params.id} type="group" />

-->