import { createCipheriv, createDecipheriv, randomBytes } from 'node:crypto';

const KEY_BYTES = 32;
const NONCE_BYTES = 12;
const TAG_BYTES = 16;

/** The key a session is sealed with: 32 bytes, given as base64. */
export function readKey(encoded: string): Buffer {
	const key = Buffer.from(encoded, 'base64');
	if (key.length !== KEY_BYTES) {
		throw new Error('MY_SESSION_KEY must be 32 random bytes, base64 encoded');
	}
	return key;
}

/**
 * Seals a value with AES-256-GCM, bound to `purpose` (the cookie's name), so
 * a value sealed for one cookie never opens as another: base64url of nonce,
 * ciphertext and tag.
 */
export function seal(key: Buffer, purpose: string, value: unknown): string {
	const nonce = randomBytes(NONCE_BYTES);
	const cipher = createCipheriv('aes-256-gcm', key, nonce);
	cipher.setAAD(Buffer.from(purpose));
	const body = Buffer.concat([cipher.update(JSON.stringify(value), 'utf8'), cipher.final()]);
	return Buffer.concat([nonce, body, cipher.getAuthTag()]).toString('base64url');
}

/** What `seal` sealed for `purpose`, or null for anything else: altered, another key's, another cookie's. */
export function open<T>(key: Buffer, purpose: string, sealed: string | undefined): T | null {
	if (!sealed) return null;

	const raw = Buffer.from(sealed, 'base64url');
	if (raw.length <= NONCE_BYTES + TAG_BYTES) return null;

	try {
		const decipher = createDecipheriv('aes-256-gcm', key, raw.subarray(0, NONCE_BYTES));
		decipher.setAAD(Buffer.from(purpose));
		decipher.setAuthTag(raw.subarray(raw.length - TAG_BYTES));
		const body = Buffer.concat([
			decipher.update(raw.subarray(NONCE_BYTES, raw.length - TAG_BYTES)),
			decipher.final()
		]);
		return JSON.parse(body.toString('utf8')) as T;
	} catch {
		return null;
	}
}
