<script>
  import { browser } from '$app/environment';
  import { page } from '$app/stores';
  import defaultprofile from '$lib/assets/default.jpeg';
  import Header from '$lib/components/header.svelte';

  const API_BASE = 'http://localhost:8080';

  /**
   * @typedef {{
   *   posts: number;
   *   followers: number;
   *   following: number;
   * }} ProfileStats
   */

  /**
   * @typedef {{
   *   id: string;
   *   first_name: string;
   *   last_name: string;
   *   email: string;
   *   date_of_birth: string;
   *   avatar_path: string;
   *   nickname: string;
   *   about_me: string;
   *   is_private: boolean;
   *   is_me: boolean;
   *   is_following: boolean;
   *   follow_request_pending: boolean;
   *   can_view_posts: boolean;
   *   can_view_followers: boolean;
   *   can_view_following: boolean;
   *   stats: ProfileStats;
   * }} ProfileInfo
   */

  /**
   * @typedef {{
   *   id: string;
   *   content: string;
   *   image_path: string;
   *   privacy: string;
   *   created_at: string;
   * }} ProfilePost
   */

  /**
   * @typedef {{
   *   id: string;
   *   first_name: string;
   *   last_name: string;
   *   nickname: string;
   *   avatar_path: string;
   * }} ProfileListUser
   */

  /** @type {ProfileInfo | null} */
  let userInfo = null;
  let currentUserId = '';
  let errorMessage = '';
  let isLoading = false;
  let activeTab = 'posts';
  /** @type {ProfilePost[]} */
  let posts = [];
  /** @type {ProfileListUser[]} */
  let followers = [];
  /** @type {ProfileListUser[]} */
  let following = [];
  let postsMessage = '';
  let followersMessage = '';
  let followingMessage = '';
  let followActionLoading = false;
  let privacyLoading = false;
  let lastLoadedKey = '';

  $: userId = $page.params.id;
  $: requestKey = browser && userId ? `${userId}:${currentUserId}` : '';

  if (browser) {
    currentUserId = localStorage.getItem('user_id') ?? '';
  }

  $: if (browser && requestKey && requestKey !== lastLoadedKey) {
    lastLoadedKey = requestKey;
    loadProfile();
  }

  /**
   * @param {string} url
   * @param {RequestInit} [options]
   */
  async function fetchJson(url, options = { credentials: 'include' }) {
    const response = await fetch(url, options);
    let data = null;

    try {
      data = await response.json();
    } catch {
      data = null;
    }

    if (!response.ok) {
      throw new Error(data?.message || 'Request failed');
    }

    return data;
  }

  /**
   * @param {string} path
   */
  function withViewer(path) {
    const url = new URL(`${API_BASE}${path}`);
    if (currentUserId) {
      url.searchParams.set('viewer_id', currentUserId);
    }
    return url.toString();
  }

  async function loadProfile() {
    if (!userId) {
      userInfo = null;
      return;
    }

    isLoading = true;
    errorMessage = '';
    posts = [];
    followers = [];
    following = [];
    postsMessage = '';
    followersMessage = '';
    followingMessage = '';

    try {
      userInfo = await fetchJson(withViewer(`/api/users/${userId}`));
      await Promise.all([loadPosts(), loadFollowers(), loadFollowing()]);
    } catch (error) {
      userInfo = null;
      errorMessage = error instanceof Error ? error.message : 'Unable to load this profile';
    } finally {
      isLoading = false;
    }
    followButtonLabel();
  }

  async function loadPosts() {
    if (!userInfo?.can_view_posts) {
      posts = [];
      postsMessage = 'You do not have permission to view these posts.';
      return;
    }
    try {
      posts = await fetchJson(withViewer(`/api/users/${userId}/posts`));
      postsMessage = posts.length ? '' : 'No posts yet.';
    } catch (error) {
      posts = [];
      postsMessage = error instanceof Error ? error.message : 'Unable to load posts';
    }
  }

  async function loadFollowers() {
    if (!userInfo?.can_view_followers) {
      followers = [];
      followersMessage = 'You do not have permission to view the followers list.';
      return;
    }
    try {
      followers = await fetchJson(withViewer(`/api/users/${userId}/followers`));
      followersMessage = followers.length ? '' : 'No followers yet.';
    } catch (error) {
      followers = [];
      followersMessage = error instanceof Error ? error.message : 'Unable to load followers';
    }
  }

  async function loadFollowing() {
    if (!userInfo?.can_view_following) {
      following = [];
      followingMessage = 'You do not have permission to view the following list.';
      return;
    }
    try {
      following = await fetchJson(withViewer(`/api/users/${userId}/following`));
      followingMessage = following.length ? '' : 'Not following anyone yet.';
    } catch (error) {
      following = [];
      followingMessage = error instanceof Error ? error.message : 'Unable to load following list';
    }
  }

  /**
   * @param {boolean} checked
   */
  async function togglePrivacy(checked) {
    if (!userInfo?.is_me || !currentUserId) return;

    privacyLoading = true;

    try {
      const data = await fetchJson(`${API_BASE}/api/users/${userId}/privacy`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          is_private: !checked,
          viewer_id: currentUserId,
        }),
        credentials: 'include',
      });

      userInfo = {
        ...userInfo,
        is_private: data.is_private,
      };
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : 'Unable to update privacy';
    } finally {
      privacyLoading = false;
    }
  }

  async function toggleFollow() {
    if (!currentUserId || !userInfo || userInfo.is_me) return;

    followActionLoading = true;

    try {
      const method = userInfo.is_following || userInfo.follow_request_pending ? 'DELETE' : 'POST';
      const data = await fetchJson(`${API_BASE}/api/follow/${userId}`, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          viewer_id: currentUserId,
        }),
        credentials: 'include',
      });

      const followersDelta = method === 'POST' && data.is_following ? 1 : method === 'DELETE' && userInfo.is_following ? -1 : 0;

      userInfo = {
        ...userInfo,
        is_following: Boolean(data.is_following),
        follow_request_pending: Boolean(data.follow_request_pending),
        stats: {
          ...userInfo.stats,
          followers: Math.max(0, userInfo.stats.followers + followersDelta),
        },
      };

      await Promise.all([loadPosts(), loadFollowers()]);
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : 'Unable to update follow status';
    } finally {
      followActionLoading = false;
    }
    followButtonLabel();
  }

  /**
   * @param {string} path
   */
  function avatarUrl(path) {
    return path ? `${API_BASE}${path}` : defaultprofile;
  }
  let userFollowingState = '';
  function followButtonLabel() {
    if (userInfo?.follow_request_pending) return (userFollowingState = 'Cancel Request');
    if (userInfo?.is_following) return (userFollowingState = 'Unfollow');
    return userInfo?.is_private ? (userFollowingState = 'Request Follow') : (userFollowingState = 'Follow');
  }
</script>

<Header />

<main>
  <div class="page-shell">
    {#if isLoading}
      <section class="panel status-panel">
        <h1>Loading profile...</h1>
      </section>
    {:else if errorMessage && !userInfo}
      <section class="panel status-panel">
        <h1>{errorMessage}</h1>
      </section>
    {:else if userInfo}
      <section class="panel profile-card">
        <div class="profile-left">
          <img src={avatarUrl(userInfo.avatar_path)} alt="Profile avatar" class="avatar" />

          <div class="info">
            <div class="headline">
              <div>
                <h1>{userInfo.first_name} {userInfo.last_name}</h1>
                {#if userInfo.nickname}
                  <p class="username">@{userInfo.nickname}</p>
                {/if}
              </div>
            </div>

            {#if userInfo.about_me}
              <p class="bio">{userInfo.about_me}</p>
            {/if}

            <div class="stats">
              <div class="stat-item">
                <strong>{userInfo.stats.posts}</strong>
                <span>Posts</span>
              </div>
              <div class="stat-item">
                <strong>{userInfo.stats.followers}</strong>
                <span>Followers</span>
              </div>
              <div class="stat-item">
                <strong>{userInfo.stats.following}</strong>
                <span>Following</span>
              </div>
            </div>

            {#if userInfo.is_me}
              <div class="extra">
                <span class="meta-item">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path
                      d="M4 6.75A1.75 1.75 0 0 1 5.75 5h12.5A1.75 1.75 0 0 1 20 6.75v10.5A1.75 1.75 0 0 1 18.25 19H5.75A1.75 1.75 0 0 1 4 17.25V6.75Zm1.5.39v.11l6.1 4.72a.67.67 0 0 0 .8 0l6.1-4.72v-.11a.25.25 0 0 0-.25-.25H5.75a.25.25 0 0 0-.25.25Zm13 1.99-5.18 4a2.17 2.17 0 0 1-2.64 0l-5.18-4v8.12c0 .14.11.25.25.25h12.5a.25.25 0 0 0 .25-.25V9.13Z"
                    ></path>
                  </svg>
                  {userInfo.email}
                </span>
                <span class="meta-item">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path
                      d="M7.75 3a.75.75 0 0 1 .75.75V5h7V3.75a.75.75 0 0 1 1.5 0V5h.25A2.75 2.75 0 0 1 20 7.75v9.5A2.75 2.75 0 0 1 17.25 20h-10.5A2.75 2.75 0 0 1 4 17.25v-9.5A2.75 2.75 0 0 1 6.75 5H7V3.75A.75.75 0 0 1 7.75 3ZM5.5 10v7.25c0 .69.56 1.25 1.25 1.25h10.5c.69 0 1.25-.56 1.25-1.25V10h-13Zm1.25-3.5c-.69 0-1.25.56-1.25 1.25V8.5h13v-.75c0-.69-.56-1.25-1.25-1.25H17v1.25a.75.75 0 0 1-1.5 0V6.5h-7v1.25a.75.75 0 0 1-1.5 0V6.5h-.25Z"
                    ></path>
                  </svg>
                  Born {userInfo.date_of_birth}
                </span>
              </div>
            {/if}
          </div>
        </div>

        <div class="profile-right">
          {#if userInfo.is_me}
            <label class="privacy-toggle">
              <span>Public profile</span>
              <div class="toggle">
                <input type="checkbox" checked={!userInfo.is_private} disabled={privacyLoading} on:change={(event) => togglePrivacy(event.currentTarget.checked)} />
                <span class="slider"></span>
              </div>
            </label>
          {:else}
            <button class="follow-btn" disabled={followActionLoading || !currentUserId} on:click={toggleFollow}>
              {userFollowingState}
            </button>
          {/if}

          {#if errorMessage && userInfo}
            <p class="inline-error">{errorMessage}</p>
          {/if}
        </div>
      </section>

      <section class="panel">
        <div class="tabs">
          <button class:active={activeTab === 'posts'} on:click={() => (activeTab = 'posts')}>Posts</button>
          <button class:active={activeTab === 'followers'} on:click={() => (activeTab = 'followers')}>Followers</button>
          <button class:active={activeTab === 'following'} on:click={() => (activeTab = 'following')}>Following</button>
        </div>

        {#if activeTab === 'posts'}
          <div class="tab-content">
            {#if posts.length}
              {#each posts as post}
                <article class="list-card">
                  <div class="list-head">
                    <span class="post-privacy">{post.privacy}</span>
                    <span>{post.created_at}</span>
                  </div>
                  {#if post.content}
                    <p>{post.content}</p>
                  {/if}
                  {#if post.image_path}
                    <img src={avatarUrl(post.image_path)} alt="Post attachment" class="post-image" />
                  {/if}
                </article>
              {/each}
            {:else}
              <p class="empty-state">{postsMessage}</p>
            {/if}
          </div>
        {:else if activeTab === 'followers'}
          <div class="tab-content">
            {#if followers.length}
              {#each followers as user}
                <a class="list-card user-row" href={`/profile/${user.id}`}>
                  <img src={avatarUrl(user.avatar_path)} alt="Follower avatar" class="mini-avatar" />
                  <div>
                    <strong>{user.first_name} {user.last_name}</strong>
                    {#if user.nickname}
                      <p>@{user.nickname}</p>
                    {/if}
                  </div>
                </a>
              {/each}
            {:else}
              <p class="empty-state">{followersMessage}</p>
            {/if}
          </div>
        {:else}
          <div class="tab-content">
            {#if following.length}
              {#each following as user}
                <a class="list-card user-row" href={`/profile/${user.id}`}>
                  <img src={avatarUrl(user.avatar_path)} alt="Following avatar" class="mini-avatar" />
                  <div>
                    <strong>{user.first_name} {user.last_name}</strong>
                    {#if user.nickname}
                      <p>@{user.nickname}</p>
                    {/if}
                  </div>
                </a>
              {/each}
            {:else}
              <p class="empty-state">{followingMessage}</p>
            {/if}
          </div>
        {/if}
      </section>
    {:else}
      <section class="panel status-panel">
        <h1>No user found</h1>
      </section>
    {/if}
  </div>
</main>

<style>
  :global(body) {
    margin: 0;
    background: #f8f9fa;
  }

  main {
    min-height: 100vh;
    padding: 24px 28px 32px;
    color: #0f172a;
  }

  .page-shell {
    max-width: 100%;
    margin: 0 auto;
    display: grid;
    gap: 22px;
  }

  .panel {
    background: #ffffff;
    border: 1px solid #dddddf;
    border-radius: 18px;
    box-shadow: none;
  }

  .status-panel {
    padding: 40px 28px;
    text-align: center;
  }

  .profile-card {
    padding: 24px 24px 26px;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 20px;
  }

  .profile-left {
    display: flex;
    gap: 24px;
    flex: 1;
    align-items: flex-start;
  }

  .avatar {
    width: 128px;
    height: 128px;
    border-radius: 50%;
    object-fit: cover;
    border: none;
    flex-shrink: 0;
  }

  .info {
    flex: 1;
    padding-top: 2px;
  }

  .headline {
    margin-bottom: 6px;
  }

  h1 {
    margin: 0;
    font-size: 23px;
    line-height: 1.1;
    font-weight: 700;
  }

  .username {
    margin: 4px 0 0;
    color: #5f6b7c;
    font-size: 15px;
    font-weight: 600;
  }

  .bio {
    margin: 18px 0 16px;
    max-width: 680px;
    color: #24354a;
    line-height: 1.4;
    font-size: 17px;
  }

  .stats {
    display: flex;
    gap: 26px;
    flex-wrap: wrap;
    margin-bottom: 16px;
  }

  .stat-item {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .stats strong {
    font-size: 14px;
    line-height: 1.1;
    color: #000;
  }

  .stats span {
    color: #56677d;
    font-size: 15px;
  }

  .extra {
    display: flex;
    gap: 18px;
    flex-wrap: wrap;
    font-size: 15px;
    color: #31455f;
  }

  .meta-item {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  .meta-item svg {
    width: 16px;
    height: 16px;
    fill: currentColor;
  }

  .profile-right {
    min-width: 220px;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 12px;
    padding-top: 10px;
  }

  .privacy-toggle {
    display: flex;
    align-items: center;
    gap: 12px;
    font-weight: 700;
    color: #000;
    font-size: 15px;
    flex-direction: row-reverse;
  }

  .toggle {
    position: relative;
    width: 34px;
    height: 20px;
  }

  .toggle input {
    opacity: 0;
    width: 0;
    height: 0;
  }

  .slider {
    position: absolute;
    inset: 0;
    background: #d2d5dc;
    border-radius: 999px;
    transition: 0.2s ease;
  }

  .slider::before {
    content: '';
    position: absolute;
    width: 16px;
    height: 16px;
    left: 2px;
    top: 2px;
    border-radius: 50%;
    background: white;
    transition: 0.2s ease;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  }

  .toggle input:checked + .slider {
    background: #111129;
  }

  .toggle input:checked + .slider::before {
    transform: translateX(14px);
  }

  .follow-btn {
    border: none;
    border-radius: 999px;
    padding: 10px 18px;
    background: #111129;
    color: white;
    font-weight: 700;
    cursor: pointer;
    font-size: 14px;
  }

  .follow-btn:disabled {
    cursor: not-allowed;
    opacity: 0.6;
  }

  .inline-error {
    margin: 0;
    color: #b91c1c;
    text-align: right;
    max-width: 240px;
    font-size: 14px;
  }

  .panel + .panel {
    padding: 0;
    border: none;
    background: transparent;
  }

  .tabs {
    display: flex;
    gap: 0;
    margin-bottom: 18px;
    background: #e8e8ee;
    border-radius: 16px;
    padding: 4px;
  }

  .tabs button {
    border: none;
    border-radius: 14px;
    padding: 14px 12px;
    font-weight: 700;
    color: #000;
    background: transparent;
    cursor: pointer;
    flex: 1;
    font-size: 15px;
  }

  .tabs button.active {
    background: #ffffff;
    color: #000;
    box-shadow: 0 1px 0 rgba(0, 0, 0, 0.04);
  }

  .tab-content {
    display: grid;
    gap: 14px;
  }

  .list-card {
    border-radius: 18px;
    border: 1px solid #dddddf;
    background: #fff;
    padding: 16px 18px;
    color: inherit;
    text-decoration: none;
  }

  .list-head {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 10px;
    color: #64748b;
    font-size: 0.9rem;
  }

  .post-privacy {
    text-transform: capitalize;
    font-weight: 700;
  }

  .post-image {
    margin-top: 12px;
    width: 100%;
    max-height: 340px;
    object-fit: cover;
    border-radius: 18px;
  }

  .user-row {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .user-row p {
    margin: 4px 0 0;
    color: #64748b;
  }

  .mini-avatar {
    width: 52px;
    height: 52px;
    border-radius: 16px;
    object-fit: cover;
  }

  .empty-state {
    margin: 0;
    padding: 24px 12px;
    text-align: center;
    color: #64748b;
  }

  @media (max-width: 860px) {
    main {
      padding: 18px 14px 24px;
    }

    .profile-card {
      flex-direction: column;
    }

    .profile-left {
      flex-direction: column;
    }

    .profile-right {
      min-width: 0;
      align-items: stretch;
    }

    .headline {
      flex-direction: column;
    }

    .avatar {
      width: 110px;
      height: 110px;
    }
  }

  @media (max-width: 560px) {
    .panel,
    .panel + .panel,
    .profile-card {
      padding: 16px;
      border-radius: 16px;
    }

    .tabs {
      flex-direction: column;
      gap: 4px;
    }

    .stats {
      gap: 18px;
    }

    .extra {
      flex-direction: column;
      gap: 10px;
    }
  }
</style>
