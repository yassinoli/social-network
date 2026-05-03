<script>
</script>

<!-- Use a div, not <main>: the layout already wraps the app in <main>; nested <main> is invalid HTML and breaks DOM structure in browsers. -->
<div class="messages-index-placeholder">
  <div class="chatbegennMess">Select a conversation</div>
  <div class="chatbegennMess">Choose a contact to start messaging</div>
</div>

<style>
  .messages-index-placeholder {
    display: flex;
    flex-direction: column;
    height: 100%;
    align-items: center;
    justify-content: center;
  }
  .chatbegennMess {
    color: grey;
    font-size: x-large;
    font-family: 'Inter', sans-serif;
  }
</style>
