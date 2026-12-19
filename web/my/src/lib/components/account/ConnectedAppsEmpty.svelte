<script lang="ts">
	import { useTranslator } from '#lib/i18n/index.js';

	const t = useTranslator();
</script>

<!-- No application holds the person's sign-in: three app tiles fanned out
     over a soft circle, a link badge among them, then what would fill the
     page. Drawn with the palette alone, so it follows the theme. -->
<section class="empty" aria-labelledby="apps-empty">
	<div class="art" aria-hidden="true">
		<span class="halo"></span>
		<span class="tile left"><i class="ri-shopping-bag-3-line"></i></span>
		<span class="tile right"><i class="ri-music-2-line"></i></span>
		<span class="tile middle"><i class="ri-gamepad-line"></i></span>
		<span class="badge"><i class="ri-links-line"></i></span>
	</div>

	<h2 id="apps-empty">{t('apps.empty')}</h2>
	<p>{t('apps.empty_body')}</p>
</section>

<style>
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: var(--space-6) var(--space-5) var(--space-6);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
		text-align: center;
	}

	.art {
		position: relative;
		width: 10rem;
		height: 7rem;
		margin-bottom: var(--space-4);
	}

	.halo {
		position: absolute;
		top: 0;
		left: 50%;
		width: 7rem;
		height: 7rem;
		margin-left: -3.5rem;
		border-radius: var(--radius-round);
		background: var(--nav-current);
	}

	.tile {
		position: absolute;
		top: var(--space-4);
		left: 50%;
		display: grid;
		place-items: center;
		width: 3.5rem;
		height: 3.5rem;
		margin-left: -1.75rem;
		border-radius: var(--radius-xl);
		background: var(--color-surface);
		box-shadow: var(--shadow-md);
		color: var(--color-text-hint);
		font-size: var(--icon-xl);
		transition: transform var(--speed) ease-out;
	}

	.left {
		transform: translateX(-2.6rem) rotate(-14deg);
	}

	.right {
		transform: translateX(2.6rem) rotate(14deg);
	}

	.middle {
		top: var(--space-2);
		background: var(--logo-mark);
		color: var(--logo-mark-letter);
	}

	.badge {
		position: absolute;
		right: var(--space-5);
		bottom: var(--space-1);
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		border: var(--nudge-2) solid var(--color-surface);
		border-radius: var(--radius-round);
		background: var(--color-success);
		color: var(--logo-mark-letter);
		font-size: var(--icon-lg);
	}

	/* A little play when pointed at: the tiles fan wider. */
	.empty:hover .left {
		transform: translateX(-3rem) rotate(-20deg);
	}

	.empty:hover .right {
		transform: translateX(3rem) rotate(20deg);
	}

	@media (prefers-reduced-motion: reduce) {
		.tile {
			transition: none;
		}
	}

	h2 {
		margin: 0;
		font: var(--font-heading-md);
	}

	p {
		max-width: 26rem;
		margin: var(--space-2) 0 0;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}
</style>
