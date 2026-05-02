<script>
  import { page } from '$app/state';
  import Chatpage from '../../../../lib/components/chatpage.svelte';
</script>

<div class="groupchatContainer">
  <Chatpage friendId={page.params.id ?? ''} type="group" />
</div>

<style>
  .groupchatContainer {
    width: 70%;
    height: 80vh;
    background: rgb(122, 122, 122);
    margin-left: 15vw;
    margin-top: 5;
  }
</style>
