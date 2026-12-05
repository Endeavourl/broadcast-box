export default function toBase64Utf8(input: string | null | undefined): string {
	const utf8Bytes = new TextEncoder().encode(input ?? "")
	const binary = Array.from(utf8Bytes).map(b => String.fromCharCode(b)).join('')

	return btoa(binary)
}

// Must match helpers.Base64TokenPrefix on the server. The server only decodes
// tokens carrying this prefix and uses any other token exactly as written.
const BASE64_TOKEN_PREFIX = "b64:"

// Build an Authorization header value for a token or stream key. The value is
// base64 encoded so that any UTF-8 stream key can be sent in a header.
export function toBearerAuthorization(token: string | null | undefined): string {
	return `Bearer ${BASE64_TOKEN_PREFIX}${toBase64Utf8(token)}`
}
