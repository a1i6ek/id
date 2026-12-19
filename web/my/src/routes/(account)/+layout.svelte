<script lang="ts">
	import { AccountHeader } from '#lib/components/account/index.js';
	import { SiteFooter } from '#lib/components/layout/index.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<!-- The header, then the page in one narrow column: the account's pages are
     reached from the account menu and the search, so nothing beside the
     content competes with it. -->
<div class="frame">
	<AccountHeader user={data.user} languages={data.languages} language={data.language} />

	<main>
		{@render children()}
	</main>

	<SiteFooter organization={data.organization} narrow />
</div>

<style>
	/* The header is fixed along the top: the page starts under it. */
	.frame {
		display: grid;
		grid-template-rows: 1fr auto;
		min-height: 100dvh;
		padding-top: calc(var(--bar-height) + env(safe-area-inset-top));
	}

	main {
		width: 100%;
		min-width: 0;
		max-width: var(--content-width);
		margin: 0 auto;
		padding: var(--space-4) max(var(--space-3), env(safe-area-inset-right)) var(--space-6)
			max(var(--space-3), env(safe-area-inset-left));
	}

	@media (min-width: 40rem) {
		main {
			padding: var(--space-6) var(--space-5) var(--space-7);
		}
	}
</style>
