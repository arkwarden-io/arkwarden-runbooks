// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

//go:build race

package main

import "time"

// The race detector makes the program several times slower.
const estateLimit = 3 * time.Minute
