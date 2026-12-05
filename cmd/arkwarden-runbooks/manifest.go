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
	"path/filepath"
	"sort"
)

const manifestName = "manifest.json"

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
	m := manifest{Tool: "arkwarden-runbooks", Version: version, Files: []manifestFile{}}
	for p, body := range docs {
		sum := sha256.Sum256(body)
		m.Files = append(m.Files, manifestFile{Path: p, SHA256: hex.EncodeToString(sum[:])})
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })
	return m
}

func (m manifest) encode() []byte {
	b, _ := json.MarshalIndent(m, "", "  ") // plain strings: cannot fail
	return append(b, '\n')
}

// readManifest reads <out>/manifest.json. A missing file is (nil, nil).
func readManifest(out string) (*manifest, error) {
	raw, err := os.ReadFile(filepath.Join(out, manifestName)) //nolint:gosec // the output directory the user named
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("%s is not a manifest: %w", filepath.Join(out, manifestName), err)
	}
	for _, f := range m.Files {
		if !fs.ValidPath(f.Path) || f.Path == manifestName {
			return nil, fmt.Errorf("%s lists the path %q, which is not a file under the output directory", manifestName, f.Path)
		}
	}
	return &m, nil
}

// writeOutput writes docs and the manifest under out, leaves files whose
// content is unchanged alone, and removes the files the previous manifest
// listed that this run no longer writes. Files the manifest does not list are
// never touched.
func writeOutput(out string, docs map[string][]byte, m manifest, prev *manifest) error {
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
		if err := writeFile(filepath.Join(out, filepath.FromSlash(p)), all[p]); err != nil {
			return err
		}
	}
	if prev == nil {
		return nil
	}
	for _, f := range prev.Files {
		if _, kept := docs[f.Path]; kept {
			continue
		}
		full := filepath.Join(out, filepath.FromSlash(f.Path))
		if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		removeEmptyDirs(out, path.Dir(f.Path))
	}
	return nil
}

func writeFile(name string, body []byte) error {
	if old, err := os.ReadFile(name); err == nil && bytes.Equal(old, body) { //nolint:gosec // a path under the output directory
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	return os.WriteFile(name, body, 0o644) //nolint:gosec // documents meant to be read and committed
}

// removeEmptyDirs removes dir, relative to out, and its parents below out,
// while they are empty.
func removeEmptyDirs(out, dir string) {
	for dir != "." && dir != "" {
		if os.Remove(filepath.Join(out, filepath.FromSlash(dir))) != nil {
			return
		}
		dir = path.Dir(dir)
	}
}
