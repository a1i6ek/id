<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from './icon';

	type Props = {
		tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info';
		size?: 'sm' | 'md';
		icon?: IconName;
		children: Snippet;
	};

	let { tone = 'neutral', size = 'md', icon, children }: Props = $props();
</script>

<span class={['badge', tone, size]}>
	{#if icon}<i class={icon} aria-hidden="true"></i>{/if}
	{@render children()}
</span>

<!-- A status, as VKUI's: a short pill in its tone's soft colours. -->
<style>
	.badge {
		display: inline-flex;
		align-items: center;
		justify-self: start;
		gap: var(--nudge-2);
		border-radius: var(--radius-round);
		font-weight: var(--font-weight-medium);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}

	.badge i {
		font-size: 1.1em;
	}

	.sm {
		height: 20px;
		padding: 0 var(--nudge-7);
		font-size: var(--font-size-xs);
	}

	.md {
		height: 24px;
		padding: 0 var(--nudge-9);
		font-size: var(--font-size-sm);
	}

	.neutral {
		background: var(--vk-neutral);
		color: var(--vk-text-secondary);
	}

	.success {
		background: var(--vk-success-soft);
		color: var(--vk-success-text);
	}

	.warning {
		background: var(--vk-warning-soft);
		color: var(--vk-warning-text);
	}

	.danger {
		background: var(--vk-danger-soft);
		color: var(--vk-danger-text);
	}

	.info {
		background: var(--vk-info-soft);
		color: var(--vk-info-text);
	}
</style>
