<script>
  // @ts-nocheck
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import Header from '$lib/components/header.svelte';

  $: eventId = $page.params.id;

  let event = null;
  let loading = true;
  let error = '';

  function withUserHeader(headers = {}) {
    return headers;
  }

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

  async function loadEvent() {
    loading = true;
    error = '';
    try {
      const res = await fetch(`http://localhost:8080/api/event/${eventId}`, {
        headers: withUserHeader(),
        credentials: 'include',
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }

      event = await res.json();
    } catch (err) {
      console.error('Load event error', err);
      error = 'Failed to load event';
      event = null;
    } finally {
      loading = false;
    }
  }

  async function markGoing() {
    try {
      const res = await fetch(`http://localhost:8080/api/event/${eventId}/going`, {
        method: 'POST',
        headers: { ...withUserHeader(), 'Content-Type': 'application/json' },
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      event = await res.json();
    } catch (err) {
      console.error('Mark going error', err);
      alert('Error marking as going');
    }
  }

  async function markNotGoing() {
    try {
      const res = await fetch(`http://localhost:8080/api/event/${eventId}/not-going`, {
        method: 'POST',
        headers: { ...withUserHeader(), 'Content-Type': 'application/json' },
        credentials: 'include',
      });

      if (!res.ok) {
        throw new Error(await res.text());
      }

      event = await res.json();
    } catch (err) {
      console.error('Mark not going error', err);
      alert('Error marking as not going');
    }
  }

  function goBack() {
    window.history.back();
  }

  onMount(loadEvent);
</script>

<main>
  <Header />

  <div class="page">
    {#if loading}
      <p>Loading event...</p>
    {:else if error}
      <div class="error">
        <p>{error}</p>
        <button onclick={loadEvent}>Retry</button>
      </div>
    {:else if event}
      <section class="event-card">
        <h1>{event.title}</h1>
        <p>{event.description || 'No description yet.'}</p>
        <p><strong>Date:</strong> {formatDateTime(event.date)}</p>
        <p><strong>Created By:</strong> {event.createdBy}</p>
        <p><strong>Created At:</strong> {formatDateTime(event.createdAt)}</p>
        <p><strong>Going:</strong> {event.goingCount}</p>
        <p><strong>Not Going:</strong> {event.notGoingCount}</p>

        <div class="actions">
          <button onclick={markGoing} class:active={event.currentResponse === 'going'}>I'm Going</button>
          <button onclick={markNotGoing} class:active={event.currentResponse === 'not_going'}> Not Going </button>
          <button onclick={loadEvent}>Refresh</button>
        </div>
      </section>
    {:else}
      <p>No event found.</p>
    {/if}
  </div>
</main>

<style>
  .page {
    padding: 1.5rem;
    background: #f4f5f7; /* soft grey background */
    min-height: 100vh;
  }

  /* Card */
  .event-card {
    border: 1px solid #e4e6eb;
    padding: 1.5rem;
    margin: 1rem 0;
    border-radius: 16px;
    background: linear-gradient(145deg, #ffffff, #f1f1f1);

    /* layered shadow for depth */
    box-shadow:
      0 4px 6px rgba(0, 0, 0, 0.04),
      0 10px 20px rgba(0, 0, 0, 0.06);

    transition: all 0.25s ease;
  }

  /* Title */
  section h1 {
    margin: 0 0 0.75rem 0;
    color: #1f2937; /* dark grey */
    font-size: 1.5rem;
  }

  /* Text */
  section p {
    margin: 0.3rem 0;
    color: #4b5563; /* medium grey */
  }

  section p strong {
    font-weight: 600;
    color: #6b7280; /* lighter label tone */
  }

  /* Actions */
  .actions {
    margin-top: 1.25rem;
    display: flex;
    gap: 0.75rem;
    flex-wrap: wrap;
  }

  /* Buttons */
  button {
    padding: 0.55rem 1.1rem;
    cursor: pointer;
    border-radius: 7px;
    border: none;
    background: linear-gradient(145deg, #f9fafb, #e5e7eb);
    color: #374151;
    box-shadow:
      inset 0 1px 0 rgba(255, 255, 255, 0.6),
      0 2px 4px rgba(0, 0, 0, 0.05);
    transition: all 0.2s ease;
  }

  /* Active state */
  button.active {
    background: linear-gradient(145deg, #d1d5db, #9ca3af);
    border-color: #6b7280;
    color: #111827;
    box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.15);
  }

  /* Error */
  .error {
    color: #7f1d1d;
    background: #fef2f2;
    border: 1px solid #fecaca;
    padding: 1rem;
    border-radius: 12px;
  }

  /* Sections spacing */
  section {
    margin-bottom: 1rem;
  }
</style>
