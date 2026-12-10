// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

const (
	manifestName = "manifest.json"
	manifestTool = "arkwarden-runbooks"
)

// manifest records what a run wrote: the tool version and the SHA-256 of every
// file, sorted by path. It holds nothing that differs from run to run, so it
// changes only when a document or the tool release does.
type manifest struct {
	Tool    string         `json:"tool"`
	Version string         `json:"version"`
	Files   []manifestFile `json:"files"`
}

type manifestFile struct {
	Path   string `json:"path"` // relative to the output directory, with forward slashes
	SHA256 string `json:"sha256"`
}

func newManifest(docs map[string][]byte) manifest {
	m := manifest{Tool: manifestTool, Version: version, Files: []manifestFile{}}
	for p, body := range docs {
		m.Files = append(m.Files, manifestFile{Path: p, SHA256: hashOf(body)})
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })
	return m
}

func (m manifest) encode() []byte {
	b, _ := json.MarshalIndent(m, "", "  ") // plain strings: cannot fail
	return append(b, '\n')
}

// openOutput opens the output directory as a root: every read, write and
// removal under it goes through the root, which refuses a path that leaves the
// directory by `..`, by an absolute path or by a symbolic link. With create the
// directory is made when it is missing; without, a missing directory is
// (nil, nil).
func openOutput(out string, create bool) (*os.Root, error) {
	if create {
		if err := os.MkdirAll(out, 0o750); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(out)
	if errors.Is(err, fs.ErrNotExist) && !create {
		return nil, nil
	}
	return root, err
}

// validManifestPath reports whether p is a clean, relative, forward-slash path
// of a file under the output directory.
func validManifestPath(p string) bool {
	return fs.ValidPath(p) && p != "." && p != manifestName && !strings.ContainsAny(p, "\\\x00")
}

// readManifest reads manifest.json from the output directory. A missing file
// is (nil, nil). manifest.json lives in the customer's repository, so a pull
// request can edit it: every path it lists is checked before it is used.
func readManifest(root *os.Root) (*manifest, error) {
	if root == nil {
		return nil, nil
	}
	raw, err := root.ReadFile(manifestName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("%s is not a manifest: %w", manifestName, err)
	}
	if m.Tool != manifestTool {
		return nil, fmt.Errorf("%s was not written by %s (its tool is %q); refusing to replace or trust it", manifestName, manifestTool, m.Tool)
	}
	for _, f := range m.Files {
		if !validManifestPath(f.Path) {
			return nil, fmt.Errorf("%s lists the path %q, which is not a clean relative path of a file under the output directory", manifestName, f.Path)
		}
	}
	return &m, nil
}

// writeOutput writes docs and the manifest under root, leaves files whose
// content is unchanged alone, and removes the files the previous manifest
// listed that this run no longer writes, but only while they still hold what
// the manifest recorded: a file someone edited is kept, and is returned in
// kept. Files the manifest does not list are never touched.
func writeOutput(root *os.Root, docs map[string][]byte, m manifest, prev *manifest) (kept []string, err error) {
	all := map[string][]byte{manifestName: m.encode()}
	for p, b := range docs {
		all[p] = b
	}
	names := make([]string, 0, len(all))
	for p := range all {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		if err := writeFile(root, p, all[p]); err != nil {
			return nil, err
		}
	}
	if prev == nil {
		return nil, nil
	}
	for _, f := range prev.Files {
		if _, wanted := docs[f.Path]; wanted {
			continue
		}
		body, err := root.ReadFile(f.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil || hashOf(body) != f.SHA256 {
			kept = append(kept, f.Path)
			continue
		}
		if err := root.Remove(f.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return kept, err
		}
		removeEmptyDirs(root, path.Dir(f.Path))
	}
	return kept, nil
}

// hashOf is the SHA-256 of a document with its line ends as LF. Git on Windows
// may check the documents out with CRLF; the generated text has LF, and the
// hash must not depend on how the file was checked out.
func hashOf(body []byte) string {
	sum := sha256.Sum256(bytes.ReplaceAll(body, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(sum[:])
}

func writeFile(root *os.Root, name string, body []byte) error {
	if old, err := root.ReadFile(name); err == nil && hashOf(old) == hashOf(body) {
		return nil
	}
	if err := root.MkdirAll(path.Dir(name), 0o750); err != nil {
		return err
	}
	return root.WriteFile(name, body, 0o644) //nolint:gosec // documents meant to be read and committed
}

// removeEmptyDirs removes dir, relative to root, and its parents below root,
// while they are empty.
func removeEmptyDirs(root *os.Root, dir string) {
	for dir != "." && dir != "" {
		if root.Remove(dir) != nil {
			return
		}
		dir = path.Dir(dir)
	}
}
