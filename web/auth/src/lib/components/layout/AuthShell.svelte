<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import AppHeader from './AppHeader.svelte';
	import SupportHelp from './SupportHelp.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
		/** Whose pages these are: how to reach its support, where known. */
		organization?: Organization | null;
		children: Snippet;
	};

	let { languages, language, organization = null, children }: Props = $props();
</script>

<!-- The frame around a page outside the account: a fixed header with the
     logo, the language and the theme, as the account's; the step's box in
     the middle of the page (the plain white screen on a phone). No footer:
     the box carries the terms its button accepts. -->
<AppHeader {languages} {language} />
<div class="shell">
	<main>
		<div class="column">
			{@render children()}
			<SupportHelp {organization} />
		</div>
	</main>
</div>

<style>
	.shell {
		display: grid;
		grid-template-rows: 1fr;
		min-height: 100dvh;
		padding: calc(var(--bar-height) + env(safe-area-inset-top)) env(safe-area-inset-right) 0
			env(safe-area-inset-left);
		background: var(--color-body);
	}

	main {
		display: flex;
		align-items: flex-start;
		justify-content: center;
		padding: var(--space-5) var(--space-4);
	}

	.column {
		display: flex;
		flex-direction: column;
		align-items: center;
		width: 100%;
		max-width: var(--auth-width);
	}

	/* On a phone (VKUI's: under 768) the step is the screen itself: white,
	   with no box around it, its fields and buttons the width of the screen
	   less its gutters. */
	@media (max-width: 47.99rem) {
		.shell {
			background: var(--color-surface);
		}

		.column > :global(.card) {
			padding: var(--space-2) 0 0;
			border-radius: 0;
			background: transparent;
			box-shadow: none;
		}
	}

	/* From a tablet up the box stands in the middle of the grey page. */
	@media (min-width: 48rem) {
		main {
			align-items: center;
			padding: var(--space-7) var(--space-5);
		}
	}
</style>
