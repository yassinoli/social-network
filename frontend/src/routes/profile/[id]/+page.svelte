<script>
  // @ts-nocheck
  import { browser } from '$app/environment';
  import { page } from '$app/stores';
  import commentsIcon from '$lib/assets/comments.svg';
  import defaultprofile from '$lib/assets/default.jpeg';
  import Header from '$lib/components/header.svelte';
  import likes from '$lib/assets/likes.svg';
  import redLikes from '$lib/assets/red-likes.svg';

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
   *   user_id: string;
   *   firstname: string;
   *   lastname: string;
   *   avatar_path: string;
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
  let userFollowingState = '';
  let comments = {};
  let likecount = {};
  let showCommentsState = false;
  let comment = '';
  let commentImageFile = null;
  let commentFileInput;
  let postId = '';
  let successMessageState = false;
  let successMessage = '';
  let failMessageState = false;
  let failMessage = '';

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
      throw new Error(data?.message || data?.error || 'Request failed');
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
    comments = {};
    likecount = {};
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
      comments = {};
      likecount = {};
      postsMessage = 'You do not have permission to view these posts.';
      return;
    }

    try {
      const feedData = await fetchJson(`${API_BASE}/api/posts`, {
        method: 'GET',
        credentials: 'include',
      });

      const visiblePosts = Array.isArray(feedData?.posts) ? feedData.posts : [];
      posts = visiblePosts.filter((post) => post.user_id === userId);
      comments = feedData?.comments || {};
      likecount = feedData?.reactionStats || {};
      postsMessage = posts.length ? '' : 'No posts yet.';
    } catch (error) {
      posts = [];
      comments = {};
      likecount = {};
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

  /**
   * @param {string} path
   */
  function assetUrl(path) {
    return `${API_BASE}/${path}`;
  }

  function followButtonLabel() {
    if (userInfo?.follow_request_pending) return (userFollowingState = 'Cancel Request');
    if (userInfo?.is_following) return (userFollowingState = 'Unfollow');
    return userInfo?.is_private ? (userFollowingState = 'Request Follow') : (userFollowingState = 'Follow');
  }

  /**
   * @param {string | number | Date} date
   * @param {'post' | 'comment'} src
   */
  function formatDate(date, src) {
    const d = new Date(date);

    if (Number.isNaN(d.getTime())) {
      return String(date);
    }

    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    const month = months[d.getMonth()];
    const day = d.getDate();
    const hours = src === 'comment' ? String(d.getHours()).padStart(2, '0') : String((d.getHours() + 23) % 24).padStart(2, '0');
    const minutes = String(d.getMinutes()).padStart(2, '0');

    return `${month} ${day} ${hours}:${minutes}`;
  }

  /**
   * @param {string} id
   */
  function showComments(id) {
    postId = id;
    showCommentsState = true;
  }

  function hideComments() {
    showCommentsState = false;
    comment = '';
    commentImageFile = null;
    if (commentFileInput) {
      commentFileInput.value = '';
    }
  }

  async function handelComment() {
    const formData = new FormData();
    formData.append('comment', comment);
    formData.append('postId', postId);
    if (commentImageFile) {
      formData.append('choose-file', commentImageFile);
    }

    try {
      const res = await fetch(`${API_BASE}/api/add-comment`, {
        method: 'POST',
        body: formData,
        credentials: 'include',
      });

      let data = null;
      try {
        data = await res.json();
      } catch {
        data = null;
      }

      if (!res.ok) {
        showFailMessage(data?.error ?? 'Could not add comment');
        return;
      }

      await loadPosts();
      comment = '';
      commentImageFile = null;
      if (commentFileInput) commentFileInput.value = '';
      showSuccessMessage('Comment added successfully');
    } catch (error) {
      console.error('comment error:', error);
      showFailMessage('Could not add comment');
    }
  }

  /**
   * @param {string} id
   */
  async function handelLikes(id) {
    const params = new URLSearchParams();
    params.append('postId', id);

    try {
      const res = await fetch(`${API_BASE}/api/like-post`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
        body: params.toString(),
        credentials: 'include',
      });

      let data = null;
      try {
        data = await res.json();
      } catch {
        data = null;
      }

      if (!res.ok) {
        showFailMessage(data?.error ?? 'Could not update like');
        return;
      }

      await loadPosts();
    } catch (error) {
      console.error('like error:', error);
      showFailMessage('Could not update like');
    }
  }

  /**
   * @param {string} targetPostId
   */
  function isLiked(targetPostId) {
    const postLikes = likecount[targetPostId] || [];
    return postLikes.some((like) => like.userid === currentUserId);
  }

  /**
   * @param {string} message
   */
  function showSuccessMessage(message) {
    successMessage = message;
    successMessageState = true;

    setTimeout(() => {
      successMessageState = false;
    }, 3000);
  }

  /**
   * @param {string} message
   */
  function showFailMessage(message) {
    failMessage = message;
    failMessageState = true;

    setTimeout(() => {
      failMessageState = false;
    }, 3000);
  }

  function closeSuccessMessage() {
    successMessageState = false;
  }

  function closeFailMessage() {
    failMessageState = false;
  }
</script>

<Header />

{#if successMessageState}
  <div class="success-message">
    <p>{successMessage}</p>
    <button on:click={closeSuccessMessage}>Close</button>
  </div>
{/if}

{#if failMessageState}
  <div class="fail-message">
    <p>{failMessage}</p>
    <button on:click={closeFailMessage}>Close</button>
  </div>
{/if}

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
              {#each posts as post (post.id)}
                <article class="feed-post">
                  <div class="feed-post-head">
                    <div class="feed-owner-block">
                      <img src={post.avatar_path ? assetUrl(post.avatar_path) : defaultprofile} alt="Post owner avatar" class="feed-owner-avatar" />
                      <div class="feed-owner-copy">
                        <p class="feed-owner-name">{post.firstname} {post.lastname}</p>
                        <div class="feed-post-meta">
                          <span>{formatDate(post.created_at, 'post')}</span>
                          <span class="meta-dot">•</span>
                          <span class="post-privacy">{post.privacy}</span>
                        </div>
                      </div>
                    </div>
                  </div>

                  {#if post.image_path}
                    <div class="feed-image-shell">
                      <img src={assetUrl(post.image_path)} alt="Post attachment" class="feed-post-image" />
                    </div>
                  {/if}

                  {#if post.content}
                    <div class="feed-post-content">{post.content}</div>
                  {/if}

                  <div class="feed-post-actions">
                    <button class="action-button" on:click={() => handelLikes(post.id)}>
                      <img src={isLiked(post.id) ? redLikes : likes} alt="likes icon" />
                      <span class="action-count">{(likecount[post.id] || []).length}</span>
                    </button>

                    <button class="action-button" on:click={() => showComments(post.id)}>
                      <img src={commentsIcon} alt="comments icon" />
                      <span class="action-count">{(comments[post.id] || []).length}</span>
                    </button>
                  </div>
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

  {#if showCommentsState}
    <div class="comments-overlay">
      <div class="comments-panel">
        <div class="comments-panel-head">
          <h2>Comments</h2>
          <button class="close-comments-button" on:click={hideComments}>Close</button>
        </div>

        <div class="comments-list">
          {#if (comments[postId] || []).length}
            {#each comments[postId] || [] as commentFromAllComments}
              <div class="comment-row">
                {#if commentFromAllComments.avatar_path}
                  <img class="avatar" src={`http://localhost:8080/${commentFromAllComments.avatar_path}`} alt="User" />
                {:else}
                  <img class="avatar" src={defaultAvatar} alt="User" />
                {/if}
                <div class="comment-body">
                  <div class="comment-head">
                    <span class="comment-author">{commentFromAllComments.author_name}</span>
                    <span class="comment-date">{formatDate(commentFromAllComments.created_at, 'comment')}</span>
                  </div>
                  <div class="comment-content">{commentFromAllComments.content}</div>
                  {#if commentFromAllComments.image_path}
                    <img class="comment-attachment" src={assetUrl(commentFromAllComments.image_path)} alt="Comment attachment" />
                  {/if}
                </div>
              </div>
            {/each}
          {:else}
            <p class="empty-state comments-empty">No comments yet.</p>
          {/if}
        </div>

        <div class="comment-composer">
          <textarea placeholder="Write your comment..." maxlength="200" bind:value={comment}></textarea>
          <input type="file" id="comment-file" bind:this={commentFileInput} accept="image/jpeg,image/jpg,image/png,image/gif,image/webp" on:change={(event) => (commentImageFile = event.currentTarget.files?.[0] ?? null)} />
          <div class="comment-composer-actions">
            <label for="comment-file" class="comment-upload-label">
              {commentImageFile ? commentImageFile.name : 'Attach Image'}
            </label>
            <button on:click={handelComment} disabled={!comment.trim()}> Add Comment </button>
          </div>
        </div>
      </div>
    </div>
  {/if}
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

  .success-message,
  .fail-message {
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 120;
    min-width: 280px;
    max-width: min(92vw, 360px);
    border-radius: 16px;
    padding: 14px 16px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    border: 1px solid #d8ebde;
    background: #effff3;
    color: #155724;
    box-shadow: 0 12px 30px rgba(15, 23, 42, 0.08);
  }

  .fail-message {
    background: #fff1f2;
    color: #9f1239;
    border-color: #fecdd3;
  }

  .success-message p,
  .fail-message p {
    margin: 0;
  }

  .success-message button,
  .fail-message button {
    border: none;
    background: transparent;
    color: inherit;
    font-weight: 700;
    cursor: pointer;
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
    width: 50px;
    height: 50px;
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
    gap: 16px;
  }

  .list-card {
    border-radius: 18px;
    border: 1px solid #dddddf;
    background: #fff;
    padding: 16px 18px;
    color: inherit;
    text-decoration: none;
  }

  .feed-post {
    border-radius: 24px;
    border: 1px solid #e5e7eb;
    background: #fff;
    padding: 20px 22px;
    box-shadow: 0 12px 28px rgba(15, 23, 42, 0.04);
  }

  .feed-post-head {
    padding-bottom: 18px;
    border-bottom: 1px solid #edf0f4;
  }

  .feed-owner-block {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .feed-owner-avatar {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid #eef2f7;
  }

  .feed-owner-copy {
    min-width: 0;
  }

  .feed-owner-name {
    margin: 0;
    font-size: 19px;
    color: #181c1d;
    font-weight: 700;
  }

  .feed-post-meta {
    margin-top: 6px;
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    color: #5f6b7c;
    font-size: 14px;
  }

  .meta-dot {
    line-height: 1;
  }

  .post-privacy {
    text-transform: capitalize;
    font-weight: 700;
  }

  .feed-image-shell {
    margin-top: 18px;
    overflow: hidden;
    border-radius: 18px;
    background: #f8fafc;
  }

  .feed-post-image {
    width: 100%;
    max-height: 600px;
    object-fit: cover;
    display: block;
  }

  .feed-post-content {
    margin-top: 20px;
    font-size: 20px;
    line-height: 1.6;
    color: #111827;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .feed-post-actions {
    margin-top: 20px;
    padding-top: 18px;
    border-top: 1px solid #edf0f4;
    display: flex;
    gap: 28px;
  }

  .action-button {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    border: none;
    background: transparent;
    cursor: pointer;
    padding: 0;
  }

  .action-button img {
    width: 28px;
    opacity: 0.8;
  }

  .action-count {
    font-size: 18px;
    color: #4b5563;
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

  .comments-overlay {
    position: fixed;
    inset: 0;
    z-index: 110;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(15, 23, 42, 0.18);
    padding: 24px;
  }

  .comments-panel {
    width: min(760px, 100%);
    max-height: min(80vh, 900px);
    background: #fff;
    border-radius: 24px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    box-shadow: 0 20px 60px rgba(15, 23, 42, 0.18);
  }

  .comments-panel-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 18px 22px;
    border-bottom: 1px solid #edf0f4;
  }

  .comments-panel-head h2 {
    margin: 0;
    font-size: 20px;
  }

  .close-comments-button {
    border: none;
    border-radius: 10px;
    background: #f1f5f9;
    color: #0f172a;
    padding: 10px 14px;
    font-weight: 700;
    cursor: pointer;
  }

  .comments-list {
    flex: 1;
    overflow-y: auto;
    padding: 6px 22px 0;
  }

  .comment-row {
    display: flex;
    gap: 14px;
    padding: 18px 0;
    border-bottom: 1px solid #edf0f4;
  }

  .comment-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
  }

  .comment-body {
    flex: 1;
    min-width: 0;
  }

  .comment-head {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 6px;
    flex-wrap: wrap;
  }

  .comment-author {
    font-size: 15px;
    font-weight: 700;
    color: #181c1d;
  }

  .comment-date {
    font-size: 12px;
    color: #64748b;
  }

  .comment-content {
    font-size: 16px;
    line-height: 1.5;
    color: #111827;
    word-break: break-word;
    white-space: pre-wrap;
  }

  .comment-attachment {
    max-width: 100%;
    max-height: 300px;
    margin-top: 12px;
    border-radius: 12px;
    object-fit: contain;
    display: block;
  }

  .comments-empty {
    padding-top: 28px;
  }

  .comment-composer {
    padding: 18px 22px 22px;
    border-top: 1px solid #edf0f4;
    background: #fff;
  }

  .comment-composer textarea {
    width: 100%;
    min-height: 110px;
    max-height: 220px;
    resize: vertical;
    border: none;
    border-radius: 16px;
    background: #f8fafc;
    padding: 14px;
    color: #0f172a;
    font: inherit;
    box-sizing: border-box;
  }

  .comment-composer textarea:focus {
    outline: none;
    box-shadow: 0 0 0 3px rgba(203, 213, 225, 0.65);
  }

  .comment-composer input[type='file'] {
    display: none;
  }

  .comment-composer-actions {
    margin-top: 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .comment-upload-label {
    display: inline-block;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    padding: 10px 14px;
    border-radius: 10px;
    background: #f1f5f9;
    color: #334155;
    cursor: pointer;
  }

  .comment-composer-actions button {
    border: none;
    border-radius: 12px;
    background: #111129;
    color: #fff;
    font-weight: 700;
    padding: 11px 16px;
    cursor: pointer;
  }

  .comment-composer-actions button:disabled {
    cursor: not-allowed;
    opacity: 0.6;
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

    .feed-post {
      padding: 18px;
    }

    .feed-post-content {
      font-size: 18px;
    }

    .comments-overlay {
      padding: 16px;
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

    .feed-owner-avatar {
      width: 52px;
      height: 52px;
    }

    .feed-owner-name {
      font-size: 17px;
    }

    .feed-post-actions {
      gap: 20px;
    }

    .action-button img {
      width: 24px;
    }

    .action-count {
      font-size: 16px;
    }

    .comments-overlay {
      padding: 0;
    }

    .comments-panel {
      width: 100%;
      max-height: 100vh;
      height: 100vh;
      border-radius: 0;
    }

    .comment-composer-actions {
      align-items: stretch;
    }

    .comment-upload-label,
    .comment-composer-actions button {
      width: 100%;
      text-align: center;
    }
  }
</style>
