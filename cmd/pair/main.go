// Command pair measures interleaved pairs of decoder processes.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glebvmx/blood-lz4/internal/corpus"
	"github.com/pierrec/lz4/v4"
)

const maxIterations = 1 << 28

type config struct {
	a, b, blocks, out, mode, sizes, kinds string
	cpu, samples                          int
	batch                                 time.Duration
	warm                                  bool
}

type executable struct {
	path  string
	label string
	sha   string
}

type fixture struct {
	kind       string
	size       int
	packedSize int
	packedSHA  string
	rawSHA     string
}

type batch struct {
	warmup, iterations, elapsed, sink uint64
	allocations                       string
}

func (b batch) latency() float64 {
	return float64(b.elapsed) / float64(b.iterations)
}

type observation struct {
	repeat int
	first  string
	a, b   batch
}

type caseResult struct {
	fixture
	pairs []observation
}

type launcher struct {
	taskset string
	cpu     int
	mode    string
}

func main() {
	var cfg config
	flag.StringVar(&cfg.a, "a", "", "baseline runner path")
	flag.StringVar(&cfg.b, "b", "", "candidate runner path")
	flag.StringVar(&cfg.blocks, "blocks", "", "directory of verified raw LZ4 blocks")
	flag.StringVar(&cfg.out, "out", "", "new output directory")
	flag.IntVar(&cfg.cpu, "cpu", -1, "logical Linux CPU for both runners")
	flag.IntVar(&cfg.samples, "samples", 30, "number of independent pairs per block, at least 6 for a 95% interval")
	flag.DurationVar(&cfg.batch, "batch", 6*time.Millisecond, "target time for each warmed batch")
	flag.StringVar(&cfg.mode, "mode", "normal", "decoder mode passed to both runners")
	flag.StringVar(&cfg.sizes, "sizes", "1048576", "comma-separated decompressed block sizes in bytes")
	flag.StringVar(&cfg.kinds, "kinds", "repetitive,silesia,logs,json", "comma-separated workload names")
	flag.BoolVar(&cfg.warm, "warm", true, "warm each runner, or time the first decode call in a fresh process")
	flag.Parse()
	if cfg.a == "" || cfg.b == "" || cfg.blocks == "" || cfg.out == "" || cfg.mode == "" ||
		cfg.cpu < 0 || cfg.samples < 6 || flag.NArg() != 0 || (cfg.warm && cfg.batch <= 0) {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cfg config) error {
	if runtime.GOOS != "linux" {
		return errors.New("paired measurements require Linux taskset")
	}
	kinds, sizes, err := matrix(cfg.kinds, cfg.sizes)
	if err != nil {
		return err
	}
	a, err := openExecutable(cfg.a)
	if err != nil {
		return fmt.Errorf("runner A: %w", err)
	}
	b, err := openExecutable(cfg.b)
	if err != nil {
		return fmt.Errorf("runner B: %w", err)
	}
	taskset, err := exec.LookPath("taskset")
	if err != nil {
		return err
	}
	if output, err := exec.Command(taskset, "-c", strconv.Itoa(cfg.cpu), "true").CombinedOutput(); err != nil {
		return fmt.Errorf("CPU affinity: %w: %s", err, bytes.TrimSpace(output))
	}
	if _, err := os.Lstat(cfg.out); err == nil {
		return fmt.Errorf("output directory %s already exists", cfg.out)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	work, err := os.MkdirTemp("", "blood-lz4-pair-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	driver := launcher{taskset, cfg.cpu, cfg.mode}
	random := rand.New(rand.NewPCG(corpus.Seed, orderStream))
	var results []caseResult
	for _, kind := range kinds {
		for _, size := range sizes {
			input := fmt.Sprintf("%s-%d.lz4", kind, size)
			fmt.Fprintln(os.Stderr, input)
			row, err := measure(cfg, driver, random, a, b, filepath.Join(cfg.blocks, input), work, kind, size)
			if err != nil {
				return fmt.Errorf("%s: %w", input, err)
			}
			results = append(results, row)
		}
	}
	for _, runner := range []executable{a, b} {
		current, err := openExecutable(runner.path)
		if err != nil {
			return err
		}
		if current.sha != runner.sha {
			return fmt.Errorf("runner changed during measurements: %s", runner.label)
		}
	}
	return writeReports(cfg, a, b, results)
}

func matrix(kindList, sizeList string) ([]string, []int, error) {
	var kinds []string
	for _, item := range strings.Split(kindList, ",") {
		kind := strings.TrimSpace(item)
		if !slices.Contains(corpus.Kinds, kind) || slices.Contains(kinds, kind) {
			return nil, nil, fmt.Errorf("unknown or repeated workload %q", kind)
		}
		kinds = append(kinds, kind)
	}
	var sizes []int
	for _, item := range strings.Split(sizeList, ",") {
		size, err := strconv.Atoi(strings.TrimSpace(item))
		if err != nil || size <= 0 || size > 0x7e000000 || slices.Contains(sizes, size) {
			return nil, nil, fmt.Errorf("invalid or repeated block size %q", item)
		}
		sizes = append(sizes, size)
	}
	return kinds, sizes, nil
}

func openExecutable(label string) (executable, error) {
	path, err := filepath.Abs(label)
	if err != nil {
		return executable{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return executable{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return executable{}, err
	}
	if !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
		return executable{}, fmt.Errorf("%s is not an executable file", label)
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return executable{}, err
	}
	return executable{path, label, fmt.Sprintf("%x", sum.Sum(nil))}, nil
}

func measure(cfg config, driver launcher, random *rand.Rand, a, b executable, input, work, kind string, size int) (caseResult, error) {
	packed, err := os.ReadFile(input)
	if err != nil {
		return caseResult{}, err
	}
	data := make([]byte, size)
	n, err := lz4.UncompressBlock(packed, data)
	if err != nil || n != len(data) {
		return caseResult{}, fmt.Errorf("reference decode returned %d bytes, expected %d (error %v)", n, len(data), err)
	}
	source := filepath.Join(work, "input.lz4")
	if err := os.WriteFile(source, packed, 0o400); err != nil {
		return caseResult{}, err
	}
	defer os.Remove(source)
	result := caseResult{fixture: fixture{
		kind, size, len(packed), fmt.Sprintf("%x", sha256.Sum256(packed)), fmt.Sprintf("%x", sha256.Sum256(data)),
	}}
	checksum := blockChecksum{data: data}
	for _, value := range data {
		checksum.sum += uint64(value)
	}
	runners := []executable{a, b}
	counts := []uint64{1, 1}
	warmups := []uint64{0, 0}
	for index, runner := range runners {
		if err := driver.verify(runner, source, work, data); err != nil {
			return caseResult{}, err
		}
		if cfg.warm {
			counts[index], err = driver.calibrate(runner, source, checksum, cfg.batch)
			if err != nil {
				return caseResult{}, err
			}
			warmups[index] = max(3, counts[index]/4)
		}
	}
	orders := make([]int, cfg.samples)
	for i := range orders {
		orders[i] = i % 2
	}
	if cfg.samples%2 == 1 {
		orders[len(orders)-1] = random.IntN(2)
	}
	random.Shuffle(len(orders), func(i, j int) { orders[i], orders[j] = orders[j], orders[i] })
	for index, first := range orders {
		var measured [2]batch
		for _, side := range []int{first, 1 - first} {
			measured[side], err = driver.time(runners[side], source, checksum, warmups[side], counts[side])
			if err != nil {
				return caseResult{}, fmt.Errorf("pair %d side %c: %w", index+1, 'A'+side, err)
			}
		}
		result.pairs = append(result.pairs, observation{index + 1, []string{"A", "B"}[first], measured[0], measured[1]})
	}
	return result, nil
}

func (l launcher) verify(runner executable, source, work string, expected []byte) error {
	output := filepath.Join(work, "decoded")
	if err := os.Remove(output); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := l.invoke(runner, "decode", l.mode, source, strconv.Itoa(len(expected)), output); err != nil {
		return err
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, expected) {
		return fmt.Errorf("%s output differs from reference (%d bytes, expected %d)", runner.label, len(data), len(expected))
	}
	return nil
}

func (l launcher) calibrate(runner executable, source string, checksum blockChecksum, target time.Duration) (uint64, error) {
	for iterations := uint64(1); ; iterations = min(iterations*8, maxIterations) {
		observed, err := l.time(runner, source, checksum, max(3, iterations/4), iterations)
		if err != nil {
			return 0, err
		}
		if observed.elapsed >= uint64(target/4) || iterations == maxIterations {
			estimate := math.Ceil(float64(iterations) * float64(target) / float64(observed.elapsed))
			return uint64(min(max(estimate, 1), maxIterations)), nil
		}
	}
}

type blockChecksum struct {
	data []byte
	sum  uint64
}

func (b blockChecksum) expected(iterations uint64) uint64 {
	size := uint64(len(b.data))
	sum := size*iterations + b.sum*(iterations/size)
	for _, value := range b.data[:iterations%size] {
		sum += uint64(value)
	}
	return sum
}

func (l launcher) time(runner executable, source string, checksum blockChecksum, warmup, iterations uint64) (batch, error) {
	size := len(checksum.data)
	fields, err := l.invoke(runner, "bench", l.mode, source, strconv.Itoa(size),
		strconv.FormatUint(warmup, 10), strconv.FormatUint(iterations, 10))
	if err != nil {
		return batch{}, err
	}
	if len(fields) < 3 || len(fields) > 4 {
		return batch{}, fmt.Errorf("%s returned %d fields, expected 3 or 4", runner.label, len(fields))
	}
	values := make([]uint64, len(fields))
	for i, field := range fields {
		values[i], err = strconv.ParseUint(field, 10, 64)
		if err != nil {
			return batch{}, fmt.Errorf("%s benchmark field %d: %w", runner.label, i+1, err)
		}
	}
	if expected := checksum.expected(iterations); values[0] == 0 || values[1] != uint64(size) || values[2] != expected {
		return batch{}, fmt.Errorf("%s returned %v, expected positive elapsed ns, %d decoded bytes and checksum %d",
			runner.label, values, size, expected)
	}
	allocations := "N/A"
	if len(fields) == 4 {
		allocations = strconv.FormatUint(values[3], 10)
	}
	return batch{warmup, iterations, values[0], values[2], allocations}, nil
}

func (l launcher) invoke(runner executable, args ...string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := append([]string{"-c", strconv.Itoa(l.cpu), runner.path}, args...)
	cmd := exec.CommandContext(ctx, l.taskset, command...)
	cmd.Env = append(os.Environ(), "GOMAXPROCS=1", "LC_ALL=C")
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("%s %s: %w: %s", runner.label, args[0], err, bytes.TrimSpace(exit.Stderr))
		}
		return nil, fmt.Errorf("%s %s: %w", runner.label, args[0], err)
	}
	return strings.Fields(string(output)), nil
}
