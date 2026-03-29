package docurl

import "fmt"

// Parse extracts the document ID from a Google Docs URL.
func Parse(rawURL string) (string, error) {
	_ = rawURL
	return "", fmt.Errorf("not implemented")
}
