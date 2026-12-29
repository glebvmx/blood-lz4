// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const maxIterations = 1 << 28

type binary struct {
	path, sha string
}

type runner struct {
	name, mode string
	binary
}

type launcher struct {
	taskset, cpu string
	env          []string
}

type measurement struct {
	ns, sink, allocations uint64
	hasAllocations        bool
}

func selectRunners(binDir, selection string) ([]runner, error) {
	var runners []runner
	binaries := make(map[string]binary)
	selected := make(map[string]bool)
	for _, selector := range strings.Split(selection, ",") {
		name, mode, withMode := strings.Cut(strings.TrimSpace(selector), "/")
		supportsStrict := name == "blood" || name == "rattle"
		if !supportsStrict && name != "godec" && name != "cdec" && name != "gopure" && name != "rustdec" {
			return nil, fmt.Errorf("unknown decoder %q", name)
		}
		modes := []string{"normal"}
		if supportsStrict {
			modes = append(modes, "strict")
		}
		if withMode {
			if mode != "normal" && !(supportsStrict && mode == "strict") {
				return nil, fmt.Errorf("unknown decoder mode %q", selector)
			}
			modes = []string{mode}
		}
		input, ok := binaries[name]
		if !ok {
			var err error
			input, err = inspectBinary(filepath.Join(binDir, name))
			if err != nil {
				return nil, err
			}
			binaries[name] = input
		}
		for _, mode := range modes {
			key := name + "/" + mode
			if !selected[key] {
				runners = append(runners, runner{name: name, mode: mode, binary: input})
				selected[key] = true
			}
		}
	}
	return runners, nil
}

func inspectBinary(path string) (binary, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return binary{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return binary{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return binary{}, err
	}
	if !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
		return binary{}, fmt.Errorf("runner %s is not executable", path)
	}
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return binary{}, err
	}
	return binary{path: path, sha: fmt.Sprintf("%x", digest.Sum(nil))}, nil
}

func (l launcher) invoke(ctx context.Context, r runner, args ...string) ([]byte, error) {
	deadline, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(deadline, l.taskset, append([]string{"-c", l.cpu, r.path}, args...)...)
	cmd.Env = l.env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	return output, nil
}

func (l launcher) verify(ctx context.Context, pair *trial, destination string, expected []byte) error {
	if err := os.Remove(destination); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, r := pair.fixture, pair.runner
	if _, err := l.invoke(ctx, r, "decode", r.mode, f.path, strconv.Itoa(f.size()), destination); err != nil {
		return err
	}
	actual, err := os.ReadFile(destination)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, expected) {
		return fmt.Errorf("decoded bytes differ (%d bytes, expected %d)", len(actual), len(expected))
	}
	return nil
}

func (l launcher) calibrate(ctx context.Context, pair *trial, batch time.Duration) (uint64, error) {
	// Choose a short first pilot using the decoded size so both short and long
	// matches avoid repeated process launches just to calibrate a single point.
	iterations := uint64(max(8, (64<<10)/pair.fixture.size()))
	target := uint64(batch.Nanoseconds())
	for {
		sample, err := l.measure(ctx, pair, iterations)
		if err != nil {
			return 0, err
		}
		if sample.ns >= target/16 || iterations == maxIterations {
			estimate := (iterations*target + sample.ns - 1) / sample.ns
			return min(max(estimate, 1), maxIterations), nil
		}
		iterations = min(iterations*8, maxIterations)
	}
}

func warmup(iterations uint64) uint64 {
	return max(3, iterations/4)
}

func (l launcher) measure(ctx context.Context, pair *trial, iterations uint64) (measurement, error) {
	f, r := pair.fixture, pair.runner
	output, err := l.invoke(ctx, r, "bench", r.mode, f.path, strconv.Itoa(f.size()),
		strconv.FormatUint(warmup(iterations), 10), strconv.FormatUint(iterations, 10))
	if err != nil {
		return measurement{}, err
	}
	fields := strings.Fields(string(output))
	if len(fields) != 3 && len(fields) != 4 {
		return measurement{}, fmt.Errorf("expected 3 or 4 benchmark fields, got %q", output)
	}
	var values [4]uint64
	for i, field := range fields {
		values[i], err = strconv.ParseUint(field, 10, 64)
		if err != nil {
			return measurement{}, fmt.Errorf("benchmark field %d: %w", i+1, err)
		}
	}
	if expected := f.sink(iterations); values[0] == 0 || values[1] != uint64(f.size()) || values[2] != expected {
		return measurement{}, fmt.Errorf("benchmark fields %v disagree with nonzero time, size %d and checksum %d", fields, f.size(), expected)
	}
	return measurement{ns: values[0], sink: values[2], allocations: values[3], hasAllocations: len(fields) == 4}, nil
}
