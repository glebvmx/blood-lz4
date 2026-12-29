// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRustRunnerIsOptInAndReported(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"blood", "rattle", "godec", "cdec", "rustdec"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	legacy, binaries, err := selectRunners(dir, "")
	if err != nil || len(legacy) != 6 || len(binaries) != 4 {
		t.Fatalf("default selection: got %d modes and %d binaries, err=%v", len(legacy), len(binaries), err)
	}
	runners, binaries, err := selectRunners(dir, "blood,rattle,godec,cdec,rustdec")
	if err != nil || len(runners) != 7 || len(binaries) != 5 {
		t.Fatalf("Rust selection: got %d modes and %d binaries, err=%v", len(runners), len(binaries), err)
	}
	var observations []sample
	for _, runner := range runners {
		observations = append(observations, sample{
			Decoder: runner.decoder, Mode: runner.mode, Workload: "zeroes", Bytes: 64, ElapsedNS: 100, Iterations: 1,
		})
	}
	rows := summarize(observations)
	if len(rows) != 7 || rows[6].decoder != "rustdec" || rows[6].mode != "normal" {
		t.Fatalf("unexpected summary rows: %+v", rows)
	}
	if got := optionalNumber(rows[6].allocPerBlock); got != "N/A" {
		t.Fatalf("Rust allocation display: got %s, want N/A", got)
	}
	if svg := plot(rows, "Throughput", true); !strings.Contains(svg, "rustdec/normal") {
		t.Fatal("plot omits the Rust series")
	}
}
