import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const styles = new URL('./', import.meta.url);
const fonts = new URL('../assets/fonts/', import.meta.url);

const fontsCss = readFileSync(new URL('fonts.css', styles), 'utf8');
const themesCss = readFileSync(new URL('themes.css', styles), 'utf8');

const faces = [...fontsCss.matchAll(/@font-face \{(.*?)\}/gs)].map(([, body]) => ({
	family: /font-family: '?([^';]+)'?;/.exec(body)?.[1],
	weight: /font-weight: (\d+);/.exec(body)?.[1],
	url: /url\('\.\.\/assets\/fonts\/([^']+)'\)/.exec(body)?.[1],
	body
}));

const shipped = readdirSync(fonts, { recursive: true, encoding: 'utf8' }).filter((file) =>
	file.endsWith('.woff2')
);

describe('the shipped fonts', () => {
	it('are Inter in three weights, in four alphabets', () => {
		expect(faces.map((face) => face.family)).toEqual(Array(12).fill('Inter'));
		expect([...new Set(faces.map((face) => face.weight))].sort()).toEqual(['400', '500', '600']);
	});

	it.each(faces)('$url is shipped, swapped in and limited to its alphabet', (face) => {
		expect(face.url && existsSync(new URL(face.url, fonts))).toBe(true);
		expect(face.body).toContain('font-display: swap;');
		expect(face.body).toMatch(/unicode-range:\s+U\+/);
	});

	it('ships no file the stylesheet does not use, and its licence', () => {
		expect(shipped.sort()).toEqual(faces.map((face) => face.url).sort());
		expect(existsSync(new URL('inter/OFL.txt', fonts))).toBe(true);
	});

	it("set the text in Inter, the system's faces behind it", () => {
		expect(themesCss).toMatch(/--font-family-sans:\s+Inter, -apple-system, system-ui,/);
		expect(themesCss).toMatch(/--font-family-mono:\s+ui-monospace,/);
	});

	it('are declared only in fonts.css', () => {
		for (const file of readdirSync(styles).filter((name) => name.endsWith('.css'))) {
			if (file === 'fonts.css') continue;
			expect(readFileSync(new URL(file, styles), 'utf8'), file).not.toContain('@font-face');
		}
	});
});
