<script lang="ts">
	import { tick } from 'svelte';
	import type { FullAutoFill } from 'svelte/elements';
	import { LIMITS } from '#lib/constants.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import {
		kindOf,
		looksLikeAddress,
		type Accepts,
		type IdentifierKind
	} from '#lib/utils/identifier.js';
	import {
		countryList,
		exampleOf,
		readStored,
		readTyped,
		startingCountry,
		type Country,
		type CountryCode
	} from '#lib/utils/phone.js';

	type Props = {
		label: string;
		/** The label over the box, or none: its words are then the placeholder (a number's
		    example where only a number is taken). */
		look?: 'default' | 'none';
		/** What is sent: a number in E.164 form (+996555123456), or the address as typed and
		    trimmed; "" while nothing is typed. */
		value: string;
		/** What the field reads the text as, null while it cannot tell. */
		kind?: IdentifierKind | null;
		/** Whether what is typed could be sent: a number of a length its country has, or a whole
		    address. */
		ready?: boolean;
		/** A number, an address, or either: the country button shows only for a number. */
		accepts?: Accepts;
		/** The countries the panel lets sign in, in its order; empty for every one. */
		countries?: readonly string[];
		/** The country a number starts on, where the panel picked one. */
		defaultCountry?: string;
		hint?: string;
		error?: string;
		disabled?: boolean;
		name?: string;
		/** Offers saved passkeys as the field is focused. */
		passkeys?: boolean;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		kind = $bindable(null),
		ready = $bindable(false),
		accepts = 'phone',
		countries = [],
		defaultCountry = '',
		hint,
		error,
		disabled = false,
		name = 'identifier',
		passkeys = false
	}: Props = $props();

	const t = useTranslator();
	const uid = $props.id();
	const inputId = `identifier-${uid}`;
	const noteId = `${inputId}-note`;
	const listId = `${inputId}-countries`;

	const list = $derived(countryList(t.language, countries));
	const single = $derived(list.length === 1);

	const stored = value.startsWith('+') ? readStored(value) : null;
	// svelte-ignore state_referenced_locally
	let country = $state<CountryCode>(
		stored && list.some((option) => option.code === stored.country)
			? stored.country
			: startingCountry(list, defaultCountry, t.language)
	);
	let text = $state(stored?.display ?? value);

	const reading = $derived(kindOf(text, accepts));
	const isNumber = $derived(reading === 'phone');
	const chosen = $derived(list.find((option) => option.code === country) ?? list[0]);
	const example = $derived(chosen ? exampleOf(chosen.code) : '');
	const placeholder = $derived(accepts === 'phone' ? example : look === 'none' ? label : undefined);
	const autocomplete: FullAutoFill = $derived(
		accepts === 'phone'
			? passkeys
				? 'tel-national webauthn'
				: 'tel-national'
			: passkeys
				? 'username webauthn'
				: 'username'
	);

	let open = $state(false);
	let search = $state('');
	let highlighted = $state(0);
	let box: HTMLDivElement | undefined = $state();
	let trigger: HTMLButtonElement | undefined = $state();
	let searchInput: HTMLInputElement | undefined = $state();
	let input: HTMLInputElement | undefined = $state();

	const matches = $derived.by(() => {
		const query = search.trim().toLowerCase().replace(/^\+/, '');
		if (query === '') return list;
		return list.filter(
			(option) =>
				option.name.toLowerCase().includes(query) ||
				option.code.toLowerCase() === query ||
				option.dial.slice(1).startsWith(query)
		);
	});

	// What is typed is read again whenever it, or the country, changes.
	$effect(() => {
		kind = reading;
		if (reading === 'phone') {
			const read = readTyped(text, country);
			value = read.e164;
			ready = read.possible;
		} else {
			value = text.trim();
			ready = reading === 'email' && looksLikeAddress(text);
		}
	});

	function update(typed: string) {
		if (kindOf(typed, accepts) !== 'phone') {
			// An address is left exactly as typed.
			text = typed;
			return;
		}
		const read = readTyped(typed, country);
		// A pasted +7 … names its own country, where that one may be chosen.
		if (read.country && read.country !== country) {
			if (list.some((option) => option.code === read.country)) country = read.country;
		}
		text = read.display;
	}

	function choose(option: Country) {
		country = option.code;
		close();
		update(text);
		void tick().then(() => input?.focus());
	}

	async function show() {
		if (disabled || single) return;
		open = true;
		search = '';
		highlighted = Math.max(
			matches.findIndex((option) => option.code === country),
			0
		);
		await tick();
		searchInput?.focus();
		scrollToHighlighted();
	}

	function close(returnFocus = false) {
		open = false;
		if (returnFocus) trigger?.focus();
	}

	function scrollToHighlighted() {
		document.getElementById(`${listId}-${highlighted}`)?.scrollIntoView({ block: 'nearest' });
	}

	function onSearchKey(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				highlighted = Math.min(highlighted + 1, matches.length - 1);
				scrollToHighlighted();
				break;
			case 'ArrowUp':
				event.preventDefault();
				highlighted = Math.max(highlighted - 1, 0);
				scrollToHighlighted();
				break;
			case 'Enter':
				event.preventDefault();
				if (matches[highlighted]) choose(matches[highlighted]);
				break;
			case 'Escape':
				event.preventDefault();
				close(true);
				break;
			case 'Tab':
				close();
				break;
		}
	}

	function onOutside(event: PointerEvent) {
		if (open && box && !box.contains(event.target as Node)) close();
	}
</script>

<svelte:document onpointerdown={onOutside} />

<div
	class="field-root"
	data-look={look === 'none' ? 'none' : undefined}
	data-invalid={error ? true : undefined}
	data-disabled={disabled || undefined}
>
	<div class="field-box" bind:this={box}>
		<label data-part="label" for={inputId}>{label}</label>

		<div class="identifier" data-open={open || undefined}>
			{#if isNumber}
				<button
					bind:this={trigger}
					type="button"
					class="country"
					aria-haspopup="listbox"
					aria-expanded={open}
					aria-controls={open ? listId : undefined}
					aria-label={chosen
						? t('phone.country_chosen', { country: chosen.name, dial: chosen.dial })
						: t('phone.country')}
					disabled={disabled || single}
					onclick={() => (open ? close(true) : show())}
				>
					<span class="flag" aria-hidden="true">{chosen?.flag}</span>
					<span class="dial">{chosen?.dial}</span>
					{#if !single}<i class="ri-arrow-down-s-line" aria-hidden="true"></i>{/if}
				</button>
			{/if}

			<input
				bind:this={input}
				id={inputId}
				data-part="input"
				data-number={isNumber || undefined}
				type={accepts === 'phone' ? 'tel' : 'text'}
				{name}
				{autocomplete}
				inputmode={accepts === 'phone' ? 'tel' : accepts === 'email' ? 'email' : undefined}
				autocapitalize="none"
				spellcheck={false}
				maxlength={LIMITS.identifier}
				{placeholder}
				value={text}
				{disabled}
				aria-invalid={error ? 'true' : undefined}
				aria-describedby={error || hint ? noteId : undefined}
				oninput={(event) => update(event.currentTarget.value)}
			/>
		</div>

		{#if open && isNumber}
			<div class="popup">
				<div class="search">
					<i class="ri-search-line" aria-hidden="true"></i>
					<input
						bind:this={searchInput}
						type="text"
						role="combobox"
						aria-label={t('phone.search')}
						aria-expanded="true"
						aria-controls={listId}
						aria-autocomplete="list"
						aria-activedescendant={matches[highlighted] ? `${listId}-${highlighted}` : undefined}
						placeholder={t('phone.search')}
						autocomplete="off"
						spellcheck={false}
						bind:value={search}
						oninput={() => (highlighted = 0)}
						onkeydown={onSearchKey}
					/>
				</div>

				<ul id={listId} role="listbox" aria-label={t('phone.country')}>
					{#each matches as option, index (option.code)}
						<li
							id="{listId}-{index}"
							role="option"
							aria-selected={option.code === country}
							data-highlighted={index === highlighted || undefined}
							onpointermove={() => (highlighted = index)}
							onclick={() => choose(option)}
							onkeydown={() => {}}
						>
							<span class="flag" aria-hidden="true">{option.flag}</span>
							<span class="name">{option.name}</span>
							<span class="code">{option.dial}</span>
							{#if option.code === country}<i class="ri-check-line tick" aria-hidden="true"
								></i>{/if}
						</li>
					{:else}
						<li class="none" role="presentation">{t('phone.no_country')}</li>
					{/each}
				</ul>
			</div>
		{/if}
	</div>

	{#if error}
		<p id={noteId} class="note" data-part="error-text">{error}</p>
	{:else if hint}
		<p id={noteId} class="note" data-part="helper-text">{hint}</p>
	{/if}
</div>

<style>
	/* VKUI's FormField with a slot before the value: the country button,
	   shown for a number, and the text share its border, which takes the
	   accent when either has focus. */
	.identifier {
		display: flex;
		align-items: stretch;
		height: var(--field-height);
		border: var(--vk-border-width) solid var(--vk-field-line);
		border-radius: var(--radius-field);
		background: var(--vk-field);
	}

	.identifier:hover {
		border-color: var(--vk-field-line-hover);
	}

	.identifier:focus-within,
	.identifier[data-open] {
		border-color: var(--vk-stroke-accent);
	}

	[data-invalid] .identifier {
		border-color: var(--vk-stroke-negative);
		background: var(--vk-danger-soft);
	}

	[data-disabled] .identifier {
		opacity: 0.52;
	}

	.country {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		gap: var(--space-1);
		margin: var(--nudge-4);
		padding: 0 var(--space-2);
		border: 0;
		border-radius: var(--radius-control-sm);
		background: transparent;
		color: var(--color-text);
		font-variant-numeric: tabular-nums;
		cursor: pointer;
	}

	.country:hover:not(:disabled) {
		background: var(--vk-neutral-hover);
	}

	.country:disabled {
		cursor: default;
	}

	.country:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 0;
	}

	.country i {
		color: var(--color-text-hint);
	}

	.flag {
		font-size: var(--font-size-lg);
		line-height: 1;
	}

	/* The text inside the shared box: no border or ring of its own. */
	.identifier [data-part='input'] {
		flex: 1;
		min-width: 0;
		height: auto;
		border: 0;
		background: transparent;
		box-shadow: none;
	}

	.identifier [data-part='input'][data-number] {
		padding-left: var(--space-1);
		font-variant-numeric: tabular-nums;
	}

	.identifier [data-part='input']:hover,
	.identifier [data-part='input']:focus {
		border: 0;
		background: transparent;
		box-shadow: none;
	}

	.popup {
		position: absolute;
		top: calc(100% + var(--space-1));
		right: 0;
		left: 0;
		z-index: 20;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		border: 1px solid var(--popover-border);
		border-radius: var(--radius-popover);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
		animation: drop var(--speed-slow) var(--ease-platform);
	}

	/* As VKUI's dropdowns: a short fade down from the field. */
	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(calc(-1 * var(--space-1)));
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.popup {
			animation: none;
		}
	}

	.search {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: 0 var(--space-3);
		border-bottom: 1px solid var(--popover-border);
		color: var(--color-text-hint);
	}

	.search input {
		flex: 1;
		min-width: 0;
		height: var(--field-height);
		border: 0;
		background: transparent;
		color: var(--color-text);
		outline: none;
	}

	ul {
		display: flex;
		flex-direction: column;
		max-height: 18rem;
		margin: 0;
		padding: 0;
		overflow-y: auto;
		list-style: none;
		overscroll-behavior: contain;
	}

	/* A country: VKUI's CustomSelectOption, as ui/Select's options: edge to
	   edge, 8 px by 12, its paragraph type, 44 high by touch and 36 with a
	   mouse. */
	li {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--field-height);
		padding: var(--space-2) var(--space-3);
		font: var(--font-body-lg);
		cursor: pointer;
		transition: background-color var(--speed-fast);
	}

	li[data-highlighted] {
		background: var(--popover-row-hover);
	}

	/* As VKUI marks a chosen option: only its tick, at the end, in the accent. */
	.tick {
		color: var(--vk-stroke-accent);
		font-size: var(--icon-md);
	}

	.name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.code {
		color: var(--color-text-hint);
		font-variant-numeric: tabular-nums;
	}

	.none {
		color: var(--color-text-hint);
		cursor: default;
	}

	.note {
		margin: 0;
		padding: var(--field-bottom-gap) 0 0;
		font: var(--font-caption);
	}
</style>
