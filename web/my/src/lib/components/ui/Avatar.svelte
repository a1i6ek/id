<script lang="ts">
	import { initials } from '#lib/utils/format.js';

	type Props = {
		user: { first_name: string; last_name: string; email: string; avatar?: string };
		size?: 'md' | 'lg' | 'xl';
	};

	let { user, size = 'md' }: Props = $props();

	// The picture that could not be shown, so its initials stand in for it.
	let failed = $state('');

	const picture = $derived(
		user.avatar && user.avatar !== failed
			? `/api/v1/my/avatar?v=${encodeURIComponent(user.avatar)}`
			: ''
	);
</script>

<!-- The person's picture where they have one, else their initials. -->
<span class={['avatar', size]} aria-hidden="true">
	{#if picture}
		<img src={picture} alt="" onerror={() => (failed = user.avatar ?? '')} />
	{:else}
		{initials(user)}
	{/if}
</span>

<style>
	.avatar {
		display: grid;
		place-items: center;
		flex-shrink: 0;
		overflow: hidden;
		border-radius: 50%;
		background: var(--color-accent);
		color: var(--color-accent-text);
		font-weight: var(--font-weight-semibold);
	}

	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	.md {
		width: 32px;
		height: 32px;
		font-size: var(--font-size-sm);
	}

	.lg {
		width: 48px;
		height: 48px;
		font-size: var(--font-size-lg);
	}

	.xl {
		width: 56px;
		height: 56px;
		font-size: var(--font-size-xl);
	}
</style>
