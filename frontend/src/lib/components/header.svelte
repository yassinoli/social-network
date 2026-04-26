<script>
  import messages from '$lib/assets/messages.svg';
  import notifications from '$lib/assets/notifications.svg';
  import logoutIcon from '$lib/assets/logout.svg';
  import defaultAvatar from '$lib/assets/default.jpeg';
  import { onMount } from 'svelte';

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
    // get user data from localStorage
    user_id = localStorage.getItem('user_id');
    email = localStorage.getItem('email');
    first_name = localStorage.getItem('first_name');
    last_name = localStorage.getItem('last_name');
    is_private = localStorage.getItem('is_private');
    avatar_path = localStorage.getItem('avatar_path');
    nickname = localStorage.getItem('nickname');
    about_me = localStorage.getItem('about_me');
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
    <button class="logout-button">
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
    width: 100%;
    height: 70px;
    background-color: #fafafa;
    border-bottom: 2px solid #f1f2f3;
    display: flex;
    align-items: center;
  }
  .website-name {
    font-size: 24px;
    font-weight: 600;
    margin-left: 40px;
    color: #181c1d;
  }
  .group-links {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    font-size: 18px;
    font-weight: 600;
    color: #434748;
    padding: 10px;
    margin-left: 40px;
    text-decoration: none;
  }
  .group-links > a {
    font-size: 18px;
    font-weight: 600;
    color: #434748;
    text-decoration: none;
    transition: 0.3s;
  }
  .group-links > a:hover {
    color: #181c1d;
    transform: scale(1.09);
  }
  .current-link {
    color: #181c1d !important;
  }
  .user-profile-messages-notifications {
    height: 60px;
    position: absolute;
    right: 40px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    transition: 0.3s;
  }
  .user-profile-messages-notifications > div:hover {
    transform: scale(1.05);
    cursor: pointer;
  }
  .notifications,
  .messages-notifications {
    position: relative;
    border: none;
    background-color: white;
    cursor: pointer;
  }
  .notification-state,
  .messages-notifications-state {
    width: 15px;
    height: 15px;
    border-radius: 50%;
    background-color: #ff3b30;
    display: flex;
    align-items: center;
    justify-content: center;
    position: absolute;
    top: -5px;
    right: -5px;
    font-size: 10px;
    color: white;
  }
  .header-current-user-picture {
    width: 50px;
    height: 50px;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    overflow: hidden;
    border: 2px solid #ebebeb;
    border-radius: 50%;
  }
  .header-current-user-picture > img {
    width: 50px;
    height: auto;
  }
  .logout-button {
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    opacity: 0.7;
    border: none;
    background-color: white;
  }
  .logout-button:hover {
    opacity: 1;
    transform: scale(1.1);
    cursor: pointer;
  }
  .logout-button > img {
    width: 30px;
  }
  @media (max-width: 700px) {
    .user-profile-messages-notifications {
      right: 2%;
    }
  }
  @media (max-width: 700px) {
    .group-links {
      display: none;
    }
  }

  .notifications-body {
    width: 300px;
    height: 400px;
    background-color: white;
    position: absolute;
    top: 70px;
    right: 40px;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    border-radius: 25px;
    z-index: 100;
  }
  .notification-item {
    width: 90%;
    height: auto;
    background-color: #f1f2f3bd;
    margin-left: 5%;
    margin-top: 10px;
    padding: 10px;
    border-radius: 15px;
  }
  .notification-item > p {
    font-size: 14px;
    color: #434748;
    font-weight: 600;
  }
  .actions {
    width: 100%;
    display: flex;
    gap: 10px;
    margin-top: 10px;
    display: flex;
    align-items: center;
    justify-content: flex-end;
  }
  .remove-notification {
    width: auto;
    height: 30px;
    border-radius: 5px;
    background-color: #e7e7e783;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #181c1d;
    cursor: pointer;
    background-color: #ffd3d3;
    font-size: 14px;
    color: #434748;
    font-weight: 600;
    padding: 5px 10px;
  }
  .show-post {
    width: auto;
    height: 30px;
    border-radius: 5px;
    background-color: #e7e7e783;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 5px 10px;
    cursor: pointer;
    font-size: 14px;
    background-color: #ffffff;
    padding: 5px 10px;
  }
  .close-notifications-body {
    width: 80px;
    height: 40px;
    border-radius: 15px;
    background-color: #cdcdcd54;
    display: flex;
    align-items: center;
    justify-content: center;
    position: absolute;
    right: 10px;
    top: 10px;
    cursor: pointer;
    border: none;
  }
</style>
