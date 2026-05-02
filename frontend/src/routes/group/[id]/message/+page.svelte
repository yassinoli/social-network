<script>
  // @ts-nocheck
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import Header from '$lib/components/header.svelte';
  import Chatpage from '../../../../lib/components/chatpage.svelte';

  $: groupId = $page.params.id ?? '';

  let group = null;
  let loadingGroup = false;

  async function loadGroup() {
    if (!groupId) return;

    loadingGroup = true;
    try {
      const res = await fetch(`http://localhost:8080/api/group/${groupId}`, {
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error('Failed to fetch group');
      }

      group = await res.json();
    } catch (error) {
      console.error(error);
      group = null;
    } finally {
      loadingGroup = false;
    }
  }

  onMount(loadGroup);
</script>

<main>
  <Header />

  <div class="container">
    <div class="left">
      <div class="panel">
        <div class="titleMessage">Group Chat</div>

        {#if loadingGroup}
          <div class="info-card">
            <p class="group-name">Loading group...</p>
          </div>
        {:else if group}
          <div class="info-card">
            <p class="group-label">Current group</p>
            <p class="group-name">{group.name}</p>
            <p class="group-description">{group.description || 'No description yet.'}</p>

            <div class="meta-row">
              <span class="meta-pill">{group.members || 0} members</span>
              <span class="meta-pill">{group.type || 'public'}</span>
            </div>

            {#if group.userRole}
              <div class="role-row">
                <span class="role-pill">{group.userRole}</span>
              </div>
            {/if}

            <a href={`/group/${groupId}`} class="open-group-link">Back To Group</a>
          </div>
        {:else}
          <div class="info-card">
            <p class="group-name">Group not found</p>
            <a href="/groups" class="open-group-link">Browse Groups</a>
          </div>
        {/if}
      </div>
    </div>

    <div class="right">
      <div class="chat-shell">
        <Chatpage friendId={groupId} type="group" />
      </div>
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
    min-height: 100vh;
  }

  a {
    text-decoration: none;
    color: inherit;
  }

  .container {
    width: 100%;
    display: flex;
    height: 100vh;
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
    padding: 32px;
  }

  .panel {
    padding: 40px 16px 16px;
  }

  .titleMessage {
    font-size: 22px;
    margin-left: 5%;
    margin-bottom: 20px;
    font-weight: 600;
    color: #181c1d;
  }

  .info-card {
    width: 90%;
    margin-left: 5%;
    padding: 20px;
    border-radius: 18px;
    background: #efefef;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .group-label {
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: #6b7280;
    font-weight: 700;
  }

  .group-name {
    font-size: 22px;
    font-weight: 700;
    color: #181c1d;
  }

  .group-description {
    font-size: 14px;
    line-height: 1.5;
    color: #434748;
  }

  .meta-row,
  .role-row {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .meta-pill,
  .role-pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-height: 32px;
    padding: 0 12px;
    border-radius: 999px;
    background: white;
    color: #181c1d;
    font-size: 13px;
    font-weight: 600;
    border: 1px solid #e5e7eb;
  }

  .open-group-link {
    width: 100%;
    min-height: 44px;
    border-radius: 10px;
    background: #0f172a;
    color: white;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: 0.2s;
  }

  .open-group-link:hover {
    background: #020617;
  }

  .chat-shell {
    height: calc(100vh - 140px);
    border-radius: 20px;
    background: white;
    border: 2px solid #f1f2f3;
    box-shadow: 0px 20px 50px 2px #dbdbdb59;
    padding: 10px;
  }

  @media (max-width: 900px) {
    .container {
      flex-direction: column;
      height: auto;
    }

    .left {
      width: 100%;
      height: auto;
      border-right: none;
      border-bottom: 2px solid #f1f2f3;
    }

    .right {
      width: 100%;
      padding: 20px;
    }

    .chat-shell {
      height: 70vh;
    }
  }
</style>
