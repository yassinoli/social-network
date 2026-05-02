<script>
  import { page } from '$app/state';
  import Chatpage from '../../../lib/components/chatpage.svelte';
</script>
<Chatpage friendId={page.params.id ?? ''} type="private" />
