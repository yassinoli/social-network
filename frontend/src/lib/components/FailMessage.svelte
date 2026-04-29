<script>
  // @ts-nocheck

  let { failMessage, failMessageState } = $props();

  function closeFailMessage() {
    failMessageState = false;
  }
</script>

{#if failMessageState}
  <div class="fail-message">
    <p>{failMessage}</p>
    <button on:click={closeFailMessage} class="close-fail-message">
      <p>Close</p>
    </button>
  </div>
{/if}

<style>
  .fail-message {
    width: 300px;
    height: 50px;
    background-color: #effff3;
    color: #155724;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
    border-radius: 15px;
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 1000;
    border: 3px solid #d3ffdd;
  }

  .fail-message {
    background-color: #f8d7da;
    color: #721c24;
    border: 3px solid #ff6363;
  }

  .fail-message > p {
    margin: 0;
  }

  .close-fail-message {
    border: none;
    background-color: transparent;
    cursor: pointer;
    /* font-weight: 600; */
    font-size: 16px;
  }
</style>
