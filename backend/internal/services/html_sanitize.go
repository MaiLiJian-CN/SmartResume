package services

import "github.com/microcosm-cc/bluemonday"

var htmlPolicy = bluemonday.UGCPolicy()

// SanitizeHTML strips dangerous tags/attributes to prevent stored XSS.
// Frontend preview uses v-html, so server-side sanitization is required.
func SanitizeHTML(s string) string {
	if s == "" {
		return ""
	}
	return htmlPolicy.Sanitize(s)
}
