import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const styles = new URL('./', import.meta.url);
const themesCss = readFileSync(new URL('themes.css', styles), 'utf8');
const stylesheets = readdirSync(styles).filter((file) => file.endsWith('.css'));

describe('the fonts', () => {
	it("are VKUI's: the system's own faces", () => {
		expect(themesCss).toContain(
			"--font-family-sans: -apple-system, system-ui, 'Helvetica Neue', Roboto, sans-serif;"
		);
		expect(themesCss).toMatch(/--font-family-mono:\s+ui-monospace,/);
	});

	it('are not shipped: no font file and no @font-face', () => {
		expect(existsSync(new URL('../assets/fonts/', import.meta.url))).toBe(false);
		for (const file of stylesheets) {
			expect(readFileSync(new URL(file, styles), 'utf8'), file).not.toContain('@font-face');
		}
	});
});
