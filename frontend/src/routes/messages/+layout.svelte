<script>
  // @ts-nocheck
  import { page } from '$app/stores';
  import { onMount, onDestroy } from 'svelte';
  import { contacts } from '$lib/js/Messagesfunction.js';
  import { formatTime } from '$lib/js/Messagesfunction.js';
  import ownerPicture from '$lib/assets/images.jpeg';
  import commentsIcon from '$lib/assets/comments.svg';
  import likes from '$lib/assets/likes.svg';
  import redLikes from '$lib/assets/red-likes.svg';
  import randomImage from '$lib/assets/random-image.jpeg';
  import messages from '$lib/assets/messages.svg';
  import notifications from '$lib/assets/notifications.svg';
  import { writable } from 'svelte/store';
  import Header from '$lib/components/header.svelte';
  import defaultPicture from '$lib/assets/default.jpeg';
  // import comments from '$lib/assets/comments.svg';  // ligne import
  let now = Date.now();
  let interval;
  let search = writable('');

  onMount(async () => {
    try {
      const res = await fetch('http://localhost:8080/api/messages', {
        method: 'GET',
        credentials: 'include',
      });
      const data = await res.json();
      if (!res.ok) {
        //Notification for error
        //data.error is the error message sent by the backend
        //in this case it will be "server" you should handle it in the frontend to show a user-friendly message example "something went wrong please try again later"
        throw new Error(data.error || 'Failed to fetch contacts');
      }
      contacts.set(data);
      console.log('contacts', data);
      interval = setInterval(() => {
        now = Date.now(); // 🔥 triggers update for ALL users
      }, 60000);
    } catch (err) {}
  });

  onDestroy(() => {
    clearInterval(interval);
  });
  function InputDeviceInfo(e) {
    search.set(e.target.value);
    console.log($search);
  }
</script>

<main>
  <Header />
  <div class="container">
    <div class="left">
      <div>
        <div class="search">
          <div class="titleMessage">Conversations</div>
          <input class="searchinput pl-10 border p-2" placeholder="Search conversations..." on:input={(e) => InputDeviceInfo(e)} />
        </div>

        <div class="mesageContainer">
          {#each $contacts as user (user.id)}
            {#if search == '' || `${user.fn} + ' ' + ${user.ln}`.toLowerCase().includes($search.toLowerCase())}
              {console.log('===========', search)}
              <a href={`/messages/${user.id}`}>
                <div class="user" class:active={$page.params.id === String(user.id)}>
                  <div class="imag" class:active={user.loggedin}>
                    <img src={user.avatar.String!="" ? "http://localhost:8080/"+user.avatar.String : defaultPicture} alt="avatar" width="40" height="40" />
                  </div>
                  <div class="nameMessage">
                    <div class="name">{user.fn + ' ' + user.ln}</div>
                    <div class="onlineOrnot">{user.loggedin ? 'online' : 'offline'}</div>
                  </div>
                  <div class="time">{formatTime(user.time, now)}</div>
                </div>
              </a>
            {/if}
          {/each}
        </div>
      </div>
    </div>

    <div class="right">
      {#key $page.params.id}
        <slot />
      {/key}
    </div>
  </div>
</main>

<style>
  * {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }
  main {
    font-family: 'Inter', sans-serif;
    background: #f8f9fa;
    height: auto;
  }

  :root {
    --enligne: #0dd471;
    --clik: #bedae4;
    --grey: rgb(219, 218, 218);
  }
  .user.active {
    background-color: #d9dfff95;
  }
  a {
    text-decoration: none;
    color: inherit;
  }
  .container {
    width: 100%;
    display: flex;
    height: 100vh;
    flex-wrap: wrap;
    align-items: flex-start;
    justify-content: flex-start;
  }
  .left {
    width: 300px;
    border-right: 2px solid #f1f2f3;
    background: rgb(255, 255, 255);
    color: #181c1d;
    height: 100%;
  }

  .right {
    height: 100%;
    flex: 1;
    overflow: auto;
    background-color: #f8f9fa;
  }

  .search {
    height: 10vh;
    margin-bottom: 30px;
  }

  .user {
    width: 90%;
    margin-left: 5%;
    display: flex;
    align-items: center;
    gap: 10px;
    border-radius: 5px;
    margin-top: 10px;
    height: 50px;
    background-color: #efefef;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    transition: 1s;
  }
  .user:hover {
    transform: scale(1.05);
  }
  .imag {
    width: 40px;
    height: 40px;
    margin-left: 5px;
    border-radius: 50%;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    overflow: hidden;
    background-color: #eeeeee;
  }

  .imag > img {
    width: 40px;
    height: auto;
  }
  .nameMessage {
    width: fit-content;
    display: flex;
    flex-direction: column;
    font-size: 18px;
    color: #181c1d;
  }
  .onlineOrnot {
    font-size: 12px;
    color: #4347489f;
  }
  .time {
    margin-left: auto;
    padding-right: 5px;
    font-size: 11px;
    color: #4347489f;
  }
  input {
    border-radius: 5px;
    width: 90%;
    height: 40px;
    border: 2px solid #f1f2f3;
    margin-left: 5%;
    font-size: 16px;
    padding-left: 5px;
    background-color: #f0f0f0;
    color: #181c1d;
  }
  .titleMessage {
    font-size: 22px;
    margin-left: 5%;
    margin-bottom: 20px;
    margin-top: 40px;
    font-weight: 600;
    color: #181c1d;
  }

  .searchinput {
    width: 90%;
    border: none;
  }
  .searchinput:focus {
    outline: none;
    border: none;
    box-shadow: none;
  }
</style>
