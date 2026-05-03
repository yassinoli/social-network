<!-- Messages.svelte -->
<script>
  import { formatTime } from '$lib/js/Messagesfunction';
  import defaultPic from '$lib/assets/default.jpeg';
  /**
   * @type {any[]}
   */
  export let messages = [];
  export let MyId;
  export let onScroll = () => {};

  /**
   * @type {HTMLDivElement}
   */
  let chatContainer;

  export function scrollToBottom() {
    if (chatContainer) chatContainer.scrollTop = chatContainer.scrollHeight;
  }

  export function getScrollHeight() {
    return chatContainer?.scrollHeight || 0;
  }

  export function getScrollTop() {
    return chatContainer?.scrollTop || 0;
  }

  /**
   * @param {number} value
   */
  export function setScrollTop(value) {
    if (chatContainer) chatContainer.scrollTop = value;
  }
</script>

<div class="chatbar" bind:this={chatContainer} on:scroll={onScroll}>
  {#each messages as msg}
    {@const isMine = msg.sender.id == MyId}
    {@const avatar = msg.sender.avatar?.String ? 'http://localhost:8080/' + msg.sender.avatar.String : defaultPic}
    <div class="msg-row" class:mine={isMine} class:notMine={!isMine}>
      {#if !isMine}
        <div class="avatar">
          <img src={avatar} alt="avatar" />
        </div>
      {/if}
      <div class="bubble" class:bubble-mine={isMine}>
        <div class="content" class:mine={isMine}>
      <div>{msg.sender.fn} {msg.sender.ln}</div>
          {msg.content}
        </div>
        <span class="time" class:time-mine={isMine}>{formatTime(msg.created_at)}</span>
      </div>
      {#if isMine}
        <img class="avatar" src={avatar} alt="avatar" />
      {/if}
    </div>
  {/each}
</div>

<style>
  .chatbar {
    height: 80%;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    margin: 8px 0;
    padding: 10px;
  }

  .msg-row {
    padding: 6px 10px;
    border-radius: 8px;
    max-width: 100%;
    display: flex;
  }
  .msg-row.mine {
    justify-content: flex-end;
  }
  .msg-row.notMine {
    justify-content: flex-start;
  }
  .bubble {
    padding: 8px 12px;
    border-radius: 10px;
    max-width: 60%;
  }
  .avatar {
    width: 40px;
    height: 40px;
    margin-left: 5px;
    border-radius: 50%;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    overflow: hidden;
    background-color: #eeeeee;
    border: 2px solid #ebebeb;
  }
  .avatar > img {
    width: 40px;
    height: auto;
  }
  .content {
    min-height: 20px;
    background: #e7e8ec;
    color: #222;
    font-size: 12px;
    padding: 8px 10px;
    word-wrap: break-word;
    overflow-wrap: break-word;
    white-space: normal;
    max-width: 300px;
    border-radius: 0px 10px 10px 10px;
    font-weight: 600;
  }
  .content.mine {
    border-radius: 10px 0px 10px 10px;
    background: #2b7fff;
    color: white;
  }
  .time {
    color: rgb(126, 126, 126);
    font-size: 10px;
  }
  .time.time-mine {
    display: flex;
    justify-content: flex-end;
    font-size: 13px;
  }
</style>
