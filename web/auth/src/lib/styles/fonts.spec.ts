import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const styles = new URL('./', import.meta.url);
const fonts = new URL('../assets/fonts/', import.meta.url);

const fontsCss = readFileSync(new URL('fonts.css', styles), 'utf8');
const themesCss = readFileSync(new URL('themes.css', styles), 'utf8');

const faces = [...fontsCss.matchAll(/@font-face \{(.*?)\}/gs)].map(([, body]) => ({
	family: /font-family: '?([^';]+)'?;/.exec(body)?.[1],
	url: /url\('\.\.\/assets\/fonts\/([^']+)'\)/.exec(body)?.[1],
	body
}));

const shipped = readdirSync(fonts, { recursive: true, encoding: 'utf8' }).filter((file) =>
	file.endsWith('.woff2')
);

describe('the shipped fonts', () => {
	it('are Google Sans in three weights and italic, in four alphabets, and Google Sans Code in two weights, in Latin', () => {
		expect(faces.map((face) => face.family).sort()).toEqual([
			...Array(16).fill('Google Sans'),
			...Array(4).fill('Google Sans Code')
		]);
	});

	it.each(faces)('$url is shipped, swapped in and limited to its alphabet', (face) => {
		expect(face.url && existsSync(new URL(face.url, fonts))).toBe(true);
		expect(face.body).toContain('font-display: swap;');
		expect(face.body).toMatch(/unicode-range:\s+U\+/);
	});

	it('ships no file the stylesheet does not use', () => {
		expect(shipped.sort()).toEqual(faces.map((face) => face.url).sort());
	});

	it('ships each family with its licence', () => {
		for (const folder of new Set(shipped.map((file) => file.split('/')[0]))) {
			expect(existsSync(new URL(`${folder}/OFL.txt`, fonts)), folder).toBe(true);
		}
	});

	it('sets text and code in those faces, the system ones only standing in', () => {
		expect(themesCss).toMatch(
			/--font-family-sans: 'Google Sans', var\(--font-family-system-sans\);/
		);
		expect(themesCss).toMatch(
			/--font-family-mono: 'Google Sans Code', var\(--font-family-system-mono\);/
		);
	});
});
