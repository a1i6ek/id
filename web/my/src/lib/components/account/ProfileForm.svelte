<script lang="ts">
	import { tick } from 'svelte';
	import { refreshAll } from '$app/navigation';
	import { account, type User } from '#lib/api/index.js';
	import { LIMITS } from '#lib/constants.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { notify } from '#lib/state/toast.svelte.js';
	import { Button, Cell, FieldRow, Form, Panel, TextField } from '../ui/index.js';
	import EmailChange from './EmailChange.svelte';

	type Props = {
		user: User;
		/** Whether the login flow lets people change their address themselves. */
		mayChangeEmail: boolean;
	};

	let { user, mayChangeEmail }: Props = $props();

	const t = useTranslator();

	let editing = $state(false);
	let changingEmail = $state(false);
	let firstName = $state('');
	let lastName = $state('');
	let saving = $state(false);

	const name = $derived(`${user.first_name} ${user.last_name}`.trim());
	const changed = $derived(
		firstName.trim() !== user.first_name || lastName.trim() !== user.last_name
	);

	// Each edit starts from the saved names, the cursor in the first.
	async function edit() {
		firstName = user.first_name;
		lastName = user.last_name;
		editing = true;
		await tick();
		document.querySelector<HTMLInputElement>('input[autocomplete="given-name"]')?.focus();
	}

	async function save() {
		if (!changed || saving) return;

		saving = true;

		try {
			await account.updateProfile({ first_name: firstName.trim(), last_name: lastName.trim() });
			notify.success(t('profile.saved'));
			editing = false;
			await refreshAll();
		} catch (err) {
			notify.error(messageOf(err, t));
		} finally {
			saving = false;
		}
	}
</script>

<!-- Read as VKUI's cells, each changed in place: the row's own button opens
     its fields under it, and only then does the card carry Save and Cancel. -->
<Form onsubmit={save}>
	<Panel
		id="personal"
		title={t('profile.personal_title')}
		description={t('profile.personal_description')}
		footer={editing ? actions : undefined}
		flush
	>
		<Cell
			icon="ri-user-line"
			label={t('profile.name')}
			after={editing ? undefined : editName}
			below={editing ? nameFields : undefined}
		>
			<span class={{ empty: name === '' }}>{name || t('profile.no_name')}</span>
		</Cell>

		{#if user.username}
			<Cell icon="ri-at-line" label={t('profile.username')} hint={t('profile.username_hint')}>
				{user.username}
			</Cell>
		{/if}
	</Panel>
</Form>

{#if user.phone || user.email}
	<Panel id="sign-in" title={t('profile.sign_in_title')} flush>
		{#if user.phone}
			<Cell icon="ri-smartphone-line" label={t('field.phone')} hint={t('profile.phone_hint')}>
				{user.phone}
			</Cell>
		{/if}

		{#if user.email}
			<Cell
				icon="ri-mail-line"
				label={t('field.email')}
				hint={mayChangeEmail ? t('account.email_change_body') : t('profile.email_hint')}
				after={mayChangeEmail && !changingEmail ? changeEmail : undefined}
				below={changingEmail ? emailForm : undefined}
			>
				{user.email}
			</Cell>
		{/if}
	</Panel>
{/if}

{#snippet nameFields()}
	<FieldRow>
		<TextField
			label={t('field.first_name')}
			bind:value={firstName}
			autocomplete="given-name"
			maxlength={LIMITS.name}
			disabled={saving}
		/>
		<TextField
			label={t('field.last_name')}
			bind:value={lastName}
			autocomplete="family-name"
			maxlength={LIMITS.name}
			disabled={saving}
		/>
	</FieldRow>
{/snippet}

{#snippet emailForm()}
	<EmailChange bind:open={changingEmail} />
{/snippet}

{#snippet editName()}
	<Button variant="soft" size="sm" icon="ri-pencil-line" onclick={edit}>
		{t('profile.edit')}
	</Button>
{/snippet}

{#snippet changeEmail()}
	<Button variant="soft" size="sm" onclick={() => (changingEmail = true)}>
		{t('account.email_change')}
	</Button>
{/snippet}

{#snippet actions()}
	<Button variant="subtle" disabled={saving} onclick={() => (editing = false)}>
		{t('action.cancel')}
	</Button>
	<Button type="submit" loading={saving} disabled={!changed}>
		{t('action.save_changes')}
	</Button>
{/snippet}

<style>
	.empty {
		color: var(--color-text-hint);
	}
</style>
