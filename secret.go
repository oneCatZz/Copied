package main

import (
	"regexp"
	"slices"
	"strings"
)

// secretRules find keys, tokens and passwords in text. Each hides its
// last group, or the whole match without one; the first keep bytes stay
// readable, to tell which key it is. An earlier rule wins where matches
// overlap, so the more specific ones go first.
var secretRules = []struct {
	pattern *regexp.Regexp
	keep    int
}{
	{regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----\s*([\s\S]+?)\s*-----END [A-Z ]*PRIVATE KEY-----`), 0},
	{regexp.MustCompile(`\b(?:sk-(?:ant-|proj-)?[A-Za-z0-9_-]{20,}|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|xox[abprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{35}|(?:AKIA|ASIA)[0-9A-Z]{16})\b`), 6},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`), 3},
	{regexp.MustCompile(`(?i)\bbearer\s+([A-Za-z0-9._~+/-]{16,}=*)`), 0},
	// The password of a connection string, as in mysql://user:password@host.
	{regexp.MustCompile(`\b[a-zA-Z][a-zA-Z0-9+.-]*://[^\s:/@]+:([^\s@/]+)@`), 0},
	// A value given to a key named as a secret, as in API_KEY=… or "password": "…".
	{regexp.MustCompile(`(?i)(?:password|passwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)["']?\s*[:=]\s*["']?([^\s"',;]{6,})`), 0},
}

const secretMask = "••••••••"

// maskSecrets hides the secrets in text. It reports whether there were any.
func maskSecrets(text string) (string, bool) {
	type span struct{ start, end, keep int }
	var spans []span
	for _, rule := range secretRules {
		for _, m := range rule.pattern.FindAllStringSubmatchIndex(text, -1) {
			start, end := m[0], m[1]
			if n := len(m); n > 2 && m[n-2] >= 0 {
				start, end = m[n-2], m[n-1]
			}
			if slices.ContainsFunc(spans, func(s span) bool { return start < s.end && s.start < end }) {
				continue
			}
			spans = append(spans, span{start, end, rule.keep})
		}
	}
	if len(spans) == 0 {
		return text, false
	}
	slices.SortFunc(spans, func(a, b span) int { return a.start - b.start })
	var b strings.Builder
	b.Grow(len(text))
	at := 0
	for _, s := range spans {
		// The bytes kept are ASCII, as every rule that keeps any matches.
		keep := min(s.keep, (s.end-s.start)/2)
		b.WriteString(text[at : s.start+keep])
		b.WriteString(secretMask)
		at = s.end
	}
	b.WriteString(text[at:])
	return b.String(), true
}

// shown is the preview body to show and its text: with its secrets
// masked, unless reveal, as the pointer is over it. text is what the
// preview shows otherwise, the start of the clip until the rest is read.
func (p *clipPreview) shown(text string, reveal bool) (*previewBody, string) {
	switch {
	case reveal:
	case !p.loaded:
		masked, _ := maskSecrets(text)
		return &p.previewBody, masked
	case p.masked != nil:
		return p.masked, p.masked.text
	}
	return &p.previewBody, text
}
