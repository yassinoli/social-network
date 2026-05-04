<script>
  // @ts-nocheck
  import messages from '$lib/assets/messages.svg';
  import notifications from '$lib/assets/notifications.svg';
  import logoutIcon from '$lib/assets/logout.svg';
  import defaultAvatar from '$lib/assets/default.jpeg';
  import { onDestroy, onMount, tick } from 'svelte';
  import { userState } from '$lib/components/state.svelte';
  import { contacts } from '$lib/js/Messagesfunction';
  import { wsStore } from '$lib/components/store';
  let showNotificationsState = false;
  let messageNotificationCount = 0;
  let followRequests = [];
  let groupInvitations = [];
  let groupJoinRequests = [];
  let groupNewEvents = [];
  let notificationsLoading = false;
  let notificationTimer;
  let processingNotification = {};
  $: normalNotificationCount = followRequests.length + groupInvitations.length + groupJoinRequests.length + groupNewEvents.length;

  function showNotifications() {
    if (!showNotificationsState) {
      showNotificationsState = true;
      fetchNotifications();
    } else {
      showNotificationsState = false;
    }
  }

  function hideNotifications() {
    showNotificationsState = false;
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

  function resetMessageNotifications() {
    messageNotificationCount = 0;
  }

  function shouldCountMessageNotification(msg) {
    if (!msg || !user_id) return false;
    if (String(msg.sender?.id) === String(user_id)) return false;

    if (typeof window === 'undefined') return true;

    const path = window.location.pathname;
    if (msg.type === 'private') {
      return path !== `/messages/${msg.sender?.id}`;
    }

    if (msg.type === 'group') {
      return path !== `/group/${msg.reciver?.id}/message`;
    }

    return false;
  }

  function updateRecentPrivateContacts(msg) {
    if (!msg || msg.type !== 'private' || !user_id) return;

    const senderId = String(msg.sender?.id ?? '');
    const receiverId = String(msg.reciver?.id ?? '');
    const myId = String(user_id);
    const otherId = senderId === myId ? receiverId : senderId;

    if (!otherId) return;

    contacts.update((list) => {
      if (!Array.isArray(list) || list.length === 0) return list;

      const index = list.findIndex((user) => String(user.id) === otherId);
      if (index === -1) return list;

      const updated = [...list];
      const [contact] = updated.splice(index, 1);
      contact.time = msg.created_at;
      contact.last_message = msg.content || '';
      return [contact, ...updated];
    });
  }

  async function fetchNotifications() {
    notificationsLoading = true;
    try {
      const res = await fetch('http://localhost:8080/api/notifications', {
        method: 'GET',
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error('Failed to fetch notifications');
      }

      const data = await res.json();
      followRequests = data.followRequests || [];
      groupInvitations = data.groupInvitations || [];
      groupJoinRequests = data.groupJoinRequests || [];
      groupNewEvents = data.groupNewEvents || [];
    } catch (error) {
      console.error(error);
      followRequests = [];
      groupInvitations = [];
      groupJoinRequests = [];
      groupNewEvents = [];
    } finally {
      notificationsLoading = false;
    }
  }

  async function acceptFollowRequest(userId) {
    processingNotification = { ...processingNotification, [`follow-accept-${userId}`]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/follow-requests/${userId}/accept`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error('Failed to accept follow request');
      }

      await fetchNotifications();
    } catch (error) {
      console.error(error);
    } finally {
      processingNotification = { ...processingNotification, [`follow-accept-${userId}`]: false };
    }
  }

  async function declineFollowRequest(userId) {
    processingNotification = { ...processingNotification, [`follow-decline-${userId}`]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/follow-requests/${userId}/decline`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error('Failed to decline follow request');
      }

      await fetchNotifications();
    } catch (error) {
      console.error(error);
    } finally {
      processingNotification = { ...processingNotification, [`follow-decline-${userId}`]: false };
    }
  }

  async function acceptGroupInvitation(groupId) {
    processingNotification = { ...processingNotification, [`group-accept-${groupId}`]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/invite/accept`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error('Failed to accept group invitation');
      }

      await fetchNotifications();
    } catch (error) {
      console.error(error);
    } finally {
      processingNotification = { ...processingNotification, [`group-accept-${groupId}`]: false };
    }
  }

  async function declineGroupInvitation(groupId) {
    processingNotification = { ...processingNotification, [`group-decline-${groupId}`]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/invite/decline`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error('Failed to decline group invitation');
      }

      await fetchNotifications();
    } catch (error) {
      console.error(error);
    } finally {
      processingNotification = { ...processingNotification, [`group-decline-${groupId}`]: false };
    }
  }

  async function acceptGroupJoinRequest(groupId, joinUserId) {
    const key = `join-accept-${groupId}-${joinUserId}`;
    processingNotification = { ...processingNotification, [key]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/join-requests/accept`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ userId: joinUserId }),
      });
      if (!res.ok) throw new Error('Failed to accept join request');
      await fetchNotifications();
    } catch (error) {
      console.error(error);
    } finally {
      processingNotification = { ...processingNotification, [key]: false };
    }
  }

  async function declineGroupJoinRequest(groupId, joinUserId) {
    const key = `join-decline-${groupId}-${joinUserId}`;
    processingNotification = { ...processingNotification, [key]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/join-requests/decline`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ userId: joinUserId }),
      });
      if (!res.ok) throw new Error('Failed to decline join request');
      await fetchNotifications();
    } catch (error) {
      console.error(error);
    } finally {
      processingNotification = { ...processingNotification, [key]: false };
    }
  }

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
    fetchNotifications();
    notificationTimer = setInterval(() => {
      fetchNotifications();
    }, 5000);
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
            updateRecentPrivateContacts(msg);
            if (shouldCountMessageNotification(msg)) {
              messageNotificationCount += 1;
            }
            break;
          case 'group':
            userState.update((s) => ({ ...s, lastMessage: msg }));
            if (shouldCountMessageNotification(msg)) {
              messageNotificationCount += 1;
            }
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

  onDestroy(() => {
    clearInterval(notificationTimer);
    if (ws) {
      ws.close();
    }
  });
</script>

<nav>
  <a href="/home" class="website-name">Social Network</a>
  <div class="group-links">
    <a href="/home" class="current-link">Home</a>
    <a href="/messages">Messages</a>
    <a href="/groups">Groups</a>
  </div>
  <div class="user-profile-messages-notifications">
    <button on:click={showNotifications} class="notifications">
      <img src={notifications} alt="notifications" />
      {#if normalNotificationCount > 0}
        <div class="notification-state">
          <div class="notification-state-number">{normalNotificationCount > 9 ? '9+' : normalNotificationCount}</div>
        </div>
      {/if}
    </button>
    <a href="/messages" class="messages-notifications" on:click={resetMessageNotifications}>
      <img src={messages} alt="messages notifications" />
      {#if messageNotificationCount > 0}
        <div class="messages-notifications-state">
          <div class="messages-notifications-state-number">{messageNotificationCount > 9 ? '9+' : messageNotificationCount}</div>
        </div>
      {/if}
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
      <div class="notifications-scroll">
        <div class="empty-div" style="height: 60px;"></div>
        <div class="notifications-title">Notifications</div>

        {#if notificationsLoading && normalNotificationCount === 0}
          <div class="notification-item">
            <p>Loading notifications...</p>
          </div>
        {:else if normalNotificationCount === 0}
          <div class="notification-item">
            <p>No new notifications</p>
          </div>
        {:else}
          {#each followRequests as request (request.userId)}
            <div class="notification-item">
              <p><strong>{request.first_name} {request.last_name}</strong> sent you a follow request.</p>
              <div class="actions">
                <button class="remove-notification" disabled={processingNotification[`follow-decline-${request.userId}`]} on:click={() => declineFollowRequest(request.userId)}> Decline </button>
                <button class="show-post" disabled={processingNotification[`follow-accept-${request.userId}`]} on:click={() => acceptFollowRequest(request.userId)}> Accept </button>
              </div>
            </div>
          {/each}

          {#each groupInvitations as invitation (invitation.groupId)}
            <div class="notification-item">
              <p><strong>{invitation.inviterName}</strong> invited you to join <strong>{invitation.groupName}</strong>.</p>
              <div class="actions">
                <a class="open-link" href={`/group/${invitation.groupId}`}>Open</a>
                <button class="remove-notification" disabled={processingNotification[`group-decline-${invitation.groupId}`]} on:click={() => declineGroupInvitation(invitation.groupId)}> Decline </button>
                <button class="show-post" disabled={processingNotification[`group-accept-${invitation.groupId}`]} on:click={() => acceptGroupInvitation(invitation.groupId)}> Accept </button>
              </div>
            </div>
          {/each}

          {#each groupJoinRequests as jr (`${jr.groupId}-${jr.userId}`)}
            <div class="notification-item">
              <p>
                <strong>{jr.first_name} {jr.last_name}</strong> requested to join
                <strong>{jr.groupName}</strong>.
              </p>
              <div class="actions">
                <a class="open-link" href={`/group/${jr.groupId}`}>Group</a>
                <button class="remove-notification" disabled={processingNotification[`join-decline-${jr.groupId}-${jr.userId}`]} on:click={() => declineGroupJoinRequest(jr.groupId, jr.userId)}> Decline </button>
                <button class="show-post" disabled={processingNotification[`join-accept-${jr.groupId}-${jr.userId}`]} on:click={() => acceptGroupJoinRequest(jr.groupId, jr.userId)}> Accept </button>
              </div>
            </div>
          {/each}

          {#each groupNewEvents as ev (ev.eventId)}
            <div class="notification-item">
              <p>
                New event in <strong>{ev.groupName}</strong>:
                <strong>{ev.eventTitle}</strong>
                <span class="notification-meta"> · {ev.creatorName}</span>
              </p>
              <div class="actions">
                <a class="open-link" href={`/event/${ev.eventId}`}>View event</a>
                <a class="open-link" href={`/group/${ev.groupId}`}>Open group</a>
              </div>
            </div>
          {/each}
        {/if}
      </div>
    </div>
  {/if}
</nav>

<style>
  nav {
    position: relative !important;
    z-index: 200 !important;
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
  .notifications:hover,
  .messages-notifications:hover,
  .header-current-user-picture:hover {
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
    min-width: 15px !important;
    height: 15px !important;
    padding: 0 4px !important;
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
    max-height: 400px !important;
    background-color: white !important;
    position: absolute !important;
    top: 70px !important;
    right: 40px !important;
    box-shadow: 0px 20px 50px 2px #dbdbdb59 !important;
    border-radius: 25px !important;
    z-index: 100 !important;
  }
  .notifications-scroll {
    max-height: 400px !important;
    overflow-y: auto !important;
    padding-bottom: 16px !important;
    border-radius: 25px !important;
  }
  .notifications-title {
    font-size: 20px !important;
    font-weight: 700 !important;
    color: #181c1d !important;
    margin-left: 5% !important;
    margin-bottom: 12px !important;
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
    line-height: 1.5 !important;
  }
  .notification-meta {
    font-size: 12px !important;
    font-weight: 500 !important;
    color: #6a7173 !important;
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
    display: inline-flex !important;
    align-items: center !important;
    justify-content: center !important;
    color: #181c1d !important;
    cursor: pointer !important;
    background-color: #ffd3d3 !important;
    font-size: 14px !important;
    color: #434748 !important;
    font-weight: 600 !important;
    padding: 5px 10px !important;
    border: none !important;
  }
  .show-post {
    width: auto !important;
    height: 30px !important;
    border-radius: 5px !important;
    background-color: #e7e7e783 !important;
    display: inline-flex !important;
    align-items: center !important;
    justify-content: center !important;
    padding: 5px 10px !important;
    cursor: pointer !important;
    font-size: 14px !important;
    background-color: #ffffff !important;
    padding: 5px 10px !important;
    border: none !important;
    color: #181c1d !important;
    font-weight: 600 !important;
  }
  .open-link {
    width: auto !important;
    height: 30px !important;
    border-radius: 5px !important;
    display: inline-flex !important;
    align-items: center !important;
    justify-content: center !important;
    padding: 5px 10px !important;
    cursor: pointer !important;
    font-size: 14px !important;
    background-color: #ffffff !important;
    color: #181c1d !important;
    font-weight: 600 !important;
    border: 1px solid #e7e7e7 !important;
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
