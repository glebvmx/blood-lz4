// Copyright 2026 Gleb Orlioglo (glebvmx)
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"math/rand"
)

// The explicit vectors come from docs/API.md and ci/src/lib.rt at
// glebvmx/rattle-rnd v0.1.5 (5fdfae7de9def70c0ff9131015d52b8feb4e4057),
// Copyright 2026 Gleb Orlioglo, Apache-2.0.
func goldenFixtures() []fixture {
	cases := []fixture{
		{name: "golden/empty", block: []byte{0}, output: []byte{}, strict: true, conforming: true},
		{name: "golden/ignored-low-nibble", block: []byte("\x1fA"), output: []byte("A"), strict: true, conforming: true},
		{name: "golden/hello", block: []byte("\x50hello"), output: []byte("hello"), strict: true, conforming: true, shortDst: true},
		{
			name: "golden/strict-boundary-12", block: []byte("\x13A\x01\x00\x50BCDEF"),
			output: []byte("AAAAAAAABCDEF"), strict: true, conforming: true, shortDst: true,
		},
		{
			name: "golden/late-match-11", block: []byte("\x22AA\x01\x00\x50BCDEF"),
			output: []byte("AAAAAAAABCDEF"),
		},
		{
			name: "golden/final-four", block: []byte("\x14A\x01\x00\x40BCDE"),
			output: []byte("AAAAAAAAABCDE"),
		},
		{name: "golden/final-zero", block: []byte("\x10A\x01\x00\x00"), output: []byte("AAAAA")},
		{name: "golden/zero-offset", block: []byte("\x13A\x00\x00\x50BCDEF")},
		{name: "golden/missing-terminal-token", block: []byte("\x13A\x01\x00")},
		{name: "golden/no-token"},
		{name: "golden/offset-into-old-window", block: []byte("\x00\x01\x00")},
	}

	// Representative members of the pinned periodic_lanes family. Its
	// nonuniform dictionary detects a copy starting from the wrong phase.
	dictionary := ramp(65)
	for _, distance := range []int{1, 2, 3, 7, 15, 31, 32, 33, 63, 64, 65} {
		for _, count := range []int{7, 32, 33, 274} {
			block := matchSequence(nil, dictionary, distance, count)
			block = literals(block, []byte("tail!"), 15)
			data := append([]byte(nil), dictionary...)
			data = expand(data, distance, count)
			data = append(data, "tail!"...)
			cases = append(cases, fixture{
				name:  fmt.Sprintf("golden/periodic-lanes/%d/%d", distance, count),
				block: block, output: data, strict: true, conforming: true,
			})
		}
	}
	for _, tail := range []int{9, 10, 11} {
		// ci/src/lib.rt paired_input_and_output_limits, with the same data
		// and expected output, at exactly the decoded length here.
		block := matchSequence(nil, ramp(64), 64, 16)
		block = matchSequence(block, bytes.Repeat([]byte{'x'}, 14), 64, 32)
		block = matchSequence(block, nil, 32, 31)
		block = matchSequence(block, nil, 8, 15-tail)
		suffix := bytes.Repeat([]byte{'y'}, tail)
		block = literals(block, suffix, 0)
		data := append(ramp(64), ramp(16)...)
		data = append(data, bytes.Repeat([]byte{'x'}, 14)...)
		data = append(data, ramp(62)[30:]...)
		data = append(data, ramp(61)[30:]...)
		data = append(data, ramp(68 - tail)[53:]...)
		data = append(data, suffix...)
		cases = append(cases, fixture{
			name:  fmt.Sprintf("golden/paired-limits/%d", tail),
			block: block, output: data, strict: true, conforming: true,
		})
	}
	return cases
}

func boundaryFixtures() []fixture {
	cases := []fixture{
		{name: "malformed/missing-literal-extension", block: []byte{0xf0}},
		{name: "malformed/truncated-literal-extension", block: []byte{0xf0, 255}},
		{name: "malformed/truncated-literals", block: []byte{0x20, 'x'}},
		{name: "malformed/truncated-offset", block: []byte{0x10, 'x', 1}},
		{name: "malformed/distance-past-prefix", block: []byte{0x10, 'x', 2, 0, 0}},
		{name: "malformed/missing-match-extension", block: []byte{0x1f, 'x', 1, 0}},
		{name: "malformed/truncated-match-extension", block: []byte{0x1f, 'x', 1, 0, 255}},
	}
	ext := append([]byte{0xf0}, bytes.Repeat([]byte{255}, 4096)...)
	cases = append(cases, fixture{name: "malformed/long-literal-extension", block: append(ext, 0)})
	for _, n := range []int{1, 4, 5, 14, 15, 16, 269, 270, 271, 524, 525} {
		data := ramp(n)
		block := literals(nil, data, 0)
		cases = append(cases,
			fixture{
				name: fmt.Sprintf("boundary/literals/%d", n), block: block,
				output: data, strict: true, conforming: true, shortDst: true,
			},
			fixture{name: fmt.Sprintf("malformed/short-literals/%d", n), block: block[:len(block)-1]},
		)
	}
	for _, match := range []int{4, 6, 7, 8, 18, 19, 20, 273, 274, 275} {
		for _, tail := range []int{4, 5, 8} {
			strict := tail >= 5 && match+tail >= 12
			block := matchSequence(nil, []byte("abc"), 3, match)
			block = literals(block, ramp(tail), 0)
			data := append(expand([]byte("abc"), 3, match), ramp(tail)...)
			cases = append(cases, fixture{
				name:  fmt.Sprintf("boundary/strict-grid/%d/%d", match, tail),
				block: block, output: data, strict: strict, conforming: strict,
			})
		}
	}
	const maxDistance = 65535
	data := ramp(maxDistance)
	block := matchSequence(nil, data, maxDistance, 65)
	block = literals(block, []byte("tail!"), 0)
	want := append(expand(data, maxDistance, 65), "tail!"...)
	cases = append(cases, fixture{
		name: "boundary/max-distance", block: block, output: want,
		strict: true, conforming: true, shortDst: true,
	})
	return cases
}

func propertyFixtures(seed int64, trials int) []fixture {
	rng := rand.New(rand.NewSource(seed))
	var cases []fixture
	for i := 0; i < trials; i++ {
		name := fmt.Sprintf("property/%d/%d", seed, i)
		block, data, matchLength := generatedMatches(rng)
		tail := make([]byte, rng.Intn(32))
		rng.Read(tail)
		strict := len(tail) >= 5 && matchLength+len(tail) >= 12
		cases = append(cases,
			fixture{
				name: name + "/expansion", block: literals(bytes.Clone(block), tail, 0),
				output: append(data, tail...), strict: strict, conforming: strict,
				shortDst: i%8 == 0,
			},
			fixture{name: name + "/missing-terminal-token", block: block},
		)

		// Arbitrary input is compared against Rattle when available. Both
		// Blood modes must agree on bytes whenever strict accepts.
		if i%4 == 0 {
			raw := make([]byte, rng.Intn(65))
			rng.Read(raw)
			cases = append(cases, fixture{name: name + "/arbitrary", block: raw, unknown: true})
		}
	}
	return cases
}

// generatedMatches constructs sequences and their expected output together,
// without parsing the resulting encoding.
func generatedMatches(rng *rand.Rand) ([]byte, []byte, int) {
	var block, data []byte
	var matchLength int
	sequenceCount := 1 + rng.Intn(6)
	for i := 0; i < sequenceCount; i++ {
		litCount := rng.Intn(64)
		if i == 0 {
			litCount++
		}
		lit := make([]byte, litCount)
		rng.Read(lit)
		data = append(data, lit...)
		distance := 1 + rng.Intn(len(data))
		matchLength = 4 + rng.Intn(336)
		if rng.Intn(3) == 0 {
			matchLength = 4 + rng.Intn(4)
		}
		block = matchSequence(block, lit, distance, matchLength)
		data = expand(data, distance, matchLength)
	}
	return block, data, matchLength
}

func literals(block, data []byte, low byte) []byte {
	block = append(block, byte(min(len(data), 15))<<4|low)
	block = extension(block, len(data)-15)
	return append(block, data...)
}

func matchSequence(block, data []byte, distance, length int) []byte {
	block = literals(block, data, byte(min(length-4, 15)))
	block = append(block, byte(distance), byte(distance>>8))
	return extension(block, length-19)
}

func extension(block []byte, extra int) []byte {
	if extra < 0 {
		return block
	}
	for extra >= 255 {
		block = append(block, 255)
		extra -= 255
	}
	return append(block, byte(extra))
}

func expand(data []byte, distance, count int) []byte {
	start := len(data) - distance
	for i := 0; i < count; i++ {
		data = append(data, data[start+i%distance])
	}
	return data
}

func ramp(n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = byte(i)
	}
	return out
}
