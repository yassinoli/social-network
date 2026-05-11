<script>
  import Header from '$lib/components/header.svelte';
  import { onMount } from 'svelte';
  import { on } from 'svelte/events';

  let search = '';
  let showCreate = false;
  let title = '';
  let desc = '';
  let submitting = false;
  /**
   * @type {{ myGroups: string | any[]; allGroups: any; }}
   */
  let groupsData = {
    myGroups: [],
    allGroups: [],
  };
  async function load() {
    console.log('Loading groups...');
    try {
      const all = await fetch('http://localhost:8080/api/groups', {
        credentials: 'include',
      });
      if (!all.ok) {
        console.error('Failed to load groups', all.status);
        console.error(await all.text());
        throw new Error('Failed to load groups');
      }
      const res = await all.json();
      groupsData = res;
    } catch (error) {
      console.error('Error loading groups:', error);
      throw error;
    }
  }

  onMount(() => {
    load();
  });
  let activeTab = groupsData?.myGroups?.length ? 'my' : 'all';

  const coverImages = [
    'https://images.unsplash.com/photo-1502920917128-1aa500764cbd?auto=format&fit=crop&w=1200&q=80',
    'https://images.unsplash.com/photo-1518770660439-4636190af475?auto=format&fit=crop&w=1200&q=80',
    'https://images.unsplash.com/photo-1498050108023-c5249f4df085?auto=format&fit=crop&w=1200&q=80',
    'https://images.unsplash.com/photo-1522202176988-66273c2fd55f?auto=format&fit=crop&w=1200&q=80',
    'https://images.unsplash.com/photo-1517457373958-b7bdd4587205?auto=format&fit=crop&w=1200&q=80',
    'https://images.unsplash.com/photo-1516321318423-f06f85e504b3?auto=format&fit=crop&w=1200&q=80',
  ];

  $: groups = activeTab === 'all' ? (groupsData.allGroups ?? []) : (groupsData.myGroups ?? []);
  $: filteredGroups = groups.filter((/** @type {{ name: string; description: any; }} */ group) => {
    const query = search.trim().toLowerCase();
    if (!query) return true;
    return group.name.toLowerCase().includes(query) || (group.description || '').toLowerCase().includes(query);
  });

  /**
   * @param {number} index
   */
  function getCover(index) {
    return coverImages[index % coverImages.length];
  }

  async function reloadGroups() {
    console.log('Reloading groups...');
    const res = await fetch('http://localhost:8080/api/groups', {
      credentials: 'include',
    });
    if (!res.ok) {
      console.error('Failed to reload groups', res.status);
      console.error(await res.text());
      throw new Error('Failed to reload groups');
    }

    groupsData = await res.json();
    if (activeTab === 'my' && !(groupsData.myGroups ?? []).length) {
      activeTab = 'all';
    }
  }

  async function fetchCreate() {
    if (!title.trim()) return;

    submitting = true;
    try {
      const res = await fetch('http://localhost:8080/api/create-group', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          title: title.trim(),
          description: desc.trim(),
          type: 'public',
        }),

        credentials: 'include',
      });

      if (!res.ok) {
        const message = await res.text();
        throw new Error(message || 'Failed to create group');
      }

      await reloadGroups();
      showCreate = false;
      title = '';
      desc = '';
      activeTab = 'my';
    } catch (error) {
      console.error(error);
      alert('Could not create the group.');
    } finally {
      submitting = false;
    }
  }
</script>

<div class="page">
  <Header />

  <section class="groups-shell">
    <div class="header">
      <div class="heading-copy">
        <h1>Groups</h1>
        <p>Connect with communities that share your interests</p>
      </div>

      <button class="create-button" type="button" onclick={() => (showCreate = true)}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M12 5v14M5 12h14" />
        </svg>
        <span>Create Group</span>
      </button>
    </div>

    {#if showCreate}
      <button type="button" class="overlay" aria-label="Close create group modal" onclick={() => (showCreate = false)}></button>

      <div class="modal">
        <div class="modal-top">
          <div>
            <h2>Create Group</h2>
            <p>Start a new community and invite people in.</p>
          </div>

          <button type="button" class="close-button" aria-label="Close create group modal" onclick={() => (showCreate = false)}>
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M6 6l12 12M18 6L6 18" />
            </svg>
          </button>
        </div>

        <form
          class="create-form"
          onsubmit={(event) => {
            event.preventDefault();
            fetchCreate();
          }}
        >
          <label>
            <span>Group name</span>
            <input type="text" bind:value={title} placeholder="Photography Lovers" />
          </label>

          <label>
            <span>Description</span>
            <textarea bind:value={desc} placeholder="A short description about the community"></textarea>
          </label>

          <button class="submit-button" type="submit" disabled={submitting}>
            {submitting ? 'Creating...' : 'Create Group'}
          </button>
        </form>
      </div>
    {/if}

    <label class="search-wrap" aria-label="Search groups">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="11" cy="11" r="7" />
        <path d="M20 20l-3.5-3.5" />
      </svg>
      <input class="search-input" placeholder="Search groups..." bind:value={search} />
    </label>

    <div class="tabs" role="tablist" aria-label="Group tabs">
      <button type="button" role="tab" class:active={activeTab === 'my'} aria-selected={activeTab === 'my'} onclick={() => (activeTab = 'my')}> My Groups </button>
      <button type="button" role="tab" class:active={activeTab === 'all'} aria-selected={activeTab === 'all'} onclick={() => (activeTab = 'all')}> Discover </button>
    </div>

    {#if filteredGroups.length}
      <div class="grid">
        {#each filteredGroups as group, index}
          <a href={`/group/${group.id}`} class="group-link">
            <article class="card">
              <div class="cover" style={`background-image: linear-gradient(180deg, rgba(14, 20, 37, 0.06), rgba(14, 20, 37, 0.22)), url('${getCover(index)}')`}></div>

              <div class="card-body">
                <div class="copy">
                  <h3>{group.name}</h3>
                  <p>{group.description || 'No description yet.'}</p>
                </div>

                <div class="card-footer">
                  <div class="members">
                    <svg viewBox="0 0 24 24" aria-hidden="true">
                      <path d="M16 21v-1.2a3.8 3.8 0 0 0-3.8-3.8H8.8A3.8 3.8 0 0 0 5 19.8V21" />
                      <circle cx="10.5" cy="8" r="3.2" />
                      <path d="M19 21v-1.2a3.7 3.7 0 0 0-2.4-3.5" />
                      <path d="M14.8 5a3.2 3.2 0 0 1 0 6.1" />
                    </svg>
                    <span>{group.members} members</span>
                  </div>

                  <span class="view-button">View</span>
                </div>
              </div>
            </article>
          </a>
        {/each}
      </div>
    {:else}
      <div class="empty-state">
        <h3>No groups found</h3>
        <p>Try a different search or create a new group.</p>
      </div>
    {/if}
  </section>
</div>

<style>
  :global(body) {
    margin: 0;
    background: #ffffff;
    font-family:
      Inter,
      ui-sans-serif,
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      'Segoe UI',
      sans-serif;
    color: #071126;
  }

  :global(*) {
    box-sizing: border-box;
  }

  button,
  input,
  textarea {
    font: inherit;
  }

  .page {
    min-height: 100vh;
    background: #ffffff;
  }

  .groups-shell {
    max-width: 1240px;
    margin: 0 auto;
    padding: 24px 32px 56px;
  }

  .header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 24px;
    margin-bottom: 32px;
  }

  .heading-copy h1 {
    margin: 0;
    font-size: 3rem;
    line-height: 1.08;
    font-weight: 800;
    letter-spacing: 0;
  }

  .heading-copy p {
    margin: 12px 0 0;
    font-size: 1rem;
    line-height: 1.5;
    color: #44536d;
  }

  .create-button,
  .submit-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 12px;
    height: 44px;
    padding: 0 18px;
    border: none;
    border-radius: 12px;
    background: #05071a;
    color: #ffffff;
    font-size: 0.98rem;
    font-weight: 700;
    cursor: pointer;
    white-space: nowrap;
  }

  .create-button svg,
  .close-button svg {
    width: 18px;
    height: 18px;
    fill: none;
    stroke: currentColor;
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .search-wrap {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    height: 44px;
    padding: 0 16px;
    border-radius: 12px;
    background: #f4f4f7;
    margin-bottom: 30px;
  }

  .search-wrap svg {
    width: 22px;
    height: 22px;
    flex: 0 0 auto;
    fill: none;
    stroke: #8b93a6;
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .search-input {
    flex: 1;
    border: none;
    background: transparent;
    outline: none;
    color: #1f2a44;
    padding: 0;
  }

  .search-input::placeholder {
    color: #7e879a;
  }

  .tabs {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px;
    border-radius: 18px;
    background: #eff0f5;
    margin-bottom: 38px;
  }

  .tabs button {
    height: 38px;
    padding: 0 16px;
    border: none;
    border-radius: 14px;
    background: transparent;
    color: #0a1225;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
  }

  .tabs button.active {
    background: #ffffff;
    box-shadow:
      0 0 0 2px rgba(9, 18, 37, 0.18),
      0 3px 8px rgba(15, 23, 42, 0.12);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(320px, 385px));
    gap: 18px;
    align-items: stretch;
  }

  .group-link {
    color: inherit;
    text-decoration: none;
  }

  .card {
    overflow: hidden;
    border: 1px solid #dde2ea;
    border-radius: 20px;
    background: #ffffff;
    box-shadow: 0 1px 1px rgba(14, 20, 37, 0.02);
  }

  .cover {
    height: 154px;
    background-color: #d9dde6;
    background-position: center;
    background-repeat: no-repeat;
    background-size: cover;
  }

  .card-body {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 24px;
    padding: 22px 20px 18px;
    min-height: 214px;
  }

  .copy h3 {
    margin: 0;
    font-size: 1.15rem;
    line-height: 1.35;
    font-weight: 700;
    color: #03112b;
  }

  .copy p {
    margin: 10px 0 0;
    font-size: 0.98rem;
    line-height: 1.5;
    color: #42506a;
  }

  .card-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  .members {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    color: #626f86;
    font-size: 0.96rem;
  }

  .members svg {
    width: 18px;
    height: 18px;
    flex: 0 0 auto;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.9;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .view-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 38px;
    min-width: 70px;
    padding: 0 16px;
    border: 1px solid #d8dde6;
    border-radius: 12px;
    background: #ffffff;
    color: #041227;
    font-size: 0.96rem;
    font-weight: 600;
  }

  .empty-state {
    padding: 56px 28px;
    border: 1px solid #e4e8ef;
    border-radius: 20px;
    background: #fafbfc;
    text-align: center;
  }

  .empty-state h3 {
    margin: 0;
    font-size: 1.2rem;
  }

  .empty-state p {
    margin: 10px 0 0;
    color: #5d6980;
  }

  .overlay {
    position: fixed;
    inset: 0;
    border: none;
    padding: 0;
    background: rgba(3, 10, 24, 0.35);
    z-index: 40;
  }

  .modal {
    position: fixed;
    top: 50%;
    left: 50%;
    z-index: 41;
    width: min(480px, calc(100vw - 24px));
    padding: 24px;
    border-radius: 24px;
    border: 1px solid #dfe3eb;
    background: #ffffff;
    box-shadow: 0 24px 70px rgba(10, 16, 32, 0.2);
    transform: translate(-50%, -50%);
  }

  .modal-top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
  }

  .modal-top h2 {
    margin: 0;
    font-size: 1.25rem;
  }

  .modal-top p {
    margin: 6px 0 0;
    color: #5f6b81;
  }

  .close-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border: 1px solid #dde2ea;
    border-radius: 12px;
    background: #ffffff;
    color: #1b2740;
    cursor: pointer;
  }

  .create-form {
    display: flex;
    flex-direction: column;
    gap: 16px;
    margin-top: 22px;
  }

  .create-form label {
    display: flex;
    flex-direction: column;
    gap: 8px;
    font-size: 0.92rem;
    font-weight: 600;
    color: #1f2d46;
  }

  .create-form input,
  .create-form textarea {
    width: 100%;
    border: 1px solid #dbe1ea;
    border-radius: 14px;
    background: #f9fafc;
    padding: 13px 14px;
    color: #081327;
    outline: none;
  }

  .create-form textarea {
    min-height: 120px;
    resize: vertical;
  }

  .submit-button {
    width: 100%;
    margin-top: 4px;
  }

  @media (max-width: 700px) {
    .groups-shell {
      padding: 22px 18px 44px;
    }

    .header {
      flex-direction: column;
      align-items: stretch;
      margin-bottom: 24px;
    }

    .create-button {
      width: 100%;
    }

    .heading-copy h1 {
      font-size: 2.35rem;
    }

    .grid {
      grid-template-columns: 1fr;
    }

    .card-body {
      min-height: 0;
    }
  }
</style>
