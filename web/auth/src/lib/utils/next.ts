/**
 * The post-sign-in destination from `?next=`, accepted only if it stays on this site (no open
 * redirect). Browsers strip tabs and newlines and treat \ as /, so the value is parsed like a
 * browser would against a stand-in origin, and the parsed path is returned.
 */
export function safeNext(next: string | null, fallback = '/'): string {
	if (!next || !next.startsWith('/') || hasControlCharacter(next)) {
		return fallback;
	}

	const base = 'https://next.invalid';
	let parsed: URL;
	try {
		parsed = new URL(next, base);
	} catch {
		return fallback;
	}

	// Dot segments are resolved here (`/.//evil.example` is the path
	// `//evil.example`), and that path, sent as a Location, names another host.
	const path = `${parsed.pathname}${parsed.search}${parsed.hash}`;
	if (parsed.origin !== base || path.startsWith('//')) {
		return fallback;
	}

	return path;
}

function hasControlCharacter(value: string): boolean {
	for (let i = 0; i < value.length; i++) {
		const code = value.charCodeAt(i);
		if (code <= 0x1f || code === 0x7f) return true;
	}
	return false;
}
