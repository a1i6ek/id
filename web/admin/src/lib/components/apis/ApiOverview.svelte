<script lang="ts">
	import type { API } from '#lib/api/index.js';
	import { CodeBlock, Fact, Facts, Input } from '#lib/components/ui/index.js';
	import { formatDateTime } from '#lib/utils/format.js';
	import { lifetimeLabel } from './scopes';

	type Props = {
		api: API;
		onTab: (tab: string) => void;
	};

	let { api, onTab }: Props = $props();

	const defaults = $derived(api.scopes.filter((scope) => scope.is_default).length);

	const example = $derived(
		JSON.stringify(
			{
				header: { alg: api.signing_algorithm, typ: 'at+jwt', kid: '…' },
				payload: {
					iss: api.issuer,
					aud: api.identifier,
					sub: '<user id>',
					client_id: '<application client id>',
					scope: api.scopes
						.slice(0, 2)
						.map((scope) => scope.name)
						.join(' '),
					iat: 1767225600,
					exp: 1767225600 + (api.token_lifetime || 3600)
				}
			},
			null,
			2
		)
	);
</script>

<div class="overview">
	<div class="main">
		<section class="card" aria-labelledby="connection-title">
			<header>
				<h2 id="connection-title">Connection details</h2>
				<p>What the API's own code needs to validate the access tokens it receives.</p>
			</header>
			<div class="fields">
				<Input
					label="Audience (identifier)"
					value={api.identifier}
					readOnly
					copyable
					hint="Compare the token's aud claim with this."
				/>
				<Input
					label="Issuer"
					value={api.issuer}
					readOnly
					copyable
					hint="Compare the token's iss claim with this."
				/>
				<Input
					label="JWKS URI"
					icon="ri-key-2-line"
					value={api.jwks_uri}
					readOnly
					copyable
					hint="The public keys tokens are signed with. Published once token issuing is enabled."
				/>
			</div>
		</section>

		<section class="card" aria-labelledby="validating-title">
			<header>
				<h2 id="validating-title">Validating a token</h2>
				<p>Every request to the API should pass all of these before anything else runs.</p>
			</header>
			<ol class="checks">
				<li>
					<i class="ri-check-line" aria-hidden="true"></i>
					<span>
						The signature verifies with a key from the JWKS URI, and <code>alg</code> is
						<code>{api.signing_algorithm}</code>. Never accept <code>none</code> or HS256.
					</span>
				</li>
				<li>
					<i class="ri-check-line" aria-hidden="true"></i>
					<span><code>typ</code> is <code>at+jwt</code>, so an ID token is refused.</span>
				</li>
				<li>
					<i class="ri-check-line" aria-hidden="true"></i>
					<span><code>iss</code> is the issuer and <code>aud</code> contains the identifier.</span>
				</li>
				<li>
					<i class="ri-check-line" aria-hidden="true"></i>
					<span><code>exp</code> has not passed, allowing a minute of clock skew at most.</span>
				</li>
				<li>
					<i class="ri-check-line" aria-hidden="true"></i>
					<span><code>scope</code> contains the scope the endpoint needs.</span>
				</li>
			</ol>
			<p class="important">
				<strong>Important:</strong> the API must still enforce permissions. This server decides which
				scopes a token carries; only the API can check that the scope an endpoint needs is there, and
				that the user may act on the particular record.
			</p>
		</section>

		<section class="card" aria-labelledby="example-title">
			<header>
				<h2 id="example-title">Example access token</h2>
				<p>
					A decoded token for this API. The scope claim holds what the application is allowed and,
					with role-based access, what the user's roles grant.
				</p>
			</header>
			<CodeBlock code={example} copy="example token" />
		</section>
	</div>

	<aside>
		<Facts title="Details">
			<Fact label="Scopes" onclick={() => onTab('scopes')} action="Open its scopes">
				{api.scopes.length}{defaults > 0 ? ` · ${defaults} default` : ''}
			</Fact>
			<Fact
				label="Applications"
				onclick={() => onTab('applications')}
				action="Open the applications allowed it"
			>
				{api.application_count}
			</Fact>
			<Fact label="Roles granting it">{api.role_count}</Fact>
			<Fact label="Signing">{api.signing_algorithm}</Fact>
			<Fact label="Access token lifetime">
				{api.token_lifetime > 0 ? lifetimeLabel(api.token_lifetime) : "The application's"}
			</Fact>
			<Fact label="Refresh tokens">{api.allow_offline_access ? 'Allowed' : 'Off'}</Fact>
			<Fact label="Created">{formatDateTime(api.created_at)}</Fact>
		</Facts>
	</aside>
</div>

<style>
	.overview {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 20rem;
		align-items: start;
		gap: var(--space-5);
	}

	.main {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		min-width: 0;
	}

	aside {
		position: sticky;
		top: var(--space-4);
		min-width: 0;
	}

	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-4);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
	}

	.card header {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	h2 {
		font: var(--font-heading-sm);
		margin: 0;
	}

	.card p {
		font: var(--font-body);
		margin: 0;
		color: var(--color-text-hint);
	}

	.fields {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.checks {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
		font: var(--font-body);
	}

	.checks li {
		display: flex;
		gap: var(--space-2);
	}

	.checks i {
		flex-shrink: 0;
		color: var(--color-success);
	}

	code {
		font-family: var(--font-family-mono);
		font-size: 0.92em;
	}

	.card p.important {
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-box);
		background: var(--surface-info);
		color: var(--color-text);
	}

	@media (max-width: 72rem) {
		.overview {
			grid-template-columns: minmax(0, 1fr);
		}

		aside {
			position: static;
		}
	}
</style>
