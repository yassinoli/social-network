<script>
  // @ts-nocheck
  import { tick, onMount } from 'svelte';
  import { contacts } from '$lib/js/messages-function.js';
  import Messages from './Messages.svelte';
  import { userState } from './state.svelte';

  export let friendId;
  export let type = 'private'; // 'private' | 'group'

  let message = '';
  let showEmoji = false;
  let messages = [];
  let offset = 0;
  let loading = false;
  let currentId = null;
  let chatRef;
  let MyId;
  let stopLoading = false;

  onMount(() => {
    userState.set({ ...$userState, lastMessage: null });
    currentId = friendId;
    loadMessages(friendId);
  });

  $: if ($userState.lastMessage && offset != 0) {
    const msg = $userState.lastMessage;

    const isRelevant = type === 'group' ? String(msg.reciver.id) === String(friendId) : String(msg.sender.id) === String(friendId) || String(msg.reciver.id) === String(friendId);

    if (isRelevant) {
      offset++;
      messages = [...messages, msg];
      tick().then(() => chatRef.scrollToBottom());
    }

    if (type === 'private') {
      contacts.update((list) => {
        const index = list.findIndex((u) => String(u.id) === String(msg.reciver.id) || String(u.id) === String(msg.sender.id));
        if (index === -1) return list;
        const updated = [...list];
        const [contact] = updated.splice(index, 1);
        contact.time = new Date().toISOString();

        return [contact, ...updated];
      });
    }
  }
  const emojis = ['😀', '😂', '😍', '😎', '😭', '🔥', '👍', '❤️', '😡', '🥶'];

  $: if (friendId && currentId && friendId !== currentId) {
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

  async function loadMessages(forId) {
    if (loading || !forId || stopLoading) return;
    loading = true;
    let lastMessagetime = messages[0] ? messages[0].created_at : '';
    console.log(message + ' ' + lastMessagetime);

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
      if (!res.ok) {
        //Notification for error
        //data.error is the error message sent by the backend
        switch (data1.error) {
          case 'not found':
            //show notification "Chat not found" in case of private chat or "Group not found" in case of group chat
            //navigate back to contacts page or home page

            break;
          case 'notFollowing':
            //show notification "You are not following this user" in case of private chat or "You are not a member of this group" in case of group chat
            //navigate back to contacts page or home page
            break;
          default:
            //server error or unknown error
            break;
        }
        throw new Error(data1.error || 'Failed to fetch messages');
      }

      let data = data1.messages;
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

      if (isFirstLoad) chatRef?.scrollToBottom();
      else {
        chatRef.setScrollTop(chatRef.getScrollHeight() - prevHeight);
      }
    } catch (err) {
      console.error(err);
    }

    loading = false;
  }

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
            //show notification "Chat not found" in case of private chat or "Group not found" in case of group chat
            //navigate back to contacts page or home page

            break;
          case 'notFollowing':
            //show notification "You are not following this user" in case of private chat or "You are not a member of this group" in case of group chat
            //navigate back to contacts page or home page
            break;
          case 'messagelength':
            //show notification "Message is too long or empty" and do nothing else
            break;
          default:
            //server error or unknown error
            break;
        }
        return;
      }
    } catch (err) {
      console.error('Failed to send message:', err);
    }
    return;
  }

  function addEmoji(emoji) {
    message += emoji;
  }
  function toggleEmoji() {
    showEmoji = !showEmoji;
  }
</script>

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
</style>
