<script module lang="ts">
	/** How the label is shown: over the box, not at all (its words the placeholder), or inside
	    the box, rising as it is filled. */
	export type FieldLook = 'default' | 'none' | 'floating';
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		/** The control's id, which the label names. */
		for: string;
		label: string;
		look?: FieldLook;
		invalid?: boolean;
		disabled?: boolean;
		readonly?: boolean;
		/** Said under the box: an error, or else a hint. */
		error?: string;
		hint?: string;
		/** The id of what is said under the box, for aria-describedby. */
		noteId?: string;
		/** The control: an input wearing data-part="input". */
		children: Snippet;
		/** Inside the box at its right end, such as a password's eye. */
		end?: Snippet;
		/** Under the box, after the note, such as a "forgot password?" link. */
		after?: Snippet;
	};

	let {
		for: control,
		label,
		look = 'default',
		invalid = false,
		disabled = false,
		readonly = false,
		error,
		hint,
		noteId,
		children,
		end,
		after
	}: Props = $props();
</script>

<!-- The same markup and state attributes Ark gives the panel's fields, so
     components.css draws both apps' fields alike, with no script beyond the
     input itself. -->
<div
	class="field-root"
	data-look={look === 'default' ? undefined : look}
	data-invalid={invalid || undefined}
	data-disabled={disabled || undefined}
	data-readonly={readonly || undefined}
>
	<div class="field-box">
		<label data-part="label" for={control}>{label}</label>
		{@render children()}
		{@render end?.()}
	</div>

	{#if error || hint || after}
		<div class="under">
			{#if error}
				<p id={noteId} data-part="error-text">{error}</p>
			{:else if hint}
				<p id={noteId} data-part="helper-text">{hint}</p>
			{/if}
			{@render after?.()}
		</div>
	{/if}
</div>

<style>
	/* The note and what follows it share the line under the box. */
	.under {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-2);
	}

	/* A link beside the bottom text (Forgot password?) is VKUI's
	   Footnote too, on the text's line. */
	.under > :global(a) {
		margin-left: auto;
		padding-top: var(--field-bottom-gap);
		font: var(--font-caption);
		white-space: nowrap;
	}
</style>
