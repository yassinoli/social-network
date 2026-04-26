<script>
  // @ts-nocheck

  import ownerPicture from '$lib/assets/images.jpeg';
  import commentsIcon from '$lib/assets/comments.svg';
  import likes from '$lib/assets/likes.svg';
  import redLikes from '$lib/assets/red-likes.svg';
  import randomImage from '$lib/assets/random-image.jpeg';
  import messages from '$lib/assets/messages.svg';
  import notifications from '$lib/assets/notifications.svg';
  import logoutIcon from '$lib/assets/logout.svg';
  // import comments from '$lib/assets/comments.svg';  // ligne import

  /**
   * @type {string | Blob}
   */
  let privacy;
  let content = '';
  /**
   * @type {string | Blob}
   */
  let imageFile;
  /**
   * @type {any[] | null | undefined}
   */
  let posts = [];
  let showCommentsState = false;
  let comment = '';
  /**
   * @type {string | number}
   */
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

  fetchapi();
  async function fetchapi() {
    content = '';
    imageFile = null;
    comment = '';
    try {
      const res = await fetch('http://localhost:8080/api/posts');
      if (!res.ok) {
        const data = await res.json();
        console.log('error :', data.error);
        return;
      }
      const homeData = await res.json();
      console.log(homeData);

      posts = homeData.posts;
      comments = homeData.comments || {};
      likecount = homeData.reactionStats || {};
      // console.log('here comment', homeData.comments);
      // console.log('here posts', homeData.posts);
    } catch (error) {
      console.error('error:', error);
    }
  }

  async function handlePublish() {
    //   alert(privacy);
    try {
      const formData = new FormData();
      formData.append('privacy', privacy);
      formData.append('description', content);
      if (imageFile) {
        formData.append('choose-file', imageFile);
      }
      const res = await fetch('http://localhost:8080/api/create-post', {
        method: 'POST',
        body: formData,
      });
      if (!res.ok) {
        const data = await res.json();
        showFailMessage(data.error);
        console.log('error:', data.error);
        return;
      }
      const data = await res.json();
      console.log(data, 'here');
      fetchapi();
      showSuccessMessage('Post published successfully');
    } catch (error) {
      console.error('error:', error);
    }
  }

  /**
   * @param {number} id
   */

  function showComments(id) {
    postId = id;
    showCommentsState = true;
  }
  function hideComments() {
    showCommentsState = false;
  }
  async function handelComment() {
    const params = new URLSearchParams();
    params.append('comment', comment);
    // @ts-ignore
    params.append('postId', postId);
    const res = await fetch('http://localhost:8080/api/add-comment', {
      method: 'POST',
      // credentials: 'same-origin',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: params.toString(),
    });

    if (!res.ok) {
      let data = await res.json();
      showFailMessage(data.error);
      console.log('error');
      return;
    }
    fetchapi();
    let data = await res.json();
    console.log(data);
    showSuccessMessage('Comment added successfully');
  }
  /**
   * @param {any} id
   */
  async function handelLikes(id) {
    postId = id;
    const params = new URLSearchParams();
    // @ts-ignore
    params.append('postId', postId);
    const res = await fetch(`http://localhost:8080/api/like-post`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: params.toString(),
    });

    if (!res.ok) {
      let data = await res.json();
      showFailMessage(data.error);
      console.log('error:', data.error);
      return;
    }
    let data = await res.json();
    fetchapi();
    console.log('like data:', data);
  }

  /**
   * @param {string | number} postId
   */
  function isLiked(postId) {
    const postLikes = likecount[postId] || [];
    return postLikes.some((/** @type {{ userid: string; }} */ l) => l.userid === 'fake-user-001');
  }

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

  // success and fail message for publish post
  let successMessageState = false;
  let successMessage = '';
  let failMessageState = false;
  let failMessage = '';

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

  function showFailMessage(message) {
    failMessage = message;
    failMessageState = true;
    setTimeout(() => {
      failMessageState = false;
    }, 3000);
  }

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
</script>

<main>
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
  <nav>
    <div class="website-name">Social Network</div>
    <div class="group-links">
      <a href="./" class="current-link">Home</a>
      <a href="./messages">Messages</a>
      <a href="./groups">Groups</a>
    </div>
    <div class="user-profile-messages-notifications">
      <button on:click={showNotifications} class="notifications">
        <img src={notifications} alt="notifications" />
        <div class="notification-state">
          <div class="notification-state-number">3</div>
        </div>
      </button>
      <a href="./messages" class="messages-notifications">
        <img src={messages} alt="messages notifications" />
        <div class="messages-notifications-state">
          <div class="messages-notifications-state-number">3</div>
        </div>
      </a>
      <div class="header-current-user-picture">
        <img src={ownerPicture} alt="current user" />
      </div>
      <button class="logout-button">
        <img src={logoutIcon} alt="log out button" />
      </button>
    </div>
  </nav>

  <div class="body-container">
    <div class="state-container">
      <div class="suggested-people-container">
        <p class="suggested-people-title">People that you may know</p>
        <div class="suggested-persone-container">
          <div class="suggested-persone-picture">
            <img src={ownerPicture} alt="suggested people" />
          </div>
          <p class="suggested-persone-name">Mostafa Haydar</p>
        </div>
        <div class="suggested-persone-container">
          <div class="suggested-persone-picture">
            <img src={ownerPicture} alt="suggested people" />
          </div>
          <p class="suggested-persone-name">Mostafa Haydar</p>
        </div>
        <div class="suggested-persone-container">
          <div class="suggested-persone-picture">
            <img src={ownerPicture} alt="suggested people" />
          </div>
          <p class="suggested-persone-name">Mostafa Haydar</p>
        </div>
        <div class="suggested-persone-container">
          <div class="suggested-persone-picture">
            <img src={ownerPicture} alt="suggested people" />
          </div>
          <p class="suggested-persone-name">Mostafa Haydar</p>
        </div>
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
        <!-- <p>{privacy}</p> -->
        <textarea name="post-content" id="post-content" class="post-content-textarea" maxlength="1000" bind:value={content} required></textarea>
        <div class="attache-file-publish-button-container">
          <div class="attache-file">
            <label for="choose-file">Image (optionnel)</label>
          </div>
          <input type="file" id="choose-file" class="choose-file" accept="image/jpeg,image/jpg,image/png,image/gif" on:change={(e) => (imageFile = e.currentTarget.files[0])} />

          <button class="publish-button" on:click={handlePublish}>publish</button>
        </div>
      </div>

      {#each posts as post}
        <div class="post-container">
          <div class="post-owner-container">
            <div class="owner-picture">
              <img src={ownerPicture} alt="post-owner-pic" />
            </div>
            <div class="owner-name-post-date">
              <p class="owner-name">{post.user_id}</p>
              <p class="post-date">{formatDate(post.created_at, 'post')}</p>
            </div>
          </div>
          <div class="image-container">
            {#if post.image_path}
              <img src={`http://localhost:8080${post.image_path}`} alt="post" />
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
        <div class="recent-message-contianer">
          <div class="sender-profile">
            <img src={ownerPicture} alt="sender" />
          </div>
          <div class="sender-name-and-message">
            <p>mostafa haydar</p>
            <p>"sender message"</p>
          </div>
        </div>
        <div class="recent-message-contianer">
          <div class="sender-profile">
            <img src={ownerPicture} alt="sender" />
          </div>
          <div class="sender-name-and-message">
            <p>mostafa haydar</p>
            <p>"sender message"</p>
          </div>
        </div>
        <div class="recent-message-contianer">
          <div class="sender-profile">
            <img src={ownerPicture} alt="sender" />
          </div>
          <div class="sender-name-and-message">
            <p>mostafa haydar</p>
            <p>"sender message"</p>
          </div>
        </div>
        <div class="recent-message-contianer">
          <div class="sender-profile">
            <img src={ownerPicture} alt="sender" />
          </div>
          <div class="sender-name-and-message">
            <p>mostafa haydar</p>
            <p>"sender message"</p>
          </div>
        </div>
        <div class="recent-messages-see-all-button">See all Messages</div>
      </div>
    </div>
  </div>

  {#if showCommentsState}
    <div class="comments-body">
      <div class="all-comments-container">
        <button class="close-comments-body" on:click={hideComments}>Close</button>

        {#each comments[postId] || [] as commentaire}
          <div class="comment">
            <img class="avatar" src="https://i.pravatar.cc/50?img=3" alt="User" />
            <div class="comment-body">
              <div class="comment-header">
                <span class="username">{commentaire.author_id}</span>
                <span class="date">{formatDate(commentaire.created_at, 'comment')}</span>
              </div>
              <div class="content">{commentaire.content}</div>
            </div>
          </div>
        {/each}

        <div class="add-comment">
          <textarea placeholder="Write your comment..." maxlength="200" bind:value={comment}></textarea>
          <button on:click={handelComment}>Add Comment</button>
        </div>
      </div>
    </div>
  {/if}

  <footer>All right are reserved</footer>
</main>

<style>
  /* ===== all your existing styles stay exactly as-is ===== */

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
    background-color: #d4edda;
    color: #155724;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
    border-radius: 5px;
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 1000;
  }

  .fail-message {
    background-color: #f8d7da;
    color: #721c24;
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
  .greeting-message {
    font-size: 40px;
    width: 100%;
    color: #181c1d;
    padding-left: 10%;
    margin-top: 40px;
    font-weight: 700;
    height: fit-content;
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
    margin-top: 10px;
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
    width: 100%;
    height: auto;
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
    width: 50px;
  }
  .sender-name-and-message {
    height: 50px;
  }
  .sender-name-and-message > p:first-child {
    font-size: 16px;
    font-weight: 600;
    padding-left: 10px;
    padding-top: 5px;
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

  /* ===== Comments Modal ===== */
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

  /* ===== Responsive (your original breakpoints) ===== */
  @media (max-width: 1300px) {
    .state-container {
      width: 25%;
    }
    .posts-container {
      width: 50%;
    }
    .greeting-message {
      font-size: 35px;
      padding-left: 2%;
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
      width: 0%;
      display: none;
    }
    .posts-container {
      width: 70%;
    }
    .greeting-message {
      font-size: 30px;
      padding-left: 2%;
    }
    .new-post-container,
    .post-container {
      width: 96%;
    }
    .messages-container {
      width: 30%;
    }
    .recent-messages-container {
      width: 100%;
    }
    .all-comments-container {
      width: 80%;
    }
  }
  @media (max-width: 700px) {
    .user-profile-messages-notifications {
      right: 2%;
    }
    .state-container {
      width: 0%;
      display: none;
    }
    .posts-container {
      width: 100%;
    }
    .greeting-message {
      font-size: 30px;
      padding-left: 2%;
      margin-top: 30px;
      font-weight: 600;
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
  @media (max-width: 700px) {
    .group-links {
      display: none;
    }
  }
</style>
