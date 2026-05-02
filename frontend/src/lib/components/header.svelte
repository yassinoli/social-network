<script>
  import messages from '$lib/assets/messages.svg';
  import notifications from '$lib/assets/notifications.svg';
  import logoutIcon from '$lib/assets/logout.svg';
  import defaultAvatar from '$lib/assets/default.jpeg';
  import { onMount, tick } from 'svelte';
  import { userState } from '$lib/components/state.svelte';
  import { contacts } from '$lib/js/Messagesfunction';
  import { wsStore } from '$lib/components/store';
  let showNotificationsState = false;
  
  function showNotifications() {
    if (!showNotificationsState) {
      showNotificationsState = true;
      console.log('show notifications', showNotificationsState);
    } else {
      showNotificationsState = false;
      console.log('hide notifications', showNotificationsState);
    }
  }

  function hideNotifications() {
    showNotificationsState = false;
    console.log('hide notifications', showNotificationsState);
  }
  /**
   * @type {string | null}
   */
  let user_id;
  /**
   * @type {string | null}
   */
  let email;
  /**
   * @type {string | null}
   */
  let first_name;
  /**
   * @type {string | null}
   */
  let last_name;
  /**
   * @type {string | null}
   */
  let is_private;
  /**
   * @type {string | null}
   */
  let avatar_path;
  /**
   * @type {string | null}
   */
  let nickname;
  /**
   * @type {string | null}
   */
  let about_me;
  onMount(() => {
    user_id = localStorage.getItem('user_id');
    if (!user_id) {
      window.location.href = '/';
    }
    email = localStorage.getItem('email');
    if (!email) {
      window.location.href = '/';
    }
    first_name = localStorage.getItem('first_name');
    if (!first_name) {
      window.location.href = '/';
    }
    last_name = localStorage.getItem('last_name');
    if (!last_name) {
      window.location.href = '/';
    }
    is_private = localStorage.getItem('is_private');
    avatar_path = localStorage.getItem('avatar_path');
    nickname = localStorage.getItem('nickname');
    about_me = localStorage.getItem('about_me');
  });

  // logout function that clears the local storage and redirects to the login page
  async function logout() {
    const response = await fetch('http://localhost:8080/api/logout', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      credentials: 'include',
    });
    if (response.ok) {
      console.log('Logged out successfully');
    } else {
      console.error('Logout failed');
    }
    localStorage.clear();
    window.location.href = '/';
  }

  // websocket connection
  /**
   * @type {WebSocket | null}
   */
  let ws;
  onMount(async () => {
    try {
      await tick();

      ws = new WebSocket(`ws://localhost:8080/api/ws`);
      ws.onopen = () => {
        if (ws) {
          wsStore.set(ws); //
        }
        console.log('open ws');
      };
      ws.onclose = () => {
        console.log('close ws');
      };
      ws.onmessage = (event) => {
        console.log('ws message:', event.data);
        const msg = JSON.parse(event.data);
        switch (msg.type) {
          case 'private':
            userState.update((s) => ({ ...s, lastMessage: msg }));
            break;
          case 'group':
            userState.update((s) => ({ ...s, lastMessage: msg }));
            break;
          case 'log':
            contacts.update((list) => {
              /** @type {any[]} */
              let contact = [];
              for (let user of list) {
                if (String(user.id) === String(msg.id)) {
                  user.online = msg.updateUi;
                  user.loggedin = msg.updateUi;
                  contact.push(user);
                } else {
                  contact.push(user);
                }
              }
              return [...contact];
            });

            break;
        }
      };
    } catch (e) {
      console.error(e);
    }
  });
</script>

<nav>
  <div class="website-name">Social Network</div>
  <div class="group-links">
    <a href="/home" class="current-link">Home</a>
    <a href="/messages">Messages</a>
    <a href="/groups">Groups</a>
  </div>
  <div class="user-profile-messages-notifications">
    <button on:click={showNotifications} class="notifications">
      <img src={notifications} alt="notifications" />
      <div class="notification-state">
        <div class="notification-state-number">3</div>
      </div>
    </button>
    <a href="/messages" class="messages-notifications">
      <img src={messages} alt="messages notifications" />
      <div class="messages-notifications-state">
        <div class="messages-notifications-state-number">3</div>
      </div>
    </a>
    <a class="header-current-user-picture" href="/profile/{user_id}">
      {#if avatar_path}
        <img src={'http://localhost:8080/' + avatar_path} alt="current user" />
      {/if}
      {#if !avatar_path}
        <img src={defaultAvatar} alt="current user" />
      {/if}
    </a>
    <button class="logout-button" on:click={logout}>
      <img src={logoutIcon} alt="log out button" />
    </button>
  </div>
  {#if showNotificationsState}
    <div class="notifications-body">
      <button on:click={hideNotifications} class="close-notifications-body">
        <p>Close</p>
      </button>
      <div class="empty-div" style="height: 60px;"></div>
      <div class="notification-item">
        <p>Mostafa Haydar liked your post</p>
        <div class="actions">
          <div class="remove-notification">
            <p>Remove</p>
          </div>
          <div class="show-post">
            <p>Show Post</p>
          </div>
        </div>
      </div>
    </div>
  {/if}
</nav>

<style>
  nav {
    width: 100% !important;
    height: 70px !important;
    background-color: #fafafa !important;
    border-bottom: 2px solid #f1f2f3 !important;
    display: flex !important;
    align-items: center !important;
  }
  .website-name {
    font-size: 24px !important;
    font-weight: 600 !important;
    margin-left: 40px !important;
    color: #181c1d !important;
  }
  .group-links {
    display: flex !important;
    align-items: center !important;
    justify-content: space-between !important;
    gap: 20px !important;
    font-size: 18px !important;
    font-weight: 600 !important;
    color: #434748 !important;
    padding: 10px !important;
    margin-left: 40px !important;
    text-decoration: none !important;
  }
  .group-links > a {
    font-size: 18px !important;
    font-weight: 600 !important;
    color: #434748 !important;
    text-decoration: none !important;
    transition: 0.3s !important;
  }
  .group-links > a:hover {
    color: #181c1d !important;
    transform: scale(1.09) !important;
  }
  .current-link {
    color: #181c1d !important;
  }
  .user-profile-messages-notifications {
    height: 60px !important;
    position: absolute !important;
    right: 40px !important;
    display: flex !important;
    align-items: center !important;
    justify-content: space-between !important;
    gap: 20px !important;
    transition: 0.3s !important;
  }
  .user-profile-messages-notifications > div:hover {
    transform: scale(1.05) !important;
    cursor: pointer !important;
  }
  .notifications,
  .messages-notifications {
    position: relative !important;
    border: none !important;
    background-color: white !important;
    cursor: pointer !important;
  }
  .notification-state,
  .messages-notifications-state {
    width: 15px !important;
    height: 15px !important;
    border-radius: 50% !important;
    background-color: #ff3b30 !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    position: absolute !important;
    top: -5px !important;
    right: -5px !important;
    font-size: 10px !important;
    color: white !important;
  }
  .header-current-user-picture {
    width: 50px !important;
    height: 50px !important;
    display: flex !important;
    align-items: flex-start !important;
    justify-content: center !important;
    overflow: hidden !important;
    border: 2px solid #ebebeb !important;
    border-radius: 50% !important;
  }
  .header-current-user-picture > img {
    width: auto !important;
    height: 50px !important;
    background-color: none !important;
  }
  .logout-button {
    width: 30px !important;
    height: 30px !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    overflow: hidden !important;
    opacity: 0.7 !important;
    border: none !important;
    background-color: white !important;
  }
  .logout-button:hover {
    opacity: 1 !important;
    transform: scale(1.1) !important;
    cursor: pointer !important;
  }
  .logout-button > img {
    width: 30px !important;
  }
  @media (max-width: 700px) {
    .user-profile-messages-notifications {
      right: 2% !important;
    }
  }
  @media (max-width: 700px) {
    .group-links {
      display: none !important;
    }
  }

  .notifications-body {
    width: 300px !important;
    height: 400px !important;
    background-color: white !important;
    position: absolute !important;
    top: 70px !important;
    right: 40px !important;
    box-shadow: 0px 20px 50px 2px #dbdbdb59 !important;
    border-radius: 25px !important;
    z-index: 100 !important;
  }
  .notification-item {
    width: 90% !important;
    height: auto !important;
    background-color: #f1f2f3bd !important;
    margin-left: 5% !important;
    margin-top: 10px !important;
    padding: 10px !important;
    border-radius: 15px !important;
  }
  .notification-item > p {
    font-size: 14px !important;
    color: #434748 !important;
    font-weight: 600 !important;
  }
  .actions {
    width: 100% !important;
    display: flex !important;
    gap: 10px !important;
    margin-top: 10px !important;
    display: flex !important;
    align-items: center !important;
    justify-content: flex-end !important;
  }
  .remove-notification {
    width: auto !important;
    height: 30px !important;
    border-radius: 5px !important;
    background-color: #e7e7e783 !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    color: #181c1d !important;
    cursor: pointer !important;
    background-color: #ffd3d3 !important;
    font-size: 14px !important;
    color: #434748 !important;
    font-weight: 600 !important;
    padding: 5px 10px !important;
  }
  .show-post {
    width: auto !important;
    height: 30px !important;
    border-radius: 5px !important;
    background-color: #e7e7e783 !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    padding: 5px 10px !important;
    cursor: pointer !important;
    font-size: 14px !important;
    background-color: #ffffff !important;
    padding: 5px 10px !important;
  }
  .close-notifications-body {
    width: 80px !important;
    height: 40px !important;
    border-radius: 15px !important;
    background-color: #cdcdcd54 !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    position: absolute !important;
    right: 10px !important;
    top: 10px !important;
    cursor: pointer !important;
    border: none !important;
  }
</style>
