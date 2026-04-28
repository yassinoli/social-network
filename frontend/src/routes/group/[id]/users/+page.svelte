<script>
	// @ts-nocheck
	import { onMount } from 'svelte';
	import { page } from '$app/stores';

	let members = [];
	let loading = true;

	async function getUsers() {
		const groupId = $page.params.id;
		loading = true;
		try {
			const res = await fetch(`http://localhost:8080/api/group/${groupId}/GroupUsers`);
			if (!res.ok) {
				throw new Error(await res.text());
			}

			members = await res.json();
		} catch (err) {
			console.error('getUsers error', err);
			members = [];
		} finally {
			loading = false;
		}
	}

	async function followUser(userId) {
		try {
			const res = await fetch(`http://localhost:8080/api/follow/${userId}`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' }
			});

			if (!res.ok) {
				throw new Error(await res.text());
			}
		} catch (err) {
			console.error('Follow user error', err);
			alert('Could not send the follow request.');
		}
	}

	onMount(getUsers);
</script>

<div class="page">
	<h1>Users in Group</h1>

	{#if loading}
		<p>Loading members...</p>
	{:else if members.length === 0}
		<p>No members found.</p>
	{:else}
		<div class="list">
			{#each members as user}
				<div class="member">
					<div class="identity">
						<img src={user.avatar || 'https://placehold.co/80x80?text=User'} alt="Avatar" />
						<div>
							<p>{user.nickname}</p>
							<span>{user.type}</span>
						</div>
					</div>
					<div class="actions">
						<a href={`/profile/${user.id}`}>Profile</a>
						<button onclick={() => followUser(user.id)}>Follow</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.page {
		padding: 1rem;
	}

	.list {
		display: grid;
		gap: 1rem;
	}

	.member {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		padding: 1rem;
		border: 1px solid #ddd;
		border-radius: 0.75rem;
		background: white;
	}

	.identity {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	img {
		width: 50px;
		height: 50px;
		border-radius: 50%;
		object-fit: cover;
	}

	span {
		color: #666;
	}

	.actions {
		display: flex;
		gap: 0.75rem;
	}

	a,
	button {
		padding: 0.6rem 0.9rem;
		border-radius: 999px;
		border: 1px solid #ddd;
		background: #f8f9fa;
		text-decoration: none;
		color: inherit;
		cursor: pointer;
	}
</style>
