// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRustRunnerSelection(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rustdec"), []byte("rustdec"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := selectRunners(dir, "rustdec,rustdec/normal")
	if err != nil || len(got) != 1 || got[0].name != "rustdec" || got[0].mode != "normal" {
		t.Fatalf("Rust selection: got %+v, err=%v", got, err)
	}
	if _, err := selectRunners(dir, "rustdec/strict"); err == nil {
		t.Fatal("accepted an unsupported Strict Rust mode")
	}
}
