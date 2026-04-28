<script>
	// @ts-nocheck
	import { onMount } from 'svelte';
	import { page } from '$app/stores';

	$: groupId = $page.params.id;

	let events = [];
	let showCreateForm = false;
	let eventForm = {
		title: '',
		description: '',
		date: ''
	};
	let isSubmitting = false;
	let loading = true;

	async function getEvents() {
		loading = true;
		try {
			const res = await fetch(`http://localhost:8080/api/group/${groupId}/events`);
			if (!res.ok) {
				throw new Error(await res.text());
			}

			events = await res.json();
		} catch (err) {
			console.error('getEvents error', err);
			events = [];
		} finally {
			loading = false;
		}
	}

	async function createEvent() {
		if (!eventForm.title.trim() || !eventForm.date.trim()) {
			alert('Please fill in the title and date.');
			return;
		}

		isSubmitting = true;
		try {
			const res = await fetch(`http://localhost:8080/api/group/${groupId}/create-event`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					title: eventForm.title.trim(),
					description: eventForm.description.trim(),
					date: eventForm.date
				})
			});

			if (!res.ok) {
				throw new Error(await res.text());
			}

			const created = await res.json();
			events = [created, ...events];
			eventForm = { title: '', description: '', date: '' };
			showCreateForm = false;
		} catch (err) {
			console.error('Create event error', err);
			alert('Error creating event');
		} finally {
			isSubmitting = false;
		}
	}

	async function markGoing(eventId) {
		try {
			const res = await fetch(`http://localhost:8080/api/event/${eventId}/going`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' }
			});

			if (!res.ok) {
				throw new Error(await res.text());
			}

			const updated = await res.json();
			events = events.map((event) => (event.id === eventId ? updated : event));
		} catch (err) {
			console.error('Mark going error', err);
		}
	}

	async function markNotGoing(eventId) {
		try {
			const res = await fetch(`http://localhost:8080/api/event/${eventId}/not-going`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' }
			});

			if (!res.ok) {
				throw new Error(await res.text());
			}

			const updated = await res.json();
			events = events.map((event) => (event.id === eventId ? updated : event));
		} catch (err) {
			console.error('Mark not going error', err);
		}
	}

	onMount(getEvents);
</script>

<div class="page">
	<section class="toolbar">
		<button onclick={getEvents}>Refresh</button>
		<button onclick={() => (showCreateForm = !showCreateForm)}>
			{showCreateForm ? 'Cancel' : 'Create Event'}
		</button>
	</section>

	{#if showCreateForm}
		<section class="create-card">
			<h3>Create New Event</h3>
			<form
				onsubmit={(event) => {
					event.preventDefault();
					createEvent();
				}}
			>
				<input type="text" bind:value={eventForm.title} placeholder="Event title" required />
				<textarea bind:value={eventForm.description} placeholder="Event description"></textarea>
				<input type="datetime-local" bind:value={eventForm.date} required />
				<button type="submit" disabled={isSubmitting}>
					{isSubmitting ? 'Creating...' : 'Create Event'}
				</button>
			</form>
		</section>
	{/if}

	<section class="list">
		<h2>Events</h2>
		{#if loading}
			<p>Loading events...</p>
		{:else if events.length === 0}
			<p>No events found.</p>
		{:else}
			{#each events as event (event.id)}
				<section class="event-card">
					<h3>{event.title}</h3>
					<p>{event.description || 'No description yet.'}</p>
					<p><strong>Date:</strong> {event.date}</p>
					<p><strong>Created by:</strong> {event.createdBy}</p>
					<p><strong>Going:</strong> {event.goingCount} | <strong>Not going:</strong> {event.notGoingCount}</p>
					<div class="actions">
						<button onclick={() => markGoing(event.id)} class:active={event.currentResponse === 'going'}>
							Going
						</button>
						<button
							onclick={() => markNotGoing(event.id)}
							class:active={event.currentResponse === 'not_going'}
						>
							Not Going
						</button>
						<a href={`/event/${event.id}`}>View Details</a>
					</div>
				</section>
			{/each}
		{/if}
	</section>
</div>

<style>
	.page {
		padding: 1.25rem;
	}

	.toolbar,
	.actions {
		display: flex;
		gap: 0.75rem;
		flex-wrap: wrap;
	}

	.create-card,
	.event-card {
		border: 1px solid #ddd;
		padding: 1rem;
		margin-bottom: 1rem;
		border-radius: 0.75rem;
		background: white;
	}

	form {
		display: grid;
		gap: 0.75rem;
	}

	input,
	textarea,
	button {
		font: inherit;
	}

	input,
	textarea {
		padding: 0.75rem;
		border: 1px solid #ccc;
		border-radius: 0.5rem;
	}

	button,
	a {
		padding: 0.65rem 0.95rem;
		border-radius: 999px;
		border: 1px solid #ccc;
		background: #f8f8f8;
		cursor: pointer;
		text-decoration: none;
		color: inherit;
	}

	button.active {
		background: #dceedd;
		border-color: #7eb686;
	}
</style>
