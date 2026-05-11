<script>
  // @ts-nocheck

  import Header from '$lib/components/header.svelte';
  import commentsIcon from '$lib/assets/comments.svg';
  import likes from '$lib/assets/likes.svg';
  import redLikes from '$lib/assets/red-likes.svg';
  import defaultAvatar from '$lib/assets/default.jpeg';
  import { browser } from '$app/environment';
  import { onMount } from 'svelte';
  import { contacts } from '$lib/js/Messagesfunction.js';

  /**
   * @type {string | Blob}
   */
  let selectedFollowers = [];
  let followers = [];
  let privacy;
  let content = '';

  /**
   * @type {string | Blob | null | undefined}
   */
  let imageFile;
  /**
   * @type {any[] | null | undefined}
   */
  let posts = [];
  let showCommentsState = false;
  let comment = '';
  let commentImageFile;
  /**
   * @type {string}
   */
  let followersSection = false;
  let postId;
  let comments = {};
  /**
   * @type {{ [x: string]: any; }}
   */
  let likecount;
  let params = new URLSearchParams();
  params.append('description', content);
  // @ts-ignore
  params.append('image', imageFile);
  $: if (privacy === 'private') {
    showFollowersSection();
  }

  async function fetchapi() {
    content = '';
    comment = '';

    try {
      const res = await fetch('http://localhost:8080/api/posts', {
        method: 'GET',
        credentials: 'include',
      });
      if (!res.ok) {
        try {
          errBody = await res.json();
        } catch {}
        console.warn('Posts fetch failed:', errBody?.error ?? res.statusText);
        return;
      }
      const homeData = await res.json();
      posts = homeData.posts;
      comments = homeData.comments || {};
      console.log('homeData:', comments);
      likecount = homeData.reactionStats || {};
      followers = homeData.followers || [];
    } catch (error) {
      console.error('error:', error);
    }
  }

  async function handlePublish() {
    try {
      const formData = new FormData();
      formData.append('privacy', privacy);
      formData.append('description', content);
      if (imageFile) {
        formData.append('choose-file', imageFile);
      }
      if (privacy === 'private') {
        selectedFollowers.forEach((id) => formData.append('selectedFollowers', id));
      }

      const res = await fetch('http://localhost:8080/api/create-post', {
        method: 'POST',
        body: formData,
        credentials: 'include',
      });
      if (!res.ok) {
        const data = await res.json();
        showFailMessage(data?.error ?? 'Could not publish post');
        return;
      }
      const data = await res.json();
      fetchapi();
      showSuccessMessage('Post published successfully');
    } catch (error) {
      console.error('error:', error);
    }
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
  }
  let commentFileInput;

  async function handelComment() {
    const formData = new FormData();
    formData.append('comment', comment);
    formData.append('postId', postId);
    if (commentImageFile) {
      formData.append('choose-file', commentImageFile);
    }
    const res = await fetch('http://localhost:8080/api/add-comment', {
      method: 'POST',
      body: formData,
      credentials: 'include',
    });

    if (!res.ok) {
      let data = await res.json();
      showFailMessage(data?.error ?? 'Could not add comment');
      return;
    }
    fetchapi();
    comment = '';
    commentImageFile = null;
    if (commentFileInput) commentFileInput.value = ''; // ← reset l'input
    let data = await res.json();
    showSuccessMessage('Comment added successfully');
  }

  /**
   * @param {any} id
   */
  async function handelLikes(id) {
    postId = id;
    const params = new URLSearchParams();
    params.append('postId', postId);
    const res = await fetch(`http://localhost:8080/api/like-post`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: params.toString(),
      credentials: 'include',
    });

    if (!res.ok) {
      let data = await res.json();
      showFailMessage(data?.error ?? 'Could not update like');
      return;
    }
    let data = await res.json();
    fetchapi();
  }

  /**
   * @type {string | null}
   */
  let userID = null;

  if (browser) {
    userID = localStorage.getItem('user_id');
  }
  /**
   * @param {string | number} postId
   */
  function isLiked(postId) {
    const postLikes = likecount[postId] || [];
    return postLikes.some((/** @type {{ userid: string | null; }} */ l) => l.userid === userID);
  }

  // success and fail message for publish post
  let successMessageState = false;
  let successMessage = '';
  let failMessageState = false;
  let failMessage = '';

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

  function closeSuccessMessage() {
    successMessageState = false;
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

  /**
   * @param {string | number | Date} date
   * @param {string} src
   */
  function formatDate(date, src) {
    const d = new Date(date);

    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

    const month = months[d.getMonth()];
    const day = d.getDate();
    const hours = src === 'comment' ? String(d.getHours()).padStart(2, '0') : String((d.getHours() + 23) % 24).padStart(2, '0');
    const minutes = String(d.getMinutes()).padStart(2, '0');

    return `${month} ${day} ${hours}:${minutes}`;
  }

  function closeFailMessage() {
    failMessageState = false;
  }

  /** Aligned with backend helpers.IsAllowedImageExtension + DetectContentType. */
  const ALLOWED_POST_IMAGE_MIME = ['image/jpeg', 'image/jpg', 'image/png', 'image/gif', 'image/webp'];
  const MAX_POST_IMAGE_BYTES = 2 * 1024 * 1024;

  /**
   * @param {File | undefined | null} file
   */
  function isAllowedPostImageFile(file) {
    if (!file) return false;
    if (ALLOWED_POST_IMAGE_MIME.includes(file.type)) return true;
    const name = file.name.toLowerCase();
    return /\.(jpe?g|png|gif|webp)$/.test(name);
  }

  /**
   * @param {Event & { currentTarget: HTMLInputElement }} e
   */
  function onPostImageSelected(e) {
    const input = e.currentTarget;
    const file = input.files?.[0];
    if (!file) {
      imageFile = undefined;
      return;
    }
    if (!isAllowedPostImageFile(file)) {
      showFailMessage('Please select a JPEG, PNG, GIF, or WebP image.');
      input.value = '';
      imageFile = undefined;
      return;
    }
    if (file.size > MAX_POST_IMAGE_BYTES) {
      showFailMessage('Image must be smaller than 2 MB.');
      input.value = '';
      imageFile = undefined;
      return;
    }
    imageFile = file;
  }

  /**
   * @type {any[] | null | undefined}
   */
  let users = [];
  let recentMessagesLoading = false;

  async function fetchUsers() {
    try {
      const res = await fetch('http://localhost:8080/api/users', {
        method: 'GET',
        credentials: 'include',
      });
      if (!res.ok) {
        let errBody = null;
        try {
          errBody = await res.json();
        } catch {}
        console.warn('Users fetch failed:', errBody?.error ?? res.statusText);
        return;
      }
      const data = await res.json();
      users = data;
    } catch (error) {
      console.error('error:', error);
    }
  }
  function showFollowersSection() {
    followersSection = true;
  }

  function hideFollowerSection() {
    followersSection = false;
  }

  function handelPrivacy() {
    if (privacy !== 'private') {
      followersSection = false;
      return;
    }
    if (selectedFollowers.length === 0) {
      showFailMessage('Please select at least one follower for a private post');
      return;
    }
    followersSection = false;
  }

  async function fetchRecentMessages() {
    recentMessagesLoading = true;
    try {
      const res = await fetch('http://localhost:8080/api/messages', {
        method: 'GET',
        credentials: 'include',
      });
      if (!res.ok) {
        return;
      }

      const data = await res.json();
      contacts.set(data);
    } catch (error) {
      console.error('error:', error);
    } finally {
      recentMessagesLoading = false;
    }
  }

  /**
   * @param {string | null | undefined} message
   */
  function truncateMessage(message) {
    const text = String(message || '').trim();
    if (!text) return 'No messages yet';
    return text.length > 42 ? `${text.slice(0, 41)}...` : text;
  }

  onMount(() => {
    fetchapi();
    fetchUsers();
    fetchRecentMessages();
  });
</script>

<main>
  <Header />
  {#if successMessageState}
    <div class="success-message">
      <p>{successMessage}</p>
      <button on:click={closeSuccessMessage} class="close-success-message">
        <p>Close</p>
      </button>
    </div>
  {/if}

  {#if failMessageState}
    <div class="fail-message">
      <p>{failMessage}</p>
      <button on:click={closeFailMessage} class="close-fail-message">
        <p>Close</p>
      </button>
    </div>
  {/if}

  <div class="body-container">
    <div class="state-container">
      <div class="suggested-people-container">
        <p class="suggested-people-title">People that you may know</p>
        {#if users?.length == 0}
          <p class="no-users-yet">No users in platform yet</p>
        {/if}
        {#each users as user}
          <a href={`/profile/${user.id}`} class="suggested-persone-container">
            <div class="suggested-persone-picture">
              <img src={user.avatar_path ? `http://localhost:8080/${user.avatar_path}` : defaultAvatar} alt="suggested people" />
            </div>
            <p class="suggested-persone-name">{user.first_name} {user.last_name}</p>
          </a>
        {/each}
      </div>
    </div>

    <div class="posts-container">
      <!-- <p class="greeting-message">Welcome Back, Haydar</p> -->
      <div class="new-post-container">
        <label for="post-content" class="post-content-label">Write a new post</label>
        <select id="privacy" class="dropdown" bind:value={privacy} required>
          <option value="public" class="dropdown-item">Public</option>
          <option value="followers" class="dropdown-item">Followers</option>
          <option value="private" class="dropdown-item">Private</option>
        </select>

        {#if followersSection}
          <div class="private-overlay">
            <div class="private-content-container">
              <div class="private-header">
                <h3>Share With...</h3>
                <button class="close-private" on:click={hideFollowerSection}>Close</button>
              </div>

              <div class="followers-list-section">
                {#if followers.length === 0}
                  <p class="no-followers">you don't have any followers yet.</p>
                {:else}
                  {#each followers as follower}
                    <label class="follower-item-selection">
                      <div class="follower-info">
                        <img class="avatar" src={follower.avatar?.String ? 'http://localhost:8080/' + follower.avatar.String : defaultAvatar} alt={follower.fn + ' ' + follower.ln} />
                        <span class="username">{follower.fn + ' ' + follower.ln}</span>
                      </div>
                      <input type="checkbox" value={follower.id} bind:group={selectedFollowers} class="follower-checkbox" />
                    </label>
                  {/each}
                {/if}
              </div>

              <div class="private-footer">
                <p>{selectedFollowers.length} selected</p>
                <button class="confirm-button" on:click={handelPrivacy}>Confirm</button>
              </div>
            </div>
          </div>
        {/if}

        <!-- <p>{privacy}</p> -->
        <textarea name="post-content" id="post-content" class="post-content-textarea" maxlength="1000" bind:value={content} required></textarea>
        <div class="attache-file-publish-button-container">
          <div class="attache-file">
            <label for="choose-file">Image (optionnel)</label>
          </div>
          <input type="file" id="choose-file" class="choose-file" accept="image/jpeg,image/jpg,image/png,image/gif,image/webp" on:change={onPostImageSelected} />

          <button class="publish-button" on:click={handlePublish}>publish</button>
        </div>
      </div>

      {#each posts as post}
        <div class="post-container">
          <div class="post-owner-container">
            <div class="owner-picture">
              {#if post.avatar_path}
                <img src={`http://localhost:8080/${post.avatar_path}`} alt="post-owner-pic" />
              {:else}
                <img src={defaultAvatar} alt="post-owner-pic" />
              {/if}
            </div>
            <div class="owner-name-post-date">
              <p class="owner-name">{post.firstname + ' ' + post.lastname}</p>
              <p class="post-date">{formatDate(post.created_at, 'post')}</p>
            </div>
          </div>
          <div class="image-container">
            {#if post.image_path}
              <img src={`http://localhost:8080/${post.image_path}`} alt="post" />
            {/if}
          </div>
          <div class="post-content-container">{post.content}</div>
          <div class="likes-comments-container">
            <button class="likes-container" on:click={() => handelLikes(post.id)}>
              <img src={isLiked(post.id) ? redLikes : likes} alt="likes-icon" />
              <p class="likes-number">{(likecount[post.id] || []).length}</p>
            </button>
            <button class="comments-container" on:click={() => showComments(post.id)}>
              <img src={commentsIcon} alt="comments-icon" />
              <p class="comments-number">{(comments[post.id] || []).length}</p>
            </button>
          </div>
        </div>
      {/each}
    </div>

    <div class="messages-container">
      <div class="recent-messages-container">
        <div class="recent-messages-title">recent messages</div>
        {#if recentMessagesLoading && $contacts?.length === 0}
          <div class="recent-message-contianer">
            <div class="sender-name-and-message">
              <p>Loading messages...</p>
            </div>
          </div>
        {:else if !$contacts || $contacts?.length === 0}
          <div class="recent-message-contianer">
            <div class="sender-name-and-message">
              <p>No recent conversations yet</p>
              <p>Start chatting with one of your followers.</p>
            </div>
          </div>
        {:else}
          {#each $contacts?.slice(0, 4) as recentMessage}
            <a href={`/messages/${recentMessage.id}`} class="recent-message-contianer">
              <div class="sender-profile">
                <img src={recentMessage.avatar?.String ? 'http://localhost:8080/' + recentMessage.avatar.String : defaultAvatar} alt={recentMessage.fn + ' ' + recentMessage.ln} />
              </div>
              <div class="sender-name-and-message">
                <p>{recentMessage.fn} {recentMessage.ln}</p>
                <p>{truncateMessage(recentMessage.last_message)}</p>
              </div>
            </a>
          {/each}
        {/if}
        <a href="/messages" class="recent-messages-see-all-button">See all Messages</a>
      </div>
    </div>
  </div>

  {#if showCommentsState}
    <div class="comments-body">
      <div class="all-comments-container">
        <button class="close-comments-body" on:click={hideComments}>Close</button>
        {#each comments[postId] || [] as commentFromAllComments}
          <div class="comment">
            {#if commentFromAllComments.avatar_path}
              <img class="avatar" src={`http://localhost:8080/${commentFromAllComments.avatar_path}`} alt="User" />
            {:else}
              <img class="avatar" src={defaultAvatar} alt="User" />
            {/if}
            <div class="comment-body">
              <div class="comment-header">
                <span class="username">{commentFromAllComments.author_name}</span>
                <span class="date">{formatDate(commentFromAllComments.created_at, 'comment')}</span>
              </div>
              <div class="content">{commentFromAllComments.content}</div>
              {#if commentFromAllComments.image_path}
                <img class="comment-attachment" src={`http://localhost:8080${commentFromAllComments.image_path}`} alt="Comment attachment" />
              {/if}
            </div>
          </div>
        {/each}

        <div class="add-comment">
          <textarea placeholder="Write your comment..." maxlength="200" bind:value={comment}></textarea>
          <input type="file" id="comment-file" bind:this={commentFileInput} accept="image/jpeg,image/jpg,image/png,image/gif,image/webp" on:change={(e) => (commentImageFile = e.currentTarget.files?.[0])} />
          <label for="comment-file" class="comment-file-label">
            {commentImageFile ? commentImageFile.name : '📎 Attach Image'}
          </label>
          <button on:click={handelComment}>Add Comment</button>
        </div>
      </div>
    </div>
  {/if}
  <footer>All right are reserved</footer>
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

  .success-message,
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
  .add-comment input[type='file'] {
    display: none;
  }

  .comment-file-label {
    display: inline-block;
    margin-left: 5%;
    margin-top: 8px;
    padding: 7px 14px;
    background-color: #f1f1f1;
    border-radius: 7px;
    font-size: 14px;
    color: #434748;
    cursor: pointer;
    transition: background 0.2s;
    max-width: 90%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .comment-file-label:hover {
    background-color: #e2e3e4;
  }

  .fail-message {
    background-color: #f8d7da;
    color: #721c24;
    border: 3px solid #ff6363;
  }

  .follower-item-selection {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 5%;
    border-bottom: 1px solid #f1f2f3;
    cursor: pointer;
    transition: background 0.2s;
  }

  .follower-item-selection:hover {
    background-color: #f8f9fa;
  }

  .follower-info {
    display: flex;
    align-items: center;
    gap: 15px;
  }

  .follower-checkbox {
    width: 20px;
    height: 20px;
    cursor: pointer;
    accent-color: #181c1d;
  }

  .no-followers {
    text-align: center;
    margin-top: 30px;
    color: #888;
  }

  .private-footer {
    padding: 15px;
    border-top: 2px solid #f1f2f3;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .confirm-button {
    background-color: #181c1d;
    color: white;
    border: none;
    padding: 8px 20px;
    border-radius: 8px;
    cursor: pointer;
  }
  .success-message > p,
  .fail-message > p {
    margin: 0;
  }
  .close-success-message,
  .close-fail-message {
    border: none;
    background-color: transparent;
    cursor: pointer;
    font-size: 16px;
  }

  .body-container {
    width: 100%;
    height: auto;
    display: flex;
  }
  .state-container {
    width: 20%;
  }
  .suggested-people-container {
    width: 100%;
    height: auto;
    background-color: rgb(255, 255, 255);
    margin-top: 50px;
    border-radius: 25px;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    position: relative;
    padding-bottom: 10px;
  }
  .suggested-people-title {
    margin-top: 20px;
    margin-left: 5%;
    margin-right: 5%;
    font-size: 22px;
    font-weight: 600;
    color: #181c1d;
    padding-top: 20px;
  }
  .no-users-yet {
    margin-top: 20px;
    margin-left: 5%;
    color: #4a4a4a;
    margin-bottom: 20px;
  }
  .suggested-persone-container {
    width: 90%;
    height: 50px;
    margin-left: 5%;
    margin-top: 10px;
    display: flex;
    align-items: center;
    border-radius: 5px;
    background-color: #f5f5f598;
    transition: 0.3s;
  }
  .suggested-persone-container:hover {
    transform: scale(1.05);
    cursor: pointer;
    box-shadow: 0px 20px 50px 2px #ebebeb59;
  }
  .suggested-persone-picture {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    overflow: hidden;
    background-color: #eeeeee;
    margin-left: 5px;
  }
  .suggested-persone-picture > img {
    width: 40px;
    height: auto;
  }
  .suggested-persone-name {
    font-size: 14px;
    font-weight: 600;
    color: #434748;
    margin-left: 5px;
  }
  .posts-container {
    width: 60%;
    display: flex;
    justify-content: center;
    align-items: flex-start;
    flex-wrap: wrap;
  }
  .new-post-container {
    width: 80%;
    min-height: 300px;
    background-color: rgb(255, 255, 255);
    margin-top: 50px;
    border-radius: 25px;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    align-content: flex-start;
    align-items: flex-start;
    position: relative;
  }

  .dropdown {
    background: #efefef;
    border: none;
    border-radius: 5px;
    padding: 6px 0;
    width: 120px;
    height: 35px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.077);
    position: absolute;
    right: 5%;
    top: 10px;
    font-size: 16px;
    color: #181c1d;
  }
  .dropdown:active {
    border: none;
  }
  .dropdown-item {
    padding: 10px 14px;
    color: #181c1d;
    font-size: 14px;
    cursor: pointer;
    transition: background 0.15s ease;
  }

  .dropdown-item:hover {
    background: #3a3a3a;
  }
  .dropdown-item:active {
    background: #4a4a4a;
  }
  .choose-file {
    opacity: 0;
  }
  .post-content-label {
    font-size: 24px;
    color: #434748;
    width: 90%;
    margin-top: 20px;
  }
  .post-content-textarea {
    width: 90%;
    min-width: 90%;
    max-width: 90%;
    height: 200px;
    min-height: 200px;
    border: none;
    margin-top: 30px;
    border-radius: 10px;
    background-color: #f1f1f180;
    padding: 10px;
    color: #181c1d;
  }
  .post-content-textarea:focus {
    border: none;
    outline: none;
    box-shadow: 0 0 0 3px rgba(224, 224, 224, 0.507);
  }
  .attache-file-publish-button-container {
    width: 90%;
    height: 50px;
    margin-top: 10px;
    margin-bottom: 20px;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .attache-file {
    width: auto;
    height: 40px;
    border-radius: 7px;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: #e7e7e783;
    padding: 10px;
    color: #181c1d;
    cursor: pointer;
  }
  .publish-button {
    width: auto;
    height: 40px;
    border-radius: 7px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 2px solid #181c1d;
    background-color: #181c1d;
    color: white;
    padding: 10px;
    cursor: pointer;
    font-size: 16px;
  }
  .post-container {
    width: 80%;
    min-height: 300px;
    background-color: rgb(255, 255, 255);
    margin-top: 50px;
    border-radius: 25px;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    align-content: flex-start;
    align-items: flex-start;
  }
  .post-owner-container {
    width: 90%;
    height: 80px;
    margin-top: 40px;
    border-bottom: 2px solid #f1f2f3;
    display: flex;
  }
  .owner-picture {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    overflow: hidden;
    border: 2px solid #ebebeb;
  }
  .owner-picture > img {
    width: auto;
    height: 100%;
  }
  .owner-name-post-date {
    width: auto;
    height: auto;
    margin-left: 20px;
  }
  .owner-name {
    padding-top: 5px;
    font-size: 20px;
    color: #181c1d;
  }
  .post-date {
    padding-top: 5px;
    font-size: 14px;
    color: #434748;
  }
  .image-container {
    width: 90%;
    height: auto;
    margin-top: 20px;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 10px;
    max-height: 600px;
  }
  .image-container > img {
    width: 100%;
    height: auto;
  }
  .post-content-container {
    word-wrap: break-word;
    overflow-wrap: break-word;
    white-space: pre-wrap;
    width: 90%;
    font-size: 22px;
    margin-top: 30px;
  }
  .likes-comments-container {
    width: 90%;
    margin-top: 20px;
    border-top: 2px solid #f1f2f3;
    display: flex;
    padding-top: 20px;
    padding-bottom: 20px;
  }
  .likes-container {
    display: flex;
    cursor: pointer;
    border: none;
    background-color: white;
  }
  .likes-container > img {
    width: 30px;
    opacity: 0.7;
  }
  .likes-container > p {
    font-size: 20px;
    padding-top: 2px;
    padding-left: 3px;
    color: #434748;
  }
  .comments-container {
    display: flex;
    margin-left: 80px;
    cursor: pointer;
    border: none;
    background-color: white;
  }
  .comments-container > img {
    width: 30px;
    opacity: 0.7;
  }
  .comments-container > p {
    font-size: 20px;
    padding-top: 2px;
    padding-left: 3px;
    color: #434748;
  }
  .messages-container {
    width: 20%;
    height: 100vh;
    min-height: 100%;
    display: flex;
  }
  .recent-messages-container {
    width: 95%;
    height: fit-content;
    background-color: white;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    margin-top: 20px;
    border-radius: 25px;
  }
  .recent-messages-title {
    margin-top: 20px;
    margin-left: 5%;
    font-size: 22px;
    font-weight: 600;
    color: #181c1d;
  }
  .recent-message-contianer {
    width: 90%;
    height: 60px;
    border-radius: 10px;
    background-color: #f1f2f3bd;
    margin-left: 5%;
    margin-top: 10px;
    display: flex;
    align-items: center;
    margin-bottom: 10px;
    transition: 0.3s;
  }
  .recent-message-contianer:hover {
    transform: scale(1.05);
    cursor: pointer;
    box-shadow: 0px 20px 50px 2px #ebebeb59;
  }
  .sender-profile {
    width: 50px;
    height: 50px;
    border-radius: 50%;
    overflow: hidden;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    margin-left: 10px;
    border: 2px solid #ebebeb;
  }
  .sender-profile > img {
    width: auto;
    height: 100%;
  }
  .sender-name-and-message {
    height: 50px;
  }
  .sender-name-and-message > p:first-child {
    font-size: 16px;
    font-weight: 600;
    padding-left: 10px;
    padding-top: 5px;
    color: #181c1d;
  }
  .sender-name-and-message > p:nth-child(2) {
    font-size: 14px;
    padding-left: 10px;
    color: #434748;
  }
  .recent-messages-see-all-button {
    width: 100%;
    height: 60px;
    border-radius: 0px 0px 10px 10px;
    background-color: #e9e9e9;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: 0.3s;
    text-decoration: none;
    color: #181c1d;
  }
  .recent-messages-see-all-button:hover {
    background-color: #181c1d;
    color: white;
  }
  footer {
    width: 100%;
    padding-top: 40px;
    color: #434748;
    font-size: 16px;
    padding-bottom: 40px;
    text-align: center;
  }

  .comments-body {
    width: 100%;
    height: 100vh;
    background-color: #19121217;
    position: fixed;
    top: 0;
    left: 0;
    z-index: 99;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }
  .all-comments-container {
    width: 50%;
    height: 80%;
    background-color: #ffffff;
    border-radius: 20px;
    overflow-y: auto;
    overflow-x: hidden;
    position: relative;
  }
  .close-comments-body {
    width: 80px;
    height: 40px;
    border-radius: 5px;
    background-color: #e7e7e754;
    color: #181c1d;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-top: 15px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    margin-left: 70%;
    border: none;
  }
  .comment {
    width: 90%;
    display: flex;
    gap: 15px;
    border-bottom: 2px solid #f1f2f3;
    padding: 5px;
    margin-bottom: 15px;
    border-radius: 5px 5px 0px 0px;
    margin-top: 25px;
    margin-left: 5%;
  }
  .avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
  }
  .comment-body {
    flex: 1;
  }
  .comment-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 5px;
  }
  .username {
    font-weight: bold;
    font-size: 15px;
    color: #181c1d;
  }
  .date {
    font-size: 12px;
    color: #434748;
  }
  .content {
    font-size: 17px;
    color: #181c1d;
    line-height: 1.5;
    word-break: break-all;
  }
  .add-comment {
    background: #fff;
    border-radius: 10px;
    margin-bottom: 20px;
  }
  .add-comment textarea {
    width: 90%;
    min-width: 90%;
    max-width: 90%;
    height: 100px;
    min-height: 100px;
    max-height: 200px;
    border: none;
    margin-top: 10px;
    border-radius: 10px;
    background-color: #f1f1f180;
    padding: 10px;
    color: #181c1d;
    margin-left: 5%;
  }
  .add-comment textarea:focus {
    border: none;
    outline: none;
    box-shadow: 0 0 0 3px rgba(224, 224, 224, 0.507);
  }
  .add-comment button {
    width: auto;
    height: 40px;
    border-radius: 7px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 2px solid #181c1d;
    background-color: #181c1d;
    color: white;
    padding: 10px;
    cursor: pointer;
    font-size: 16px;
    margin-top: 10px;
    position: absolute;
    right: 5%;
  }
  .private-overlay {
    width: 100%;
    height: 100vh;
    background-color: rgba(0, 0, 0, 0.4);
    position: fixed;
    top: 0;
    left: 0;
    z-index: 150;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .private-content-container {
    width: 40%;
    height: 60%;
    background-color: #ffffff;
    border-radius: 20px;
    padding: 20px;
    display: flex;
    flex-direction: column;
    box-shadow: 0px 10px 30px rgba(0, 0, 0, 0.2);
  }

  .private-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 2px solid #f1f2f3;
    padding-bottom: 15px;
    margin-bottom: 15px;
  }

  .private-header h3 {
    font-size: 20px;
    color: #181c1d;
  }
  .comment-attachment {
    max-width: 100%;
    max-height: 300px;
    margin-top: 10px;
    border-radius: 8px;
    object-fit: contain;
    display: block;
  }

  .close-private {
    padding: 8px 16px;
    border-radius: 8px;
    background-color: #f1f2f3;
    border: none;
    cursor: pointer;
    font-weight: 600;
    transition: background 0.2s;
  }

  .close-private:hover {
    background-color: #e2e3e4;
  }

  .followers-list-section {
    flex: 1;
    overflow-y: auto;
  }

  @media (max-width: 700px) {
    .private-content-container {
      width: 90%;
      height: 70%;
    }
  }

  @media (max-width: 1300px) {
    .state-container {
      width: 25%;
    }
    .posts-container {
      width: 50%;
    }
    .new-post-container,
    .post-container {
      width: 96%;
    }
    .messages-container {
      width: 25%;
    }
    .recent-messages-container {
      width: 95%;
    }
    .all-comments-container {
      width: 70%;
    }
  }
  @media (max-width: 1000px) {
    .state-container {
      width: 30%;
    }
    .posts-container {
      width: 70%;
    }

    .new-post-container,
    .post-container {
      width: 96%;
    }
    .messages-container {
      width: 0%;
      display: none;
    }
    .recent-messages-container {
      width: 100%;
    }
    .all-comments-container {
      width: 80%;
    }
  }
  @media (max-width: 700px) {
    .body-container {
      flex-direction: column;
    }
    .state-container {
      width: 96%;
      margin-left: 2%;
    }
    .posts-container {
      width: 100%;
    }
    .new-post-container {
      width: 96%;
      min-height: 300px;
      max-height: 600px;
      margin-top: 40px;
    }
    .post-content-label {
      font-size: 20px;
      margin-top: 10px;
    }
    .post-content-textarea {
      width: 94%;
      min-width: 94%;
      max-width: 94%;
    }
    .attache-file-publish-button-container {
      width: 94%;
      margin-bottom: 10px;
    }
    .post-container {
      width: 96%;
      min-height: 300px;
      max-height: 1000px;
    }
    .post-owner-container {
      width: 94%;
      height: 70px;
      margin-top: 20px;
    }
    .owner-picture {
      width: 50px;
      height: 50px;
    }
    .owner-name {
      font-size: 18px;
    }
    .post-date {
      font-size: 12px;
    }
    .image-container {
      width: 94%;
      margin-top: 10px;
    }
    .post-content-container {
      width: 94%;
      font-size: 19px;
    }
    .likes-comments-container {
      width: 94%;
      padding-top: 10px;
      padding-bottom: 10px;
    }
    .likes-container > img,
    .comments-container > img {
      width: 25px;
    }
    .likes-container > p,
    .comments-container > p {
      font-size: 17px;
      padding-top: 7px;
    }
    .comments-container {
      margin-left: 30px;
    }
    .messages-container {
      width: 0%;
      display: none;
    }
    .all-comments-container {
      width: 100%;
      height: 100%;
      border-radius: 0px;
    }
  }
</style>
