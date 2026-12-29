// Copyright 2026 Gleb Orlioglo (glebvmx)
// SPDX-License-Identifier: Apache-2.0

// Command check runs native raw LZ4 decoders against shared fixtures.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type decoder struct {
	name string
	path string
}

type result struct {
	ok   bool
	data []byte
}

type fixture struct {
	name  string
	block []byte

	// A nil output means reject. A non-nil empty slice means accept zero bytes.
	output []byte
	strict bool

	// Controls gate conforming cases they support. Their behavior on other
	// cases is observed, independently of the Blood and Rattle contract.
	conforming bool
	unknown    bool
	shortDst   bool
}

func main() {
	skipRattle := flag.Bool("skip-rattle", false, "run without the Rattle decoder")
	includeRust := flag.Bool("rust", false, "include bin/rustdec as a normal-mode control")
	trials := flag.Int("trials", 64, "number of reproducible generated inputs per property")
	seed := flag.Int64("seed", 71221, "property generator seed")
	flag.Parse()
	if *trials < 0 || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := check(*skipRattle, *includeRust, *trials, *seed); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func check(skipRattle, includeRust bool, trials int, seed int64) error {
	blood := decoder{"Blood", "bin/blood"}
	policies := []decoder{blood}
	if !skipRattle {
		policies = append(policies, decoder{"Rattle", "bin/rattle"})
	}
	controls := []decoder{{"Go", "bin/godec"}, {"C", "bin/cdec"}}
	const rustName = "Rust"
	if includeRust {
		controls = append(controls, decoder{rustName, "bin/rustdec"})
	}
	var names []string
	for _, d := range append(policies, controls...) {
		if _, err := os.Stat(d.path); err != nil {
			return fmt.Errorf("%s executable: %w", d.name, err)
		}
		names = append(names, d.name)
	}

	dir, err := os.MkdirTemp("", "blood-lz4-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	input := filepath.Join(dir, "block.lz4")
	output := filepath.Join(dir, "raw")
	cases := append(goldenFixtures(), boundaryFixtures()...)
	cases = append(cases, propertyFixtures(seed, trials)...)
	differences := 0
	rustExtraAccepts, rustExtraRejections := 0, 0
	for _, f := range cases {
		if err := os.WriteFile(input, f.block, 0o600); err != nil {
			return err
		}
		limit := len(f.output)
		if f.output == nil {
			limit = 4096
		}
		if f.unknown {
			// Arbitrary inputs have at most 64 bytes. Allow even an
			// extension byte of 255 per input byte plus token overhead.
			limit = 32768
		}
		if f.shortDst {
			if err := checkShortOutput(blood, f, input, output); err != nil {
				return err
			}
		}

		var baseline, strictBaseline result
		for i, d := range policies {
			normal, err := d.decode("normal", input, limit, output)
			if err != nil {
				return fixtureError(f, err)
			}
			strict, err := d.decode("strict", input, limit, output)
			if err != nil {
				return fixtureError(f, err)
			}
			if err := verifyPolicies(f, d, normal, strict); err != nil {
				return fixtureError(f, err)
			}
			if i == 0 {
				baseline = normal
				strictBaseline = strict
			} else if !same(normal, baseline) {
				return fixtureError(f, mismatch(d.name+" normal vs Blood", normal, baseline))
			} else if !same(strict, strictBaseline) {
				return fixtureError(f, mismatch(d.name+" strict vs Blood", strict, strictBaseline))
			}
		}
		for _, d := range controls {
			got, err := d.decode("normal", input, limit, output)
			if err != nil {
				return fixtureError(f, err)
			}
			if same(got, baseline) {
				continue
			}
			diff := mismatch(d.name+" vs Blood normal", got, baseline)
			// Rust must agree on the decoded bytes whenever both decoders
			// accept. A disagreement on acceptance can reflect policy.
			if f.conforming || (d.name == rustName && got.ok && baseline.ok) {
				return fixtureError(f, diff)
			}
			if d.name == rustName {
				if got.ok {
					rustExtraAccepts++
				} else {
					rustExtraRejections++
				}
			}
			fmt.Printf("Control difference %s: %v\n", f.name, diff)
			differences++
		}
	}
	nameList := strings.Join(names, ", ")
	if skipRattle {
		nameList += " (Rattle skipped)"
	}
	fmt.Printf("Checked %d fixtures with %s, seed %d, %d control differences\n",
		len(cases), nameList, seed, differences)
	if includeRust {
		fmt.Printf("Rust policy differences vs Blood normal: %d extra accepts, %d extra rejections\n",
			rustExtraAccepts, rustExtraRejections)
	}
	return nil
}

func verifyPolicies(f fixture, d decoder, normal, strict result) error {
	if strict.ok && !same(normal, strict) {
		return mismatch(d.name+" normal vs strict", normal, strict)
	}
	if f.unknown {
		return nil
	}
	wantNormal := result{ok: f.output != nil, data: f.output}
	if !same(normal, wantNormal) {
		return mismatch(d.name+" normal", normal, wantNormal)
	}
	wantStrict := result{ok: wantNormal.ok && f.strict, data: f.output}
	if !same(strict, wantStrict) {
		return mismatch(d.name+" strict", strict, wantStrict)
	}
	return nil
}

func checkShortOutput(blood decoder, f fixture, input, output string) error {
	for _, mode := range []string{"normal", "strict"} {
		got, err := blood.decode(mode, input, len(f.output)-1, output)
		if err != nil {
			return fixtureError(f, err)
		}
		if got.ok {
			return fixtureError(f, mismatch("Blood "+mode+" one byte short", got, result{}))
		}
	}
	return nil
}

func (d decoder) decode(mode, input string, limit int, output string) (result, error) {
	if err := os.Remove(output); err != nil && !errors.Is(err, os.ErrNotExist) {
		return result{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, d.path, "decode", mode, input, strconv.Itoa(limit), output)
	log, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	switch {
	case err == nil:
		data, err := os.ReadFile(output)
		if err != nil {
			return result{}, fmt.Errorf("%s %s output: %w", d.name, mode, err)
		}
		if len(data) > limit && d.name != "Rattle" {
			return result{}, fmt.Errorf("%s %s wrote %d bytes into a %d-byte window", d.name, mode, len(data), limit)
		}
		return result{ok: true, data: data}, nil
	case errors.As(err, &exit) && exit.ExitCode() == 2:
		if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
			return result{}, fmt.Errorf("%s %s left an output after rejecting the block", d.name, mode)
		}
		return result{}, nil
	default:
		return result{}, fmt.Errorf("%s %s exited unexpectedly (%w): %s", d.name, mode, err, log)
	}
}

func same(a, b result) bool {
	return a.ok == b.ok && (!a.ok || bytes.Equal(a.data, b.data))
}

func mismatch(what string, got, want result) error {
	return fmt.Errorf("%s returned %s, expected %s", what, describe(got), describe(want))
}

func describe(r result) string {
	if !r.ok {
		return "rejection"
	}
	return fmt.Sprintf("%d bytes [%s]", len(r.data), prefix(r.data))
}

func fixtureError(f fixture, err error) error {
	return fmt.Errorf("%s, block %d bytes [%s]: %w", f.name, len(f.block), prefix(f.block), err)
}

func prefix(data []byte) string {
	const limit = 32
	if len(data) <= limit {
		return fmt.Sprintf("%x", data)
	}
	return fmt.Sprintf("%x…", data[:limit])
}
