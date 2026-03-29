package auth

import "net/http"

// GetClient returns an authenticated HTTP client for the Google APIs.
// It loads a cached token or runs the OAuth2 flow if needed.
func GetClient(credJSON []byte, tokenPath string, logf func(string, ...any)) (*http.Client, error) {
	panic("not implemented")
}
