// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package facts

import (
	"regexp"
	"strings"
)

// credentialREs match the forms credentials are issued in, and text that hands
// one over.
var credentialREs = []*regexp.Regexp{
	regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY`),
	regexp.MustCompile(`\b(gh[pousr]_|github_pat_|glpat-|xox[abposr]-|sk_live_|rk_live_|sk-|tmpx_|npm_)[A-Za-z0-9_-]{16,}`),
	regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{30,}`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.`), // a JSON web token
	regexp.MustCompile(`(?i)hooks\.slack\.com/(services|workflows)/|webhook\.office\.com/|discord(app)?\.com/api/webhooks/`),
	regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^/\s:@]+:[^/\s@]+@`), // a password in a URL
	regexp.MustCompile(`(?i)[?&;](access_token|token|key|apikey|api_key|secret|sig|signature|password|pwd)=[^&\s]+`),
	regexp.MustCompile(`(?i)\b(password|passwd|pwd|secret|token|api[_ -]?key|accountkey|client[_ -]?secret|access[_ -]?key)\s*[:=]\s*\S+`),
}

var (
	urlRE = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://\S+`)
	// randomRE is a long unbroken run, as keys are; words, addresses and paths
	// have dots, hyphens or underscores in them.
	randomRE = regexp.MustCompile(`[A-Za-z0-9+]{32,}={0,2}|[A-Za-z0-9+/]{40,}={0,2}`)
)

// looksLikeCredential reports whether a value should not be copied into a
// committed document.
func looksLikeCredential(s string) bool {
	for _, re := range credentialREs {
		if re.MatchString(s) {
			return true
		}
	}
	// A URL's path often holds long ids, which are not credentials.
	for _, run := range randomRE.FindAllString(urlRE.ReplaceAllString(s, " "), -1) {
		if strings.ContainsAny(run, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && strings.ContainsAny(run, "abcdefghijklmnopqrstuvwxyz") &&
			strings.ContainsAny(run, "0123456789") {
			return true
		}
	}
	return false
}
