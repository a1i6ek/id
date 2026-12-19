<script module lang="ts">
	// What is uploaded: a square, the size the largest avatar draws twice
	// over, as a JPEG small enough for any limit.
	const SIDE = 256;
	const QUALITY = 0.9;

	/** A picture of any kind the browser opens, cropped to its centre's square and scaled, as a
	    JPEG in base64; null for a file the browser cannot open as one. */
	export async function squareJpeg(file: Blob): Promise<string | null> {
		let bitmap: ImageBitmap;
		try {
			bitmap = await createImageBitmap(file);
		} catch {
			return null;
		}

		const side = Math.min(bitmap.width, bitmap.height);
		const canvas = document.createElement('canvas');
		canvas.width = SIDE;
		canvas.height = SIDE;
		const context = canvas.getContext('2d');
		if (!context) return null;

		// A JPEG has no transparency: what was see-through is white.
		context.fillStyle = '#fff';
		context.fillRect(0, 0, SIDE, SIDE);
		context.drawImage(
			bitmap,
			(bitmap.width - side) / 2,
			(bitmap.height - side) / 2,
			side,
			side,
			0,
			0,
			SIDE,
			SIDE
		);
		bitmap.close();

		const url = canvas.toDataURL('image/jpeg', QUALITY);
		return url.slice(url.indexOf(',') + 1);
	}
</script>

<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { account, type User } from '#lib/api/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { Avatar, Menu, Spinner, type MenuItem } from '../ui/index.js';

	type Props = { user: User };

	let { user }: Props = $props();

	const t = useTranslator();

	let input = $state<HTMLInputElement>();
	let busy = $state(false);

	const items = $derived<MenuItem[]>([
		{
			label: user.avatar ? t('profile.avatar_change') : t('profile.avatar_upload'),
			icon: 'ri-image-add-line',
			onselect: () => input?.click()
		},
		...(user.avatar
			? [
					{
						label: t('profile.avatar_remove'),
						icon: 'ri-delete-bin-line',
						danger: true,
						onselect: remove
					}
				]
			: [])
	]);

	async function upload(event: Event) {
		const file = (event.currentTarget as HTMLInputElement).files?.[0];
		// The same file can be picked again after a failure.
		if (input) input.value = '';
		if (!file || busy) return;

		busy = true;
		try {
			const data = await squareJpeg(file);
			if (!data) {
				notify.error(t('profile.avatar_unreadable'));
				return;
			}
			await account.setAvatar(data);
			await refreshAll();
			notify.success(t('profile.avatar_saved'));
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (busy) return;

		busy = true;
		try {
			await account.removeAvatar();
			await refreshAll();
			notify.success(t('profile.avatar_removed'));
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			busy = false;
		}
	}
</script>

<!-- The profile's avatar, which opens what can be done with it: upload a
     picture (any the browser opens, sent as a square JPEG) or remove it. A
     camera button on its corner, and a veil over it when pointed at, say
     it can be changed. -->
<div class="editor">
	<Menu {items} label={t('profile.avatar_label')} {busy} align="start" bare>
		{#snippet button()}
			<span class="picture" data-busy={busy || undefined}>
				<Avatar {user} size="xl" />
				<span class="veil" aria-hidden="true">
					{#if busy}
						<Spinner />
					{:else}
						<i class="ri-camera-fill"></i>
					{/if}
				</span>
				<span class="edit" aria-hidden="true"><i class="ri-camera-fill"></i></span>
			</span>
		{/snippet}
	</Menu>
	<input
		bind:this={input}
		class="file"
		type="file"
		accept="image/png, image/jpeg, image/webp, image/heic, image/gif"
		tabindex="-1"
		aria-hidden="true"
		onchange={upload}
	/>
</div>

<style>
	.editor {
		display: flex;
		flex-shrink: 0;
	}

	.picture {
		position: relative;
		display: block;
		border-radius: var(--radius-round);
	}

	/* Over the picture when it is pointed at, open or busy: a dark veil
	   with a camera, as VK's own profile has. */
	.veil {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		border-radius: var(--radius-round);
		background: var(--color-overlay);
		color: var(--vk-on-accent);
		font-size: var(--icon-lg);
		opacity: 0;
		transition: opacity var(--speed);
	}

	.editor :global(.trigger:hover .veil),
	.editor :global(.menu[data-open] .veil),
	.picture[data-busy] .veil {
		opacity: 1;
	}

	/* The small round button on its corner, on the card's surface. */
	.edit {
		position: absolute;
		inset: auto calc(var(--nudge-2) * -1) calc(var(--nudge-2) * -1) auto;
		display: grid;
		place-items: center;
		width: var(--field-icon-sm);
		height: var(--field-icon-sm);
		border: var(--nudge-2) solid var(--color-surface);
		border-radius: var(--radius-round);
		background: var(--color-primary);
		color: var(--color-primary-text);
		font-size: var(--font-size-xs);
		box-sizing: content-box;
	}

	.file {
		display: none;
	}
</style>
