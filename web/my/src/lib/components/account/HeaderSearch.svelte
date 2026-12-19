<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { tick } from 'svelte';
	import { useTranslator } from '#lib/i18n/index.js';
	import { searchSettings, type SettingsMatch } from '#lib/search/settings.js';

	const t = useTranslator();
	const uid = $props.id();
	const listId = `search-list-${uid}`;
	const optionId = (index: number) => `search-option-${uid}-${index}`;

	let root = $state<HTMLDivElement>();
	let input = $state<HTMLInputElement>();
	let query = $state('');
	let focused = $state(false);
	let active = $state(0);
	/** On a phone the field opens over the header from its icon. */
	let expanded = $state(false);

	const matches = $derived(searchSettings(query, t));
	const open = $derived(focused && query.trim() !== '');

	$effect(() => {
		// A new query starts on its best match.
		void query;
		active = 0;
	});

	async function go(match: SettingsMatch | undefined) {
		if (!match) return;

		query = '';
		expanded = false;
		input?.blur();
		const path = {
			'': resolve(''),
			security: resolve('security'),
			applications: resolve('applications')
		}[match.page];
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolved, with a section
		await goto(match.section ? `${path}#${match.section}` : path);
	}

	function keydown(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				if (matches.length) active = (active + 1) % matches.length;
				break;
			case 'ArrowUp':
				event.preventDefault();
				if (matches.length) active = (active - 1 + matches.length) % matches.length;
				break;
			case 'Enter':
				event.preventDefault();
				void go(matches[active]);
				break;
			case 'Escape':
				event.preventDefault();
				if (query) query = '';
				else collapse();
				break;
		}
	}

	async function expand() {
		expanded = true;
		await tick();
		input?.focus();
	}

	function collapse() {
		expanded = false;
		query = '';
		input?.blur();
	}

	// "/" anywhere but a field starts a search, as in most apps with one.
	function shortcut(event: KeyboardEvent) {
		if (event.key !== '/' || event.metaKey || event.ctrlKey || event.altKey) return;
		const target = event.target as HTMLElement;
		if (target.closest('input, textarea, select, [contenteditable="true"]')) return;

		event.preventDefault();
		void expand();
	}

	function outside(event: PointerEvent) {
		if (expanded && root && !root.contains(event.target as Node) && !query) expanded = false;
	}
</script>

<svelte:document onkeydown={shortcut} onpointerdown={outside} />

<!-- Finds a setting by its name or a field in it, and goes to its section:
     VKUI's Search in the header, a field from 768 wide and an icon that
     opens it on a phone. -->
<div class="search" data-expanded={expanded || undefined} bind:this={root}>
	<button type="button" class="open" aria-label={t('search.open')} onclick={expand}>
		<i class="ri-search-line" aria-hidden="true"></i>
	</button>

	<div class="field" role="search">
		<i class="ri-search-line icon" aria-hidden="true"></i>
		<input
			bind:this={input}
			bind:value={query}
			type="search"
			role="combobox"
			aria-label={t('search.label')}
			aria-expanded={open}
			aria-controls={listId}
			aria-autocomplete="list"
			aria-activedescendant={open && matches.length ? optionId(active) : undefined}
			placeholder={t('search.placeholder')}
			autocomplete="off"
			spellcheck={false}
			onfocus={() => (focused = true)}
			onblur={() => (focused = false)}
			onkeydown={keydown}
		/>
		<kbd aria-hidden="true">/</kbd>
		<button type="button" class="close" aria-label={t('search.close')} onclick={collapse}>
			<i class="ri-close-line" aria-hidden="true"></i>
		</button>

		<ul id={listId} class="results" role="listbox" aria-label={t('search.label')} hidden={!open}>
			{#each matches as match, index (match.title)}
				<!-- The keys are the field's: it names the active result. -->
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<li
					id={optionId(index)}
					role="option"
					aria-selected={index === active}
					onpointermove={() => (active = index)}
					onpointerdown={(event) => event.preventDefault()}
					onclick={() => go(match)}
				>
					<i class="{match.icon} result-icon" aria-hidden="true"></i>
					<span class="lines">
						<span class="title">{match.title}</span>
						<span class="where">{match.where}</span>
					</span>
				</li>
			{:else}
				<li class="empty" role="presentation">{t('search.empty')}</li>
			{/each}
		</ul>
	</div>
</div>

<style>
	.search {
		position: relative;
		display: flex;
		flex: 1;
		justify-content: flex-end;
		min-width: 0;
	}

	.open {
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon);
		cursor: pointer;
	}

	.open:hover {
		background: var(--vk-hover);
		color: var(--color-text);
	}

	/* On a phone the field covers the header while it is open. */
	.field {
		position: fixed;
		top: env(safe-area-inset-top);
		right: 0;
		left: 0;
		z-index: 25;
		display: none;
		align-items: center;
		height: var(--bar-height);
		padding: 0 var(--space-2) 0 var(--space-3);
		background: var(--color-header);
	}

	.search[data-expanded] .field {
		display: flex;
	}

	.icon {
		position: absolute;
		left: calc(var(--space-3) + var(--space-3));
		display: flex;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
		pointer-events: none;
	}

	input {
		flex: 1;
		min-width: 0;
		height: var(--control-height);
		margin: 0;
		padding: 0 var(--space-6) 0 calc(var(--space-3) + var(--field-icon-sm) + var(--space-2));
		border: var(--vk-border-width) solid transparent;
		border-radius: var(--radius-field);
		background: var(--vk-field);
		color: var(--color-text);
		font: var(--font-body-sm);
		outline: none;
		appearance: none;
		transition: border-color var(--speed);
	}

	input::placeholder {
		color: var(--color-placeholder);
	}

	input::-webkit-search-cancel-button {
		display: none;
	}

	input:hover {
		border-color: var(--vk-field-line);
	}

	input:focus {
		border-color: var(--vk-stroke-accent);
	}

	kbd {
		position: absolute;
		right: calc(var(--space-2) + var(--control-height) + var(--space-2));
		display: none;
		min-width: 20px;
		padding: 0 var(--space-1);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-xs);
		color: var(--color-text-hint);
		font: var(--font-caption);
		text-align: center;
	}

	.close {
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		margin-left: var(--space-1);
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon);
		cursor: pointer;
	}

	.results {
		position: absolute;
		top: calc(100% - var(--space-1));
		right: var(--space-2);
		left: var(--space-2);
		z-index: 30;
		margin: 0;
		padding: var(--space-1);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-xl);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		list-style: none;
	}

	.results[hidden] {
		display: none;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--control-height-lg);
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-md);
		cursor: pointer;
	}

	li[aria-selected='true'] {
		background: var(--vk-hover);
	}

	.result-icon {
		display: flex;
		color: var(--vk-icon-secondary);
		font-size: var(--field-icon-sm);
	}

	.lines {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.title {
		color: var(--color-text);
		font: var(--font-body-sm);
	}

	.where {
		color: var(--color-text-hint);
		font: var(--font-caption);
	}

	.empty {
		min-height: auto;
		padding: var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		cursor: default;
	}

	/* From 768 wide the field stands in the header, its icon unneeded. */
	@media (min-width: 48rem) {
		.open,
		.close {
			display: none;
		}

		.field {
			position: relative;
			top: auto;
			z-index: auto;
			display: flex;
			width: 100%;
			height: auto;
			padding: 0;
			background: none;
		}

		.icon {
			left: var(--space-3);
		}

		input {
			padding-right: var(--space-6);
		}

		kbd {
			right: var(--space-2);
			display: block;
		}

		input:focus ~ kbd {
			display: none;
		}

		.results {
			top: calc(100% + var(--space-1));
			right: 0;
			left: 0;
		}
	}
</style>
