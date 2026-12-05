package helpers

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Base64TokenPrefix marks a bearer token as base64 encoded UTF-8. Clients use it
// to send stream keys with characters that HTTP headers cannot carry directly.
// Tokens without the prefix are used exactly as written, so a plain token that
// happens to be valid base64 (such as "endy") is never decoded.
const Base64TokenPrefix = "b64:"

var plainTokenRegexp = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Resolve Bearer token.
// Plain tokens may contain letters, digits, dash and underscore, and spaces are
// turned into underscores. Tokens prefixed with Base64TokenPrefix are decoded
// first, which allows any UTF-8 stream key.
func ResolveBearerToken(authHeader string) (result string) {
	const bearerPrefix = "Bearer "

	auth, ok := strings.CutPrefix(authHeader, bearerPrefix)
	if !ok {
		return ""
	}

	auth = strings.TrimSpace(auth)

	if encoded, isEncoded := strings.CutPrefix(auth, Base64TokenPrefix); isEncoded {
		decoded, err := getBase64String(encoded)
		if err != nil {
			return ""
		}

		return strings.ReplaceAll(strings.TrimSpace(decoded), " ", "_")
	}

	auth = strings.ReplaceAll(auth, " ", "_")
	if plainTokenRegexp.MatchString(auth) {
		return auth
	}

	return ""
}

// Decode a base64 encoded UTF-8 string
func getBase64String(token string) (result string, err error) {
	if !regexp.MustCompile(`^[A-Za-z0-9+/]+={0,2}$`).MatchString(token) {
		return "", fmt.Errorf("string is not valid base64")
	}

	output, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return "", err
	}

	if !utf8.Valid(output) {
		return "", fmt.Errorf("decoded string is not valid UTF-8")
	}

	return string(output), nil
}
