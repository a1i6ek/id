<script lang="ts">
	import { untrack } from 'svelte';
	import { navigating } from '$app/state';
	import { useTranslator } from '#lib/i18n/index.js';

	const t = useTranslator();

	// Shown only for a page that takes a moment: a quick one would flash.
	const delay = 150;

	let state = $state<'idle' | 'loading' | 'done'>('idle');

	// Only the navigation is followed; the bar's own state is read untracked,
	// so filling it does not cancel the fade that follows.
	$effect(() => {
		const going = navigating.to;

		return untrack(() => {
			if (going) {
				const timer = setTimeout(() => (state = 'loading'), delay);
				return () => clearTimeout(timer);
			}

			if (state !== 'loading') return;

			state = 'done';
			const timer = setTimeout(() => (state = 'idle'), 400);
			return () => clearTimeout(timer);
		});
	});
</script>

<!-- The page's progress, as a thin bar along the top while the next page
     loads: it creeps towards the end, then fills and fades once there. -->
{#if state !== 'idle'}
	<div
		class="progress"
		data-state={state}
		role="progressbar"
		aria-label={t('shell.loading')}
		aria-busy={state === 'loading'}
	>
		<span class="bar"></span>
	</div>
{/if}

<style>
	.progress {
		position: fixed;
		top: 0;
		right: 0;
		left: 0;
		z-index: 100;
		height: 3px;
		pointer-events: none;
	}

	.bar {
		display: block;
		width: 100%;
		height: 100%;
		background: var(--vk-brand);
		transform: scaleX(0);
		transform-origin: left;
	}

	[data-state='loading'] .bar {
		animation: creep 8s cubic-bezier(0.1, 0.6, 0.2, 1) forwards;
	}

	[data-state='done'] .bar {
		transform: scaleX(1);
		opacity: 0;
		transition:
			transform 200ms ease-out,
			opacity 200ms ease-in 200ms;
	}

	@keyframes creep {
		from {
			transform: scaleX(0.08);
		}

		to {
			transform: scaleX(0.9);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		[data-state='loading'] .bar {
			animation: none;
			transform: scaleX(0.5);
		}

		[data-state='done'] .bar {
			transition: none;
		}
	}
</style>
