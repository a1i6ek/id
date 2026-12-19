<script lang="ts">
	import type { IconName } from '../ui/icon';

	type Props = {
		/** The server's own path, which redirects to the provider. */
		href: string;
		label: string;
		icon?: IconName;
		disabled?: boolean;
	};

	let { href, label, icon, disabled = false }: Props = $props();
</script>

<!-- A full navigation off this app, not a route of it. -->
<!-- eslint-disable svelte/no-navigation-without-resolve -->
<a
	class="provider"
	href={disabled ? undefined : href}
	aria-disabled={disabled}
	data-sveltekit-reload
>
	{#if icon}<i class={icon} aria-hidden="true"></i>{/if}
	<span>{label}</span>
</a>

<!-- eslint-enable svelte/no-navigation-without-resolve -->

<style>
	.provider {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		min-height: var(--control-height);
		padding: 0 var(--space-3);
		border: var(--av-border-width) solid var(--color-border-strong);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-medium);
		text-decoration: none;
		transition: background-color var(--speed);
	}

	.provider:hover {
		background: var(--row-hover);
		text-decoration: none;
	}

	.provider:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
	}

	span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.provider[aria-disabled='true'] {
		opacity: 0.6;
		pointer-events: none;
	}
</style>
