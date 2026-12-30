// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
)

// A module source can carry credentials, and it is copied into committed
// documents and error messages.

// hiddenSource stands for a source whose credentials cannot be told apart
// from the rest of it.
const hiddenSource = "(not printed)"

const redacted = "redacted"

// sourceParams are the query parameters of a module source that say which code
// is fetched. Any other one is removed: several of them hold keys.
var sourceParams = []string{"ref", "rev", "version", "depth", "archive", "checksum"}

// cleanSource returns a module source without credentials: no user info (but
// the user name of an SSH address), no query parameter outside sourceParams and
// no part that looks like a secret. A local path, and any source that has none
// of these, is returned unchanged. A long name in the host or path is not taken
// for a secret.
func cleanSource(source string) string {
	if isLocalSource(source) {
		return source
	}
	s, fragment, _ := strings.Cut(source, "#")
	s, query, hasQuery := strings.Cut(s, "?")

	// prefix is the forced getter and the scheme, such as "git::https://".
	prefix, scheme := "", ""
	if getter, after, ok := strings.Cut(s, "::"); ok && !strings.ContainsAny(getter, ":/@.") {
		prefix, s = getter+"::", after
	}
	if before, after, ok := strings.Cut(s, "://"); ok {
		scheme = strings.ToLower(before)
		prefix, s = prefix+before+"://", after
	}
	authority, path, hasPath := strings.Cut(s, "/")
	user, host := "", authority
	if at := strings.LastIndex(authority, "@"); at >= 0 {
		user, host = authority[:at], authority[at+1:]
	}
	// git@host:path, where the ":" starts a path and not a port.
	scp := scheme == "" && user == "git"
	if breaksURL(user, host, scp, path, query, fragment) {
		return hiddenSource
	}
	if user != "" {
		// ssh://git@host/path and git@host:path name the account to log in as.
		ssh := scheme == "ssh" || scheme == "" && strings.Contains(host, ":")
		if !ssh || strings.ContainsAny(user, ":@%") || looksSecret(user) {
			authority = host
		}
	}
	segments := []string{authority}
	if hasPath {
		segments = append(segments, strings.Split(path, "/")...)
	}
	for i, seg := range segments {
		text, err := url.PathUnescape(seg)
		if err != nil {
			text = seg
		}
		if secretRE.MatchString(text) || facts.IssuedCredential(text) {
			segments[i] = redacted
		}
	}
	out := prefix + strings.Join(segments, "/")
	if !hasQuery {
		return out
	}
	var kept []string
	for _, p := range queryParams(query) {
		key, value, _ := strings.Cut(p, "=")
		if !slices.Contains(sourceParams, key) {
			continue
		}
		// Version ids and checksums are long and random, and are not secrets.
		if key != "version" && key != "checksum" && looksSecret(value) {
			p = key + "=" + redacted
		}
		kept = append(kept, p)
	}
	if len(kept) > 0 {
		out += "?" + strings.Join(kept, "&")
	}
	return out
}

func queryParams(query string) []string {
	return strings.FieldsFunc(query, func(r rune) bool { return strings.ContainsRune("&;?", r) })
}

// hostAfterAt is an "@" with a host and a path after it, as in
// "?ref=Passw0rd@example.com/m.zip". A ref such as "module@1.2.0" has no path.
var hostAfterAt = regexp.MustCompile(`@[^@/]*[.:][^@/]*/`)

// breaksURL reports whether an "@" further on shows that what was read as the
// host, the path or the query is part of a password: one with an unescaped "#",
// "?" or "/" in it ends the host too early.
func breaksURL(user, host string, scp bool, path, query, fragment string) bool {
	if strings.Contains(fragment, "@") {
		return true
	}
	name, port, hasPort := strings.Cut(host, ":")
	numeric := hasPort && port != "" && strings.Trim(port, "0123456789") == ""
	// "user:S3cret?ref=..." reads as a host with a port that is no number.
	badPort := user == "" && hasPort && !numeric
	for _, p := range queryParams(query) {
		key, _, _ := strings.Cut(p, "=")
		// A "ref" or another value of sourceParams may hold an "@".
		if strings.Contains(p, "@") && (badPort || hostAfterAt.MatchString(p) || !slices.Contains(sourceParams, key) && !plainHost(user, host)) {
			return true
		}
	}
	return strings.Contains(path, "@") && !plainHost(user, host) && !harmlessAts(user, name, hasPort, numeric, scp, path)
}

// plainHost reports whether the authority is an ordinary host name, so that an
// "@" further on belongs to the source.
func plainHost(user, host string) bool {
	return (user == "" || user == "git") && strings.Contains(host, ".") && !strings.Contains(host, ":")
}

// harmlessAts reports whether every "@" in the path is one a module source has:
// a scope such as "/@acme" behind a port or "localhost", or a version such as
// "//mod@v2" in the folder after "//".
func harmlessAts(user, name string, hasPort, numeric, scp bool, path string) bool {
	if strings.Contains(user, ":") {
		return false
	}
	dotted := strings.Contains(name, ".")
	scoped := (user == "" || user == "git") && (scp || numeric || !hasPort && (dotted || name == "localhost"))
	folder := dotted && (!hasPort || scp)
	inFolder := false
	for i, seg := range strings.Split(path, "/") {
		// An empty segment after the first marks the "//" before a folder.
		inFolder = inFolder || seg == "" && i > 0
		if !strings.Contains(seg, "@") || folder && inFolder {
			continue
		}
		if !scoped || !strings.HasPrefix(seg, "@") || strings.ContainsAny(seg[1:], "@.:") {
			return false
		}
	}
	return true
}
