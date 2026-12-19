<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';
	import FieldBox, { type FieldLook } from './FieldBox.svelte';

	type Props = Omit<HTMLInputAttributes, 'value'> & {
		label: string;
		/** The label over the box, none (its words the placeholder) or floating inside it. */
		look?: FieldLook;
		value: string;
		hint?: string;
		error?: string;
	};

	let {
		label,
		look = 'default',
		value = $bindable(''),
		hint,
		error,
		id,
		placeholder,
		...input
	}: Props = $props();

	const uid = $props.id();
	const inputId = $derived(id ?? `field-${uid}`);
	const noteId = $derived(`${inputId}-note`);
	// Without a label its words are the placeholder; a floating one needs a placeholder
	// (a space at least) for the field to tell when it is empty.
	const shown = $derived(
		look === 'none'
			? (placeholder ?? label)
			: look === 'floating'
				? (placeholder ?? ' ')
				: placeholder
	);
</script>

<FieldBox
	for={inputId}
	{label}
	{look}
	{hint}
	{error}
	{noteId}
	invalid={Boolean(error)}
	disabled={Boolean(input.disabled)}
	readonly={Boolean(input.readonly)}
>
	<input
		id={inputId}
		data-part="input"
		bind:value
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={error || hint ? noteId : undefined}
		placeholder={shown}
		{...input}
	/>
</FieldBox>
