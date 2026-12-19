<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		tone?: 'danger' | 'warning' | 'info' | 'success';
		children: Snippet;
	};

	let { tone = 'danger', children }: Props = $props();

	const icons = {
		danger: 'ri-close-circle-fill',
		warning: 'ri-error-warning-fill',
		info: 'ri-information-fill',
		success: 'ri-checkbox-circle-fill'
	};
</script>

<!-- An error is announced as soon as it appears; a notice is just read in its
     place. -->
<div class="alert {tone}" role={tone === 'danger' ? 'alert' : 'status'}>
	<i class={icons[tone]} aria-hidden="true"></i>
	<div class="body">{@render children()}</div>
</div>

<!-- AVTOTET's message: the tone's soft ground, its filled icon, and the
     sentence in the tone's text colour, saying what to do next. -->
<style>
	.alert {
		--tone: var(--av-danger);
		--tone-surface: var(--av-danger-soft);
		--tone-text: var(--av-danger-text);

		display: flex;
		align-items: flex-start;
		gap: var(--nudge-8);
		padding: var(--space-3) var(--nudge-14);
		border-radius: var(--radius-md);
		background: var(--tone-surface);
		color: var(--tone-text);
		font-size: var(--font-size-md);
		line-height: var(--line-height-md);
	}

	.alert > i {
		flex-shrink: 0;
		color: var(--tone);
		font-size: var(--icon-lg);
		line-height: var(--line-height-md);
	}

	.body {
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.body :global(a) {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	.warning {
		--tone: var(--av-warning);
		--tone-surface: var(--av-warning-soft);
		--tone-text: var(--av-warning-text);
	}

	.info {
		--tone: var(--av-accent);
		--tone-surface: var(--av-info-soft);
		--tone-text: var(--av-info-text);
	}

	.success {
		--tone: var(--av-success);
		--tone-surface: var(--av-success-soft);
		--tone-text: var(--av-success-text);
	}
</style>
