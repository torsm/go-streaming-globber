// Copyright 2026 Google LLC
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !darwin || !cgo

package glob

import (
	"os"
)

// readdirnames reads a batch of up to 100 directory entry names from d.
func readdirnames(d *os.File) ([]string, error) {
	return d.Readdirnames(100)
}
