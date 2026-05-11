<script>
  // @ts-nocheck
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import Header from '$lib/components/header.svelte';
  import { error } from '@sveltejs/kit';

  // export let data;
  // let data;
  $: groupId = $page.params.id;
  let group = {};
  let activeTab = 'posts';

  async function load(groupId = $page.params.id) {
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}`, {
        credentials: 'include',
      });

      if (!res.ok) {
        error(res.status, { message: 'Failed to fetch group data' });
      }

      const grp = await res.json();
      if (grp.error) {
        throw new Error(grp.error || 'Error fetching group');
      }
      group = grp;
    } catch (err) {
      throw err;
    }
  }

  onMount(() => {
    load();
  });

  /**
   * @type {any[] | null | undefined}
   */
  let posts = [];
  /**
   * @type {any[] | null | undefined}
   */
  let events = [];
  /**
   * @type {any[] | null | undefined}
   */
  let users = [];
  let loadingPosts = false;
  let loadingEvents = false;
  let loadingUsers = false;
  let loadingJoinRequests = false;
  let loadingInviteCandidates = false;
  let posting = false;
  let creatingEvent = false;
  let processingBulkRequests = false;
  let eventResponding = {};
  let processingJoinRequest = {};
  let invitingUsers = {};
  let showEventModal = false;
  let postTitle = '';
  let postText = '';
  let postImage = '';
  let postImageName = '';
  /**
   * @type {any[] | null | undefined}
   */
  let joinRequests = [];
  /**
   * @type {any[] | null | undefined}
   */
  let inviteCandidates = [];
  let inviteSearch = '';
  let openComments = {};
  let commentInputs = {};
  let submittingComment = {};
  let reactingPosts = {};
  let reactingComments = {};
  let eventTitle = '';
  let eventDescription = '';
  let eventDate = '';

  const reactionOptions = [
    { type: 'like', label: '☝️', counter: group.userReaction === 'like' ? (group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'like')?.count || 0) + 1 : group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'like')?.count || 0 },
    { type: 'love', label: '😍', counter: group.userReaction === 'love' ? (group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'love')?.count || 0) + 1 : group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'love')?.count || 0 },
    { type: 'haha', label: '😂', counter: group.userReaction === 'haha' ? (group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'haha')?.count || 0) + 1 : group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'haha')?.count || 0 },
    { type: 'wow', label: '😲', counter: group.userReaction === 'wow' ? (group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'wow')?.count || 0) + 1 : group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'wow')?.count || 0 },
    { type: 'sad', label: '😢', counter: group.userReaction === 'sad' ? (group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'sad')?.count || 0) + 1 : group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'sad')?.count || 0 },
    { type: 'angry', label: '😠', counter: group.userReaction === 'angry' ? (group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'angry')?.count || 0) + 1 : group.reactions?.find((/** @type {{ type: string; }} */ r) => r.type === 'angry')?.count || 0 },
  ];

  $: joinButtonLabel = group.isMember ? 'Joined' : group.requesting ? 'Decline Join Request' : 'Request Join';
  $: isAdmin = group.userRole === 'Admin';
  $: memberLabel = `${group.members || 0} ${(group.members || 0) === 1 ? 'member' : 'members'}`;
  $: visibleMembers = users?.slice(0, 5);
  $: visibleEvents = events?.slice(0, 3);
  $: recentActivity = posts
    ?.flatMap((post) => {
      const items = [
        {
          id: `post-${post.id}`,
          username: post.username,
          content: post.content || post.title || 'Shared a new post.',
          createdAt: post.createdAt,
          postId: post.id,
        },
      ];

      for (const comment of post.comments || []) {
        items.push({
          id: `comment-${comment.id}`,
          username: comment.username,
          content: comment.content,
          createdAt: comment.createdAt,
          postId: post.id,
        });
      }

      return items;
    })
    .sort((left, right) => toTimestamp(right.createdAt) - toTimestamp(left.createdAt))
    .slice(0, 4);

  function withUserHeader(headers = {}) {
    return headers;
  }

  /**
   * @param {any} value
   */
  function toTimestamp(value) {
    if (!value) return 0;
    const parsed = new Date(String(value).trim());
    return Number.isNaN(parsed.getTime()) ? 0 : parsed.getTime();
  }

  /**
   * @param {any} value
   */
  function formatDateTime(value) {
    if (!value) return '';
    const raw = String(value).trim();
    const directMatch = raw.match(/^(\d{4}-\d{2}-\d{2})[ T](\d{2}):(\d{2})/);
    if (directMatch) {
      return `${directMatch[1]} ${directMatch[2]}:${directMatch[3]}`;
    }

    const parsed = new Date(raw);
    if (Number.isNaN(parsed.getTime())) {
      return raw;
    }

    const y = parsed.getFullYear();
    const m = String(parsed.getMonth() + 1).padStart(2, '0');
    const d = String(parsed.getDate()).padStart(2, '0');
    const h = String(parsed.getHours()).padStart(2, '0');
    const min = String(parsed.getMinutes()).padStart(2, '0');
    return `${y}-${m}-${d} ${h}:${min}`;
  }

  /**
   * @param {any} value
   */
  function formatRelativeTime(value) {
    const timestamp = toTimestamp(value);
    if (!timestamp) return formatDateTime(value);

    const now = Date.now();
    const diffMs = now - timestamp;
    const future = diffMs < 0;
    const diffSeconds = Math.abs(Math.round(diffMs / 1000));

    if (diffSeconds < 60) return future ? 'in a moment' : 'just now';

    const intervals = [
      { seconds: 60 * 60 * 24 * 365, label: 'year' },
      { seconds: 60 * 60 * 24 * 30, label: 'month' },
      { seconds: 60 * 60 * 24, label: 'day' },
      { seconds: 60 * 60, label: 'hour' },
      { seconds: 60, label: 'minute' },
    ];

    for (const interval of intervals) {
      const count = Math.floor(diffSeconds / interval.seconds);
      if (count >= 1) {
        const suffix = count === 1 ? '' : 's';
        return future ? `in ${count} ${interval.label}${suffix}` : `${count} ${interval.label}${suffix} ago`;
      }
    }

    return formatDateTime(value);
  }

  function initialsFor(name = '') {
    const parts = String(name).trim().split(/\s+/).filter(Boolean).slice(0, 2);

    if (!parts.length) return 'G';
    return parts.map((part) => part[0].toUpperCase()).join('');
  }

  /**
   * @param {any} value
   * @param {number} maxLength
   */
  function truncateText(value, maxLength = 90) {
    const text = String(value || '').trim();
    if (!text) return '';
    return text.length <= maxLength ? text : `${text.slice(0, maxLength - 1).trimEnd()}...`;
  }

  async function refreshGroup() {
    const res = await fetch(`http://localhost:8080/api/group/${groupId}`, {
      headers: withUserHeader(),

      credentials: 'include',
    });
    if (!res.ok) {
      throw new Error('Failed to refresh group');
    }

    group = await res.json();
  }

  async function fetchPosts() {
    loadingPosts = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/posts`, {
        headers: withUserHeader(),
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }
      // there is a chance that the posts are empty
      if (res.headers.get('Content-Length') === '0') {
        posts = [];
      } else {
        posts = await res.json();
      }
    } catch (error) {
      console.error(error);
      posts = [];
    } finally {
      loadingPosts = false;
    }
  }

  async function fetchEvents() {
    loadingEvents = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/events`, {
        headers: withUserHeader(),
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }

      events = await res.json();
    } catch (error) {
      console.error(error);
      events = [];
    } finally {
      loadingEvents = false;
    }
  }

  async function fetchUsers() {
    loadingUsers = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/GroupUsers`, {
        headers: withUserHeader(),
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }
      // there is a chance that the posts are empty
      if (res.headers.get('Content-Length') === '0') {
        users = [];
      } else {
        users = await res.json();
      }
    } catch (error) {
      console.error(error);
      users = [];
    } finally {
      loadingUsers = false;
    }
  }

  async function fetchJoinRequests() {
    if (!isAdmin) return;

    loadingJoinRequests = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/join-requests`, {
        headers: withUserHeader(),
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }

      joinRequests = await res.json();
    } catch (error) {
      console.error(error);
      joinRequests = [];
    } finally {
      loadingJoinRequests = false;
    }
  }

  async function searchInviteCandidates() {
    if (!group.isMember) return;

    const query = inviteSearch.trim();
    if (query.length < 2) {
      inviteCandidates = [];
      return;
    }

    loadingInviteCandidates = true;
    try {
      const url = new URL(`http://localhost:8080/api/group/${groupId}/invite-candidates`);
      url.searchParams.set('q', query);
      const res = await fetch(url.toString(), {
        headers: withUserHeader(),
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }

      inviteCandidates = await res.json();
    } catch (error) {
      console.error(error);
      inviteCandidates = [];
    } finally {
      loadingInviteCandidates = false;
    }
  }

  /**
   * @param {any} userId
   */
  async function inviteUser(userId) {
    invitingUsers = { ...invitingUsers, [userId]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/invite`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          inviteeId: userId,
        }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      inviteCandidates = inviteCandidates?.filter((candidate) => candidate.userId !== userId);
    } catch (error) {
      console.error(error);
      alert('Could not send invitation.');
    } finally {
      invitingUsers = { ...invitingUsers, [userId]: false };
    }
  }

  /**
   * @param {any} userId
   * @param {string} decision
   */
  async function decideJoinRequest(userId, decision) {
    processingJoinRequest = { ...processingJoinRequest, [userId]: true };
    const endpoint = decision === 'accept' ? 'accept' : 'decline';
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/join-requests/${endpoint}`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ userId }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      joinRequests = joinRequests?.filter((item) => item.userId !== userId);
      if (decision === 'accept') {
        await Promise.all([refreshGroup(), fetchUsers()]);
      }
    } catch (error) {
      console.error(error);
      alert('Could not update join request.');
    } finally {
      processingJoinRequest = { ...processingJoinRequest, [userId]: false };
    }
  }

  /**
   * @param {string | number} postId
   */
  function toggleComments(postId) {
    openComments = {
      ...openComments,
      [postId]: !openComments[postId],
    };
  }

  /** Aligned with backend helpers.ValidateOptionalDataURL and home/+page.svelte. */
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
   * @param {any[] | null | undefined} items
   */
  function formatReactionSummary(items = []) {
    if (!items?.length) return 'No reactions yet';
    return items.map((item) => `${item.type} ${item.count}`).join(' | ');
  }

  async function toggleJoinGroup() {
    if (group.isMember) return;

    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/join-request`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          join: !group.requesting,
        }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      await refreshGroup();
    } catch (error) {
      console.error(error);
      alert('Could not update the group membership request.');
    }
  }

  async function createPost() {
    if (!group.isMember) {
      alert('You must be an approved member to post.');
      return;
    }
    if (!postTitle.trim() && !postText.trim() && !postImage) return;

    posting = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/create-post`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          title: postTitle.trim(),
          content: postText.trim(),
          image: postImage,
        }),
        credentials: 'include',
      });

      if (!res.ok) {
        let message = '';
        try {
          const errJson = await res.json();
          message = typeof errJson?.error === 'string' ? errJson.error : '';
        } catch {
          message = await res.text().catch(() => '');
        }
        throw new Error(message || 'Could not create the post.');
      }

      const newPost = await res.json();
      posts = [newPost, ...posts];
      postTitle = '';
      postText = '';
      postImage = '';
      postImageName = '';
      const fileInput = document.getElementById('group-post-image');
      if (fileInput instanceof HTMLInputElement) fileInput.value = '';
    } catch (error) {
      console.error(error);
      alert(error?.message ?? 'Could not create the post.');
    } finally {
      posting = false;
    }
  }

  /**
   * @param {Event & { currentTarget: HTMLInputElement }} event
   */
  function onSelectPostImage(event) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    if (!file) {
      postImage = '';
      postImageName = '';
      return;
    }

    if (!isAllowedPostImageFile(file)) {
      alert('Please select a JPEG, PNG, GIF, or WebP image.');
      input.value = '';
      postImage = '';
      postImageName = '';
      return;
    }
    if (file.size > MAX_POST_IMAGE_BYTES) {
      alert('Image must be smaller than 2 MB.');
      input.value = '';
      postImage = '';
      postImageName = '';
      return;
    }

    const reader = new FileReader();
    reader.onload = () => {
      postImage = typeof reader.result === 'string' ? reader.result : '';
      postImageName = file.name;
    };
    reader.onerror = () => {
      alert('Could not read selected image.');
      input.value = '';
      postImage = '';
      postImageName = '';
    };
    reader.readAsDataURL(file);
  }

  function clearPostImage() {
    postImage = '';
    postImageName = '';
    const el = document.getElementById('group-post-image');
    if (el instanceof HTMLInputElement) {
      el.value = '';
    }
  }

  /**
   * @param {string} decision
   */
  async function decideAllJoinRequests(decision) {
    if (!joinRequests?.length) return;

    processingBulkRequests = true;
    const endpoint = decision === 'accept' ? 'accept' : 'decline';
    const requestsSnapshot = [...joinRequests];
    try {
      await Promise.all(
        requestsSnapshot.map(async (request) => {
          const res = await fetch(`http://localhost:8080/api/group/${groupId}/join-requests/${endpoint}`, {
            method: 'POST',
            headers: {
              ...withUserHeader(),
              'Content-Type': 'application/json',
            },
            body: JSON.stringify({ userId: request.userId }),
            credentials: 'include',
          });
          if (!res.ok) {
            throw new Error(await res.text());
          }
        })
      );

      joinRequests = [];
      if (decision === 'accept') {
        await Promise.all([refreshGroup(), fetchUsers()]);
      }
    } catch (error) {
      console.error(error);
      alert('Could not process all join requests.');
      await fetchJoinRequests();
    } finally {
      processingBulkRequests = false;
    }
  }

  /**
   * @param {any} postId
   * @param {string} reaction
   */
  async function reactToPost(postId, reaction) {
    if (!group.isMember) {
      alert('You must be an approved member to react.');
      return;
    }

    reactingPosts = { ...reactingPosts, [postId]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/post/${postId}/reaction`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ reaction }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      const updatedPost = await res.json();
      posts = posts?.map((post) => (post.id === postId ? updatedPost : post));
    } catch (error) {
      console.error(error);
      alert('Could not update the reaction.');
    } finally {
      reactingPosts = { ...reactingPosts, [postId]: false };
    }
  }

  /**
   * @param {string | number} postId
   */
  async function submitComment(postId) {
    if (!group.isMember) {
      alert('You must be an approved member to comment.');
      return;
    }

    const content = commentInputs[postId]?.trim();
    if (!content) return;

    submittingComment = { ...submittingComment, [postId]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/post/${postId}/comments`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ content }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      const newComment = await res.json();
      posts = posts?.map((post) =>
        post.id === postId
          ? {
              ...post,
              comments: [...(post.comments || []), newComment],
              commentsCount: (post.commentsCount || 0) + 1,
            }
          : post
      );
      commentInputs = { ...commentInputs, [postId]: '' };
      openComments = { ...openComments, [postId]: true };
    } catch (error) {
      console.error(error);
      alert('Could not add the comment.');
    } finally {
      submittingComment = { ...submittingComment, [postId]: false };
    }
  }

  /**
   * @param {string | number} postId
   * @param {string | number} commentId
   * @param {string} reaction
   */
  async function reactToComment(postId, commentId, reaction) {
    if (!group.isMember) {
      alert('You must be an approved member to react.');
      return;
    }

    reactingComments = { ...reactingComments, [commentId]: true };
    try {
      const res = await fetch(`http://localhost:8080/api/group/comment/${commentId}/reaction`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ reaction }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      const updatedComment = await res.json();
      posts = posts?.map((post) =>
        post.id === postId
          ? {
              ...post,
              comments: (post.comments || []).map((/** @type {{ id: string | number; }} */ comment) => (comment.id === commentId ? updatedComment : comment)),
            }
          : post
      );
    } catch (error) {
      console.error(error);
      alert('Could not update the comment reaction.');
    } finally {
      reactingComments = { ...reactingComments, [commentId]: false };
    }
  }

  async function createEvent() {
    if (!group.isMember) {
      alert('You must be an approved member to create events.');
      return;
    }
    if (!eventTitle.trim() || !eventDate.trim()) return;

    creatingEvent = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}/create-event`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          title: eventTitle.trim(),
          description: eventDescription.trim(),
          date: eventDate,
        }),
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      const created = await res.json();
      events = [created, ...events];
      showEventModal = false;
      eventTitle = '';
      eventDescription = '';
      eventDate = '';
      activeTab = 'events';
    } catch (error) {
      console.error(error);
      alert('Could not create the event.');
    } finally {
      creatingEvent = false;
    }
  }

  /**
   * @param {any} eventId
   * @param {string} responseType
   */
  async function respondToEvent(eventId, responseType) {
    if (!group.isMember) {
      alert('You must be an approved member to respond to events.');
      return;
    }

    eventResponding = { ...eventResponding, [eventId]: true };
    const endpoint = responseType === 'going' ? 'going' : 'not-going';
    try {
      const res = await fetch(`http://localhost:8080/api/event/${eventId}/${endpoint}`, {
        method: 'POST',
        headers: {
          ...withUserHeader(),
          'Content-Type': 'application/json',
        },
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }

      const updatedEvent = await res.json();
      events = events?.map((event) => (event.id === eventId ? updatedEvent : event));
    } catch (error) {
      console.error(error);
      alert('Could not update event response.');
    } finally {
      eventResponding = { ...eventResponding, [eventId]: false };
    }
  }

  /**
   * @param {string} tab
   */
  function setActiveTab(tab) {
    activeTab = tab;
  }

  onMount(async () => {
    await Promise.all([fetchPosts(), fetchEvents(), fetchUsers(), fetchJoinRequests()]);
  });
</script>

<main>
  <Header />
  <div class="group-page">
    <header class="hero-card">
      <div class="hero-copy">
        <h1>{group.name}</h1>
        <p>{group.description || 'No description yet.'}</p>

        <div class="hero-meta">
          <span class="meta-text">{memberLabel}</span>
          <span class="meta-pill">{group.type || 'public'}</span>
          {#if group.userRole}
            <span class="meta-pill">{group.userRole}</span>
          {/if}
        </div>

        {#if group.requesting && !group.isMember}
          <p class="status-note">Waiting for admin approval.</p>
        {/if}
      </div>

      <div class="hero-actions">
        {#if group.isMember}
          <a href={`/group/${groupId}/message`} class="button button-ghost"> Group Messages </a>
          <button type="button" class="button button-ghost" onclick={() => setActiveTab('users')}> Members </button>
          <button type="button" class="button button-primary" onclick={() => (showEventModal = true)}> Create Event </button>
        {:else}
          <button type="button" class="button button-primary" onclick={toggleJoinGroup}>
            {joinButtonLabel}
          </button>
        {/if}
      </div>
    </header>

    {#if showEventModal}
      <button type="button" class="modal-backdrop" aria-label="Close event modal" onclick={() => (showEventModal = false)}></button>

      <section class="modal-card">
        <div class="modal-head">
          <div>
            <h2>Create Event</h2>
            <p>Plan something for the group.</p>
          </div>
          <button type="button" class="close-button" onclick={() => (showEventModal = false)}>X</button>
        </div>

        <div class="modal-grid">
          <input placeholder="Event title" bind:value={eventTitle} />
          <textarea placeholder="Description" bind:value={eventDescription}></textarea>
          <input type="datetime-local" bind:value={eventDate} />
        </div>

        <div class="modal-actions">
          <button type="button" class="button button-ghost" onclick={() => (showEventModal = false)}> Cancel </button>
          <button type="button" class="button button-primary" onclick={createEvent} disabled={creatingEvent}>
            {creatingEvent ? 'Creating...' : 'Create'}
          </button>
        </div>
      </section>
    {/if}

    <nav class="tab-bar">
      <button type="button" class:active={activeTab === 'posts'} onclick={() => setActiveTab('posts')}> Posts </button>
      <button type="button" class:active={activeTab === 'events'} onclick={() => setActiveTab('events')}> Events </button>
      <button type="button" class:active={activeTab === 'users'} onclick={() => setActiveTab('users')}> Members </button>
    </nav>

    {#if activeTab === 'posts'}
      <div class="content-grid">
        <section class="main-column">
          {#if group.isMember}
            <div class="composer-card">
              <textarea class="composer-textarea" placeholder="Share something with the group..." bind:value={postText}></textarea>
              <input class="composer-title" placeholder="Optional title" bind:value={postTitle} />

              <div class="composer-actions">
                <div class="composer-tools">
                  <label class="button button-ghost button-inline" for="group-post-image">Add image</label>
                  <input id="group-post-image" type="file" accept="image/jpeg,image/jpg,image/png,image/gif,image/webp" onchange={onSelectPostImage} />
                  {#if postImageName}
                    <span class="file-chip">{truncateText(postImageName, 28)}</span>
                  {/if}
                </div>
                <button type="button" class="button button-primary" onclick={createPost} disabled={posting}>
                  {posting ? 'Posting...' : 'Post'}
                </button>
              </div>

              {#if postImage}
                <div class="image-preview">
                  <img src={postImage} alt="Selected post" />
                  <div class="image-preview-meta">
                    <p>{postImageName || 'Selected image'}</p>
                    <button type="button" class="button button-ghost" onclick={clearPostImage}> Remove </button>
                  </div>
                </div>
              {/if}
            </div>
          {:else}
            <div class="empty-card">
              <h3>Read-only access</h3>
              <p>You can view posts now, and you can post once your membership request is approved.</p>
            </div>
          {/if}

          <div class="feed-stack">
            {#if loadingPosts}
              <div class="empty-card">
                <p>Loading posts...</p>
              </div>
            {:else if posts?.length === 0}
              <div class="empty-card">
                <p>No posts yet.</p>
              </div>
            {:else}
              {#each posts as post (post.id)}
                <article class="feed-card">
                  <div class="feed-head">
                    <div class="identity-block">
                      <div class="avatar-fallback">{initialsFor(post.username)}</div>
                      <div class="identity-copy">
                        <strong>{post.username || 'Member'}</strong>
                        <span>{formatRelativeTime(post.createdAt)}</span>
                      </div>
                    </div>

                    <button type="button" class="icon-button" aria-label="More actions">...</button>
                  </div>

                  {#if post.title}
                    <h3 class="post-title">{post.title}</h3>
                  {/if}

                  {#if post.content}
                    <p class="post-copy">{post.content}</p>
                  {/if}

                  {#if post.image}
                    <img class="post-media" src={post.image} alt="Post attachment" />
                  {/if}

                  <div class="reaction-row">
                    {#each reactionOptions as option}
                      <button type="button" class="pill-button" class:active-pill={post.userReaction === option.type} disabled={reactingPosts[post.id] || !group.isMember} onclick={() => reactToPost(post.id, option.type)}>
                        {option.label}
                        {option.counter > 0 ? ` ${option.counter}` : ''}
                      </button>
                    {/each}
                  </div>

                  <div class="feed-footer">
                    <button type="button" class="text-button" onclick={() => toggleComments(post.id)}>
                      Comments {post.commentsCount || 0}
                    </button>
                    <span class="subtle-text">{formatReactionSummary(post.reactions)}</span>
                  </div>

                  {#if openComments[post.id]}
                    <div class="comments-panel">
                      {#if group.isMember}
                        <div class="comment-form">
                          <input
                            type="text"
                            placeholder="Write a comment..."
                            value={commentInputs[post.id] || ''}
                            oninput={(event) =>
                              (commentInputs = {
                                ...commentInputs,
                                [post.id]: event.currentTarget.value,
                              })}
                          />
                          <button type="button" class="button button-primary" disabled={submittingComment[post.id]} onclick={() => submitComment(post.id)}>
                            {submittingComment[post.id] ? 'Sending...' : 'Comment'}
                          </button>
                        </div>
                      {/if}

                      <div class="comment-stack">
                        {#if !post.comments?.length}
                          <p class="subtle-text">No comments yet.</p>
                        {:else}
                          {#each post.comments as comment (comment.id)}
                            <div class="comment-card">
                              <div class="comment-head">
                                <div class="identity-block">
                                  <div class="avatar-fallback small-avatar">
                                    {initialsFor(comment.username)}
                                  </div>
                                  <div class="identity-copy">
                                    <strong>{comment.username}</strong>
                                    <span>{formatRelativeTime(comment.createdAt)}</span>
                                  </div>
                                </div>
                              </div>

                              <p class="comment-copy">{comment.content}</p>

                              <div class="reaction-row compact-row">
                                {#each reactionOptions as option}
                                  <button type="button" class="pill-button" class:active-pill={comment.userReaction === option.type} disabled={reactingComments[comment.id] || !group.isMember} onclick={() => reactToComment(post.id, comment.id, option.type)}>
                                    {option.label}
                                  </button>
                                {/each}
                              </div>

                              <span class="subtle-text">{formatReactionSummary(comment.reactions)}</span>
                            </div>
                          {/each}
                        {/if}
                      </div>
                    </div>
                  {/if}
                </article>
              {/each}
            {/if}
          </div>
        </section>

        <aside class="sidebar-column">
          <section class="side-card">
            <div class="side-head">
              <h2>Recent Activity</h2>
            </div>

            {#if recentActivity?.length === 0}
              <p class="subtle-text">New posts and comments will appear here.</p>
            {:else}
              <div class="activity-list">
                {#each recentActivity as item (item.id)}
                  <div class="activity-row">
                    <div class="avatar-fallback small-avatar">{initialsFor(item.username)}</div>
                    <div class="activity-bubble">
                      <strong>{item.username || 'Member'}</strong>
                      <p>{truncateText(item.content, 84)}</p>
                    </div>
                    <span class="activity-time">{formatRelativeTime(item.createdAt)}</span>
                  </div>
                {/each}
              </div>
            {/if}
          </section>

          {#if group.isMember}
            <section class="side-card">
              <div class="side-head">
                <h2>Invite Members</h2>
                <button type="button" class="text-button" onclick={() => setActiveTab('users')}> View all </button>
              </div>

              <input type="text" placeholder="Search members by name..." bind:value={inviteSearch} oninput={searchInviteCandidates} />

              {#if inviteSearch.trim().length < 2}
                <p class="subtle-text">Type at least 2 letters to search people you can invite.</p>
              {:else if loadingInviteCandidates}
                <p class="subtle-text">Searching users...</p>
              {:else if inviteCandidates?.length === 0}
                <p class="subtle-text">No matching users found.</p>
              {:else}
                <div class="mini-list">
                  {#each inviteCandidates as candidate (candidate.userId)}
                    <div class="mini-item">
                      <div class="identity-block">
                        {#if candidate.avatar}
                          <img class="avatar-image small-avatar" src={candidate.avatar} alt={candidate.first_name || 'Member'} />
                        {:else}
                          <div class="avatar-fallback small-avatar">
                            {initialsFor(candidate.first_name)}
                          </div>
                        {/if}

                        <div class="identity-copy">
                          <strong>{candidate.first_name || `User ${candidate.userId}`}</strong>
                        </div>
                      </div>

                      <button type="button" class="button button-primary button-inline" disabled={invitingUsers[candidate.userId]} onclick={() => inviteUser(candidate.userId)}>
                        {invitingUsers[candidate.userId] ? 'Inviting...' : 'Invite'}
                      </button>
                    </div>
                  {/each}
                </div>
              {/if}
            </section>
          {/if}

          {#if isAdmin}
            <section class="side-card">
              <div class="side-head">
                <h2>Join Requests</h2>
              </div>

              {#if joinRequests?.length > 0}
                <div class="bulk-actions">
                  <button type="button" class="button button-primary button-inline" disabled={processingBulkRequests} onclick={() => decideAllJoinRequests('accept')}> Accept All </button>
                  <button type="button" class="button button-ghost button-inline danger-button" disabled={processingBulkRequests} onclick={() => decideAllJoinRequests('decline')}> Decline All </button>
                </div>
              {/if}

              {#if loadingJoinRequests}
                <p class="subtle-text">Loading requests...</p>
              {:else if joinRequests?.length === 0}
                <p class="subtle-text">No pending join requests.</p>
              {:else}
                <div class="mini-list">
                  {#each joinRequests as request (request.userId)}
                    <div class="request-card">
                      <div class="identity-block">
                        {#if request.avatar}
                          <img class="avatar-image small-avatar" src={request.avatar} alt={request.first_name || 'Member'} />
                        {:else}
                          <div class="avatar-fallback small-avatar">{initialsFor(request.first_name)}</div>
                        {/if}

                        <div class="identity-copy">
                          <strong>{request.first_name || `User ${request.userId}`}</strong>
                          <span>{formatRelativeTime(request.requestedAt)}</span>
                        </div>
                      </div>

                      <div class="request-actions">
                        <button type="button" class="button button-primary button-inline" disabled={processingJoinRequest[request.userId]} onclick={() => decideJoinRequest(request.userId, 'accept')}> Accept </button>
                        <button type="button" class="button button-ghost button-inline danger-button" disabled={processingJoinRequest[request.userId]} onclick={() => decideJoinRequest(request.userId, 'decline')}> Decline </button>
                      </div>
                    </div>
                  {/each}
                </div>
              {/if}
            </section>
          {:else}
            <section class="side-card">
              <div class="side-head">
                <h2>Upcoming Events</h2>
                <button type="button" class="text-button" onclick={() => setActiveTab('events')}> See all </button>
              </div>

              {#if loadingEvents}
                <p class="subtle-text">Loading events...</p>
              {:else if visibleEvents?.length === 0}
                <p class="subtle-text">No upcoming events yet.</p>
              {:else}
                <div class="mini-list">
                  {#each visibleEvents as event (event.id)}
                    <div class="mini-card">
                      <strong>{event.title}</strong>
                      <p>{truncateText(event.description || 'No description yet.', 90)}</p>
                      <span>{formatDateTime(event.date)}</span>
                    </div>
                  {/each}
                </div>
              {/if}
            </section>
          {/if}
        </aside>
      </div>
    {:else if activeTab === 'events'}
      <section class="panel-shell">
        <div class="panel-head">
          <div>
            <h2>Events</h2>
            <p>See what the group is planning next.</p>
          </div>
          {#if group.isMember}
            <button type="button" class="button button-primary" onclick={() => (showEventModal = true)}> Create Event </button>
          {/if}
        </div>

        {#if !group.isMember}
          <div class="empty-card compact-card">
            <p>You can view events, but only approved members can respond going or not going.</p>
          </div>
        {/if}

        <div class="event-grid">
          {#if loadingEvents}
            <div class="empty-card">
              <p>Loading events...</p>
            </div>
          {:else if events?.length === 0}
            <div class="empty-card">
              <p>No events yet.</p>
            </div>
          {:else}
            {#each events as event (event.id)}
              <article class="event-card">
                <div class="event-head">
                  <h3>{event.title}</h3>
                  <span>{formatRelativeTime(event.date)}</span>
                </div>
                <p>{event.description || 'No description yet.'}</p>
                <div class="event-meta">
                  <span>{formatDateTime(event.date)}</span>
                  <span>{event.goingCount} going</span>
                </div>
                <div class="event-actions">
                  <button type="button" class="pill-button" class:active-pill={event.currentResponse === 'going'} disabled={eventResponding[event.id] || !group.isMember} onclick={() => respondToEvent(event.id, 'going')}> Going </button>
                  <button type="button" class="pill-button" class:active-pill={event.currentResponse === 'not_going'} disabled={eventResponding[event.id] || !group.isMember} onclick={() => respondToEvent(event.id, 'not_going')}> Not Going </button>
                  <a class="text-link" href={`/event/${event.id}`}>Details</a>
                </div>
              </article>
            {/each}
          {/if}
        </div>
      </section>
    {:else if activeTab === 'users'}
      <section class="panel-shell">
        <div class="panel-head">
          <div>
            <h2>Members</h2>
            <p>Everyone currently in this community.</p>
          </div>
          <div class="member-count">{memberLabel}</div>
        </div>

        <div class="member-grid">
          {#if loadingUsers}
            <div class="empty-card">
              <p>Loading members...</p>
            </div>
          {:else if users?.length === 0}
            <div class="empty-card">
              <p>No members found.</p>
            </div>
          {:else}
            {#each users as user (user.id)}
              <div class="member-card">
                <div class="identity-block">
                  {#if user.avatar}
                    <img class="avatar-image" src={'http://localhost:8080/' + user.avatar} alt={user.first_name || 'Member'} />
                  {:else}
                    <div class="avatar-fallback">{initialsFor(user.first_name)}</div>
                  {/if}
                  <div class="identity-copy">
                    <strong>{user.first_name}</strong>
                    <span>{user.type}</span>
                  </div>
                </div>

                <a class="text-link" href={`/profile/${user.id}`}>Profile</a>
              </div>
            {/each}
          {/if}
        </div>

        {#if group.isMember && visibleMembers.length > 0}
          <section class="helper-card">
            <h3>Quick Invite Access</h3>
            <p>Use the post view sidebar to search and invite more people to this group.</p>
          </section>
        {/if}
      </section>
    {/if}
  </div>
</main>

<style>
  :global(body) {
    margin: 0;
    background: #f8f8fb;
    color: #121525;
    font-family:
      'Segoe UI',
      -apple-system,
      BlinkMacSystemFont,
      'Helvetica Neue',
      sans-serif;
  }

  .group-page {
    max-width: 1500px;
    margin: 0 auto;
    padding: 28px;
  }

  .hero-card,
  .composer-card,
  .feed-card,
  .side-card,
  .panel-shell,
  .event-card,
  .member-card,
  .empty-card,
  .helper-card,
  .modal-card {
    background: #ffffff;
    border: 1px solid #dedfea;
    border-radius: 20px;
    box-shadow: 0 10px 28px rgba(15, 23, 42, 0.04);
  }

  .hero-card {
    padding: 26px 28px;
    display: flex;
    justify-content: space-between;
    gap: 24px;
    align-items: flex-start;
  }

  .hero-copy h1 {
    margin: 0;
    font-size: clamp(2rem, 3vw, 3.2rem);
    line-height: 1.05;
    font-weight: 800;
    letter-spacing: -0.04em;
  }

  .hero-copy p {
    margin: 12px 0 0;
    font-size: 1.2rem;
    color: #5e647a;
    max-width: 760px;
  }

  .hero-meta {
    margin-top: 22px;
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
  }

  .meta-text {
    font-size: 1.02rem;
    color: #5a6078;
  }

  .meta-pill {
    padding: 8px 12px;
    border-radius: 999px;
    background: #f1f2f8;
    color: #2f3547;
    font-size: 0.92rem;
    text-transform: capitalize;
  }

  .status-note {
    margin: 14px 0 0;
    font-size: 0.95rem;
    color: #6f768d;
  }

  .hero-actions {
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .button,
  .text-link {
    font: inherit;
    text-decoration: none;
  }

  .button {
    border-radius: 12px;
    padding: 12px 18px;
    border: 1px solid transparent;
    cursor: pointer;
    font-weight: 700;
    transition:
      background 0.2s ease,
      color 0.2s ease,
      border-color 0.2s ease,
      transform 0.2s ease;
  }

  .button:hover,
  .pill-button:hover,
  .tab-bar button:hover,
  .text-button:hover,
  .icon-button:hover,
  .text-link:hover {
    transform: translateY(-1px);
  }

  .button-primary {
    background: #0f1022;
    color: #ffffff;
  }

  .button-ghost {
    background: #ffffff;
    color: #15172b;
    border-color: #d8dbea;
  }

  .button-inline {
    padding: 10px 14px;
    font-size: 0.94rem;
  }

  .danger-button {
    color: #8d2f34;
    border-color: #ead0d3;
  }

  .tab-bar {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 24px 0;
    padding: 6px;
    background: #ececf4;
    border-radius: 16px;
  }

  .tab-bar button {
    border: none;
    background: transparent;
    color: #23273a;
    border-radius: 12px;
    padding: 10px 14px;
    font: inherit;
    font-weight: 700;
    cursor: pointer;
    transition:
      background 0.2s ease,
      color 0.2s ease,
      transform 0.2s ease;
  }

  .tab-bar button.active {
    background: #ffffff;
    box-shadow: 0 2px 6px rgba(15, 23, 42, 0.08);
  }

  .content-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.95fr) minmax(320px, 0.95fr);
    gap: 24px;
    align-items: start;
  }

  .main-column,
  .sidebar-column,
  .feed-stack,
  .activity-list,
  .mini-list,
  .comment-stack {
    display: grid;
    gap: 18px;
  }

  .composer-card {
    padding: 18px;
  }

  .composer-textarea,
  .composer-title,
  input,
  textarea {
    width: 100%;
    border: 1px solid #e2e4ef;
    background: #f4f5f9;
    border-radius: 12px;
    padding: 14px 16px;
    font: inherit;
    color: #1c2135;
    box-sizing: border-box;
    outline: none;
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease,
      background 0.2s ease;
  }

  input:focus,
  textarea:focus {
    border-color: #bbc1da;
    box-shadow: 0 0 0 4px rgba(38, 59, 145, 0.08);
    background: #ffffff;
  }

  .composer-textarea {
    min-height: 92px;
    resize: vertical;
    margin-bottom: 12px;
  }

  .composer-title {
    margin-bottom: 14px;
  }

  input[type='file'] {
    display: none;
  }

  .composer-actions,
  .image-preview-meta,
  .feed-head,
  .feed-footer,
  .event-head,
  .event-meta,
  .event-actions,
  .member-card,
  .panel-head,
  .modal-head,
  .modal-actions,
  .request-actions,
  .bulk-actions,
  .side-head {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    align-items: center;
    flex-wrap: wrap;
  }

  .composer-tools {
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
    align-items: center;
  }

  .file-chip {
    display: inline-flex;
    align-items: center;
    padding: 9px 12px;
    border-radius: 999px;
    background: #eff1f7;
    color: #50566d;
    font-size: 0.92rem;
  }

  .image-preview {
    margin-top: 16px;
    display: grid;
    gap: 12px;
  }

  .image-preview img,
  .post-media {
    width: 100%;
    border-radius: 16px;
    object-fit: cover;
  }

  .image-preview img {
    max-height: 280px;
  }

  .post-media {
    margin-top: 18px;
    max-height: 520px;
    background: #e7ebf5;
  }

  .feed-card,
  .side-card,
  .event-card,
  .member-card,
  .empty-card,
  .helper-card {
    padding: 22px;
  }

  .feed-head {
    margin-bottom: 12px;
  }

  .identity-block {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }

  .identity-copy {
    display: grid;
    gap: 4px;
    min-width: 0;
  }

  .identity-copy strong,
  .activity-bubble strong {
    font-size: 1rem;
  }

  .identity-copy span,
  .subtle-text,
  .activity-time,
  .mini-card span,
  .member-count {
    color: #6c7287;
    font-size: 0.92rem;
  }

  .avatar-fallback,
  .avatar-image {
    width: 52px;
    height: 52px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .avatar-fallback {
    display: flex;
    align-items: center;
    justify-content: center;
    background: linear-gradient(135deg, #ced5f5, #e7ebfb);
    color: #28305a;
    font-weight: 800;
  }

  .avatar-image {
    object-fit: cover;
  }

  .small-avatar {
    width: 42px;
    height: 42px;
  }

  .icon-button,
  .text-button {
    border: none;
    background: transparent;
    color: #3a4057;
    font: inherit;
    cursor: pointer;
  }

  .icon-button {
    padding: 4px 6px;
    font-weight: 800;
    font-size: 1.2rem;
    line-height: 1;
  }

  .post-title {
    margin: 0 0 10px;
    font-size: 1.15rem;
  }

  .post-copy,
  .comment-copy,
  .event-card p,
  .empty-card p,
  .helper-card p,
  .activity-bubble p,
  .mini-card p {
    margin: 0;
    color: #2a3045;
    line-height: 1.6;
  }

  .reaction-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 18px;
  }

  .compact-row {
    margin-top: 0;
  }

  .pill-button {
    border: 1px solid #dfe2ef;
    background: #ffffff;
    color: #21263a;
    padding: 9px 13px;
    border-radius: 999px;
    cursor: pointer;
    font: inherit;
    font-size: 0.92rem;
    transition:
      background 0.2s ease,
      color 0.2s ease,
      border-color 0.2s ease,
      transform 0.2s ease;
  }

  .active-pill {
    background: #0f1022;
    border-color: #0f1022;
    color: #ffffff;
  }

  .feed-footer {
    margin-top: 14px;
    align-items: baseline;
  }

  .text-button,
  .text-link {
    color: #13182b;
    font-weight: 700;
  }

  .comments-panel {
    margin-top: 18px;
    padding-top: 18px;
    border-top: 1px solid #eceef5;
    display: grid;
    gap: 16px;
  }

  .comment-form {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 12px;
  }

  .comment-card,
  .activity-bubble,
  .mini-card,
  .request-card {
    background: #f4f5f9;
    border-radius: 14px;
  }

  .comment-card,
  .request-card {
    padding: 16px;
    display: grid;
    gap: 12px;
  }

  .comment-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .side-head h2,
  .panel-head h2,
  .modal-head h2 {
    margin: 0;
    font-size: 1.1rem;
  }

  .panel-head p,
  .modal-head p {
    margin: 6px 0 0;
    color: #666d83;
  }

  .activity-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 12px;
    align-items: start;
  }

  .activity-bubble {
    padding: 12px 14px;
  }

  .activity-time {
    grid-column: 2;
    padding-left: 2px;
  }

  .mini-item,
  .mini-card {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .mini-item {
    padding: 12px 0;
    border-top: 1px solid #eceef5;
  }

  .mini-item:first-child {
    border-top: none;
    padding-top: 0;
  }

  .mini-item:last-child {
    padding-bottom: 0;
  }

  .mini-card {
    align-items: flex-start;
    padding: 14px;
    flex-direction: column;
  }

  .request-card .request-actions {
    justify-content: flex-start;
  }

  .panel-shell {
    padding: 24px;
  }

  .compact-card {
    margin-top: 18px;
  }

  .event-grid,
  .member-grid {
    display: grid;
    gap: 18px;
    margin-top: 22px;
  }

  .event-card h3,
  .helper-card h3 {
    margin: 0;
  }

  .member-grid {
    grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  }

  .member-card {
    align-items: center;
  }

  .helper-card {
    margin-top: 20px;
  }

  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(11, 14, 28, 0.36);
    border: none;
    padding: 0;
    z-index: 40;
  }

  .modal-card {
    position: fixed;
    left: 50%;
    top: 50%;
    transform: translate(-50%, -50%);
    width: min(560px, calc(100vw - 32px));
    padding: 24px;
    z-index: 50;
  }

  .close-button {
    border: none;
    background: #f1f2f8;
    color: #20253a;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    cursor: pointer;
    font: inherit;
    font-weight: 700;
  }

  .modal-grid {
    display: grid;
    gap: 12px;
    margin-top: 20px;
  }

  textarea {
    min-height: 120px;
    resize: vertical;
  }

  button:disabled,
  .pill-button:disabled {
    opacity: 0.55;
    cursor: not-allowed;
    transform: none;
  }

  @media (max-width: 1100px) {
    .content-grid {
      grid-template-columns: 1fr;
    }

    .sidebar-column {
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    }
  }

  @media (max-width: 760px) {
    .group-page {
      padding: 18px;
    }

    .hero-card,
    .panel-shell,
    .feed-card,
    .side-card,
    .composer-card,
    .empty-card,
    .event-card,
    .member-card,
    .helper-card {
      padding: 18px;
      border-radius: 18px;
    }

    .hero-card {
      flex-direction: column;
    }

    .hero-actions {
      width: 100%;
      justify-content: stretch;
    }

    .hero-actions .button {
      flex: 1 1 180px;
    }

    .tab-bar {
      width: 100%;
      overflow-x: auto;
    }

    .comment-form {
      grid-template-columns: 1fr;
    }

    .member-card,
    .feed-footer,
    .panel-head,
    .side-head {
      align-items: flex-start;
    }
  }
</style>
