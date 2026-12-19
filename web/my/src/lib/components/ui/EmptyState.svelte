<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from './icon';

	type Props = {
		icon: IconName;
		title: string;
		/** `md` inside a panel or dialog; `lg` when it is all a page has to show. */
		size?: 'md' | 'lg';
		/** What would fill the space, and how to get there. */
		children?: Snippet;
		actions?: Snippet;
	};

	let { icon, title, size = 'md', children, actions }: Props = $props();
</script>

<section class={['empty', size]}>
	<span class="mark" aria-hidden="true"><i class={icon} aria-hidden="true"></i></span>
	<div>
		<strong>{title}</strong>
		{#if children}<p>{@render children()}</p>{/if}
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</div>
</section>

<style>
	.empty {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-4);
		border: var(--vk-border-width) dashed var(--color-border);
		border-radius: var(--radius-box);
		color: var(--color-text-hint);
	}

	strong {
		display: block;
		color: var(--color-text);
	}

	p {
		margin: var(--nudge-2) 0 0;
		font: var(--font-body-sm);
	}

	p :global(a) {
		color: var(--color-text);
	}

	.mark {
		display: grid;
		flex-shrink: 0;
		place-items: center;
		font-size: var(--icon-lg);
	}

	.actions {
		display: flex;
		gap: var(--space-2);
		margin-top: var(--space-3);
	}

	/* All a page has to show: the account's card, centred, the icon in the
	   accent's soft circle, as VKUI's Placeholder. */
	.lg {
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-6) var(--space-5);
		border: 0;
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
		text-align: center;
	}

	.lg strong {
		font: var(--font-heading-sm);
	}

	.lg p {
		max-width: 28rem;
		margin: var(--space-1) auto 0;
		font: var(--font-body-sm);
	}

	.lg .actions {
		justify-content: center;
	}

	.lg .mark {
		width: 56px;
		height: 56px;
		border-radius: var(--radius-round);
		background: var(--nav-current);
		color: var(--color-link);
		font-size: var(--icon-xl);
	}
</style>
