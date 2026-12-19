<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconName } from './icon';

	type Props = {
		icon: IconName;
		/** What the row is: a name, an address, a date. */
		label: string;
		/** A sentence under the value, in the quiet grey. */
		hint?: string;
		/** The row's own action, at its end: a button or a link. */
		after?: Snippet;
		/** Under the row, the width of it: a form the row opened. */
		below?: Snippet;
		children: Snippet;
	};

	let { icon, label, hint, after, below, children }: Props = $props();
</script>

<!-- VKUI's SimpleCell, as an account page uses one: an icon in the accent,
     what the row is above its value, and the row's action at its end. -->
<div class="cell">
	<div class="row">
		<i class={['icon', icon]} aria-hidden="true"></i>
		<div class="content">
			<span class="label">{label}</span>
			<span class="value">{@render children()}</span>
			{#if hint}<span class="hint">{hint}</span>{/if}
		</div>
		{#if after}<div class="after">{@render after()}</div>{/if}
	</div>
	{#if below}<div class="below">{@render below()}</div>{/if}
</div>

<style>
	.cell {
		padding: var(--space-3) var(--space-4);
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		min-height: var(--control-height-lg);
	}

	.icon {
		flex-shrink: 0;
		align-self: flex-start;
		margin-top: var(--nudge-6);
		color: var(--vk-brand);
		font-size: var(--icon-xl);
	}

	.content {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.label {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.value {
		font: var(--font-body);
		overflow-wrap: anywhere;
	}

	.hint {
		margin-top: var(--nudge-2);
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.after {
		display: flex;
		flex-shrink: 0;
		align-items: center;
		gap: var(--space-1);
	}

	.below {
		padding: var(--space-3) 0 0 calc(var(--icon-xl) + var(--space-4));
	}

	@media (max-width: 30rem) {
		.below {
			padding-left: 0;
		}
	}
</style>
