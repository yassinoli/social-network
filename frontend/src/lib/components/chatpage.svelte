<!-- ChatPage.svelte — reusable for both /messages/[id] and /group/[id] -->
<script>
  import { browser } from '$app/environment';
  import { tick, onDestroy, onMount } from 'svelte';
  import { contacts } from '$lib/js/Messagesfunction.js';
  import Messages from './Messages.svelte';
  import { userState } from './state.svelte';
  import { wsStore } from '$lib/components/store';
  /**
   * @type {string}
   */
  export let friendId;
  export let type = 'private'; // 'private' | 'group'

  /** @type {WebSocket | null} */
  let ws = null;
  /** @type {((event: MessageEvent) => void) | null} */
  let wsMessageHandler = null;

  const unsubscribe = wsStore.subscribe((value) => {
    if (ws && wsMessageHandler) {
      ws.removeEventListener('message', wsMessageHandler);
    }

    ws = value;

    if (ws) {
      wsMessageHandler = async (event) => {
        console.log('WebSocket message received:', event.data);

        /** @type {any} */
        const msg = JSON.parse(event.data);
        const isMessage = msg.type === 'private' || msg.type === 'group';
        if (!isMessage) {
          return;
        }

        const isRelevant = type === 'group' ? String(msg.reciver.id) === String(friendId) : String(msg.sender.id) === String(friendId) || String(msg.reciver.id) === String(friendId);
        if (!isRelevant) {
          return;
        }

        messages = [];
        stopLoading = false;
        offset = 0;
        await loadMessages(friendId, true);
      };
      ws.addEventListener('message', wsMessageHandler);
    } else {
      wsMessageHandler = null;
    }
  });

  let message = '';
  let showEmoji = false;
  /**
   * @type {any[]}
   */
  let messages = [];
  let offset = 0;
  let loading = false;
  /**
   * @type {string | null}
   */
  let currentId = null;
  /**
   * @type {import("svelte").SvelteComponent<{ MyId: any; scrollToBottom?: (() => void) | undefined; getScrollTop?: (() => any) | undefined; getScrollHeight?: (() => any) | undefined; messages?: any[] | undefined; setScrollTop?: ((value: any) => void) | undefined; onScroll?: (() => void) | undefined; }, { [evt: string]: CustomEvent<any>; }, {}> & { $$bindings?: string | undefined; } & { scrollToBottom: () => void; getScrollHeight: () => any; getScrollTop: () => any; setScrollTop: (value: any) => void; }}
   */
  let chatRef;
  /**
   * @type {any}
   */
  let MyId;
  let stopLoading = false;
  let failMessageState = false;
  let failMessage = '';

  onMount(() => {
    userState.set({ ...$userState, lastMessage: null });
    currentId = friendId;
    loadMessages(friendId);
  });

  onDestroy(() => {
    if (ws && wsMessageHandler) {
      ws.removeEventListener('message', wsMessageHandler);
    }
    unsubscribe();
  });

  $: if ($userState.lastMessage && offset != 0) {
    /** @type {any} */
    const msg = $userState.lastMessage;

    const isRelevant = type === 'group' ? String(msg.reciver.id) === String(friendId) : String(msg.sender.id) === String(friendId) || String(msg.reciver.id) === String(friendId);

    if (isRelevant && type === 'private') {
      contacts.update((list) => {
        /** @type {number} */
        const index = list.findIndex((u) => String(u.id) === String(msg.reciver.id) || String(u.id) === String(msg.sender.id));
        if (index === -1) return list;
        /** @type {any[]} */
        const updated = [...list];
        const [contact] = updated.splice(index, 1);
        contact.time = new Date().toISOString();

        return [contact, ...updated];
      });
    }
  }
  const emojis = ['😀', '😂', '😍', '😎', '😭', '🔥', '👍', '❤️', '😡', '🥶'];

  $: if (browser && friendId && currentId && friendId !== currentId) {
    messages = [];
    stopLoading = false;
    offset = 0;
    loading = false;
    currentId = friendId;
    loadMessages(friendId);
  }

  function handleScroll() {
    if (chatRef.getScrollTop() === 0) loadMessages(friendId);
  }

  /**
   * @param {string | null} forId
   * @param {boolean} [goToBottom]
   */
  async function loadMessages(forId, goToBottom = false) {
    console.log('Loading messages for', forId);
    if (loading || !forId || stopLoading) return;
    loading = true;
    let lastMessagetime = messages[0] ? messages[0].created_at : '';

    await tick();
    const prevHeight = chatRef?.getScrollHeight();

    try {
      let endpoint = `http://localhost:8080/api/group/chat?id=${forId}&before=${lastMessagetime}`;
      if (type === 'private') {
        endpoint = `http://localhost:8080/api/messages/chat?friend=${forId}&before=${lastMessagetime}`;
      }
      const res = await fetch(endpoint, {
        method: 'GET',
        credentials: 'include',
      });
      const data1 = await res.json();
            let go=`/${type === 'group' ? 'group' : 'messages'}`


      if (!res.ok) {
        console.error('Failed to load messages:', data1.error || res.statusText);

        switch (data1.error) {
          case 'not found':
            failMessage = `${type === 'group' ? 'Group' : 'Chat'} not found`;
            failMessageState = true;
            break;
          case 'notFollowing':
            failMessage = `You are not following this ${type === 'group' ? 'Group' : 'Chat'}`;
            failMessageState = true;
            break;
          default:
            failMessage = 'Failed to send message, please try again later';
            failMessageState = true;
            break;
        }
        throw new Error(data1.error || 'Failed to fetch messages');
      }

      let data = data1.messages;
      console.log('Loaded messages:', data);
      if (data.length === 0) {
        stopLoading = true;
        offset++;
      }
      MyId = data1.user.id;

      if (forId !== currentId) return;

      const isFirstLoad = offset === 0;
      messages = [...data, ...messages];
      offset += data.length;

      await tick();

      if (isFirstLoad || goToBottom) chatRef?.scrollToBottom();
      else {
        chatRef.setScrollTop(chatRef.getScrollHeight() - prevHeight);
        chatRef?.scrollToBottom();
      }
    } catch (err) {
      console.error(err);
    }

    loading = false;
  }

  /**
   * @param {{ preventDefault: () => void; }} e
   */
  async function handleSubmit(e) {
    e.preventDefault();

    if (!message.trim()) return;

    const newMsg = {
      content: message,
      reciver: {
        Id: friendId,
      },
      sender: {
        id: MyId,
      },
      /*  sender_fn
      sender_ln */

      type, // 'private' or 'group' — backend uses this to route correctly
    };

    message = '';

    try {
      const res = await fetch('http://localhost:8080/api/send-message', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newMsg),
        credentials: 'include',
      });
      if (!res.ok) {
        const data1 = await res.json();

        switch (data1.error) {
          case 'not found':
            failMessage = `${type === 'group' ? 'Group' : 'Chat'} not found`;
            failMessageState = true;
            break;
          case 'notFollowing':
            failMessage = `You are not following this ${type === 'group' ? 'Group' : 'Chat'}`;
            failMessageState = true;
            break;
          case 'messagelength':
            failMessage = 'Message is too long or empty';
            failMessageState = true;
            break;
          default:
            failMessage = 'Failed to send message, please try again later';
            failMessageState = true;
            break;
        }
        return;
      }
    } catch (err) {
      console.error('Failed to send message:', err);
    }
    return;
  }

  /**
   * @param {string} emoji
   */
  function addEmoji(emoji) {
    message += emoji;
  }
  function toggleEmoji() {
    showEmoji = !showEmoji;
  }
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
<Messages bind:this={chatRef} {messages} {MyId} onScroll={handleScroll} />

<form class="inputbar" on:submit={handleSubmit}>
  <div class="emojiWrapper">
    <button type="button" class="emojiBtn" on:click={toggleEmoji}>😊</button>
    {#if showEmoji}
      <div class="emojiPopup">
        {#each emojis as e}
          <span on:click={() => addEmoji(e)}>{e}</span>
        {/each}
      </div>
    {/if}
  </div>
  <input class="messagetext" type="text" placeholder="Type a message..." bind:value={message} />
  <button type="submit" class="submitButton">Send</button>
</form>

<style>
  .inputbar {
    display: flex;
    height: 10%;
    gap: 10px;
    border: 2px solid #f1f2f3;
    align-items: center;
    justify-content: center;
    width: 90%;
    margin-left: 5%;
    border-radius: 20px;
    background-color: white;
    padding: 10px;
  }

  .messagetext {
    width: 90%;
    height: 45px;
    border-radius: 10px;
    border: none;
    background-color: #f1f2f3;
    padding-left: 5px;
  }

  .messagetext:focus {
    outline: none;
    border: none;
  }
  .submitButton {
    padding: 6px 12px;
    height: 45px;
    width: 100px;
    color: white;
    font-weight: 600;
    border: none;
    border-radius: 10px;
    background-color: blue;
    cursor: pointer;
  }
  .emojiWrapper {
    position: relative;
  }
  .emojiBtn {
    border: none;
    background: transparent;
    cursor: pointer;
    font-size: 20px;
  }
  .emojiPopup {
    position: absolute;
    bottom: 50px;
    left: 0;
    background: white;
    border: 2px solid #f1f2f3;
    border-radius: 10px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
    width: 200px;
  }
  .emojiPopup span {
    cursor: pointer;
    font-size: 18px;
  }
  .emojiPopup span:hover {
    transform: scale(1.2);
  }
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
