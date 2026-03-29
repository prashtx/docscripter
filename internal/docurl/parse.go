package docurl

import (
	"fmt"
	"regexp"
)

var docIDPattern = regexp.MustCompile(`docs\.google\.com/document/d/([a-zA-Z0-9_-]+)`)

// Parse extracts the document ID from a Google Docs URL.
// Accepts URLs like:
//
//	https://docs.google.com/document/d/1AbC_dEf/edit
//	https://docs.google.com/document/d/1AbC_dEf/edit#heading=h.xyz
//	docs.google.com/document/d/1AbC_dEf
//
// Also accepts a bare document ID (no slashes).
func Parse(rawURL string) (string, error) {
	if rawURL == "" {
		return "", fmt.Errorf("empty URL")
	}

	matches := docIDPattern.FindStringSubmatch(rawURL)
	if len(matches) >= 2 {
		return matches[1], nil
	}

	if isBareID(rawURL) {
		return rawURL, nil
	}

	return "", fmt.Errorf("cannot extract document ID from %q\nExpected a Google Docs URL like: https://docs.google.com/document/d/<ID>/edit", rawURL)
}

func isBareID(s string) bool {
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return false
		}
	}
	return len(s) > 0
}
