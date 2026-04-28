<script>
	// @ts-nocheck
	import { onMount } from 'svelte';
	import { page } from '$app/stores';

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
				headers: withUserHeader()
				,credentials: 'include'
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
				headers: { ...withUserHeader(), 'Content-Type': 'application/json' }
				,credentials: 'include'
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
				headers: { ...withUserHeader(), 'Content-Type': 'application/json' }
				,credentials: 'include'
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

<div class="page">
	<button onclick={goBack}>Back</button>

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
				<button onclick={markNotGoing} class:active={event.currentResponse === 'not_going'}>
					Not Going
				</button>
				<button onclick={loadEvent}>Refresh</button>
			</div>
		</section>
	{:else}
		<p>No event found.</p>
	{/if}
</div>

<style>
	.page {
		padding: 1rem;
	}

	.event-card {
		border: 2px solid #007bff;
		padding: 1rem;
		margin: 1rem 0;
		border-radius: 0.5rem;
		background: white;
	}

	.actions {
		margin-top: 1rem;
		display: flex;
		gap: 0.75rem;
		flex-wrap: wrap;
	}

	button {
		padding: 0.6rem 1rem;
		cursor: pointer;
		border-radius: 999px;
		border: 1px solid #ddd;
		background-color: #f8f9fa;
	}

	button.active {
		background: #dceedd;
		border-color: #7eb686;
	}

	.error {
		color: #b42318;
	}
</style>
