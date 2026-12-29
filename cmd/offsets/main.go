// SPDX-License-Identifier: Apache-2.0

// Command offsets measures one raw LZ4 match while varying its offset and size.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const orderSeed = 0x4c5a344f

type config struct {
	cpu, samples             int
	batch                    time.Duration
	out, binDir, decoderList string
	offsets, lengths         []int
}

type trial struct {
	fixture    *fixture
	runner     runner
	iterations uint64
	samples    []measurement
}

func main() {
	var cfg config
	var offsetList, lengthList string
	flag.IntVar(&cfg.cpu, "cpu", 21, "Linux logical CPU for every runner")
	flag.IntVar(&cfg.samples, "samples", 30, "independent observations per fixture and runner mode")
	flag.DurationVar(&cfg.batch, "batch", time.Millisecond, "target duration of each timed batch")
	flag.StringVar(&cfg.out, "out", "", "new directory for raw.csv and summary.csv")
	flag.StringVar(&cfg.binDir, "bin-dir", "bin", "directory containing the existing runners")
	flag.StringVar(&cfg.decoderList, "decoders", "blood,rattle,godec,cdec,gopure", "comma-separated runners, optionally name/normal or name/strict (rustdec is opt-in)")
	flag.StringVar(&offsetList, "offsets", "1-128", "comma-separated offsets and inclusive ranges, within 1-128")
	flag.StringVar(&lengthList, "lengths", "16,64,256,4096,65536", "comma-separated match lengths, within 7-16777216 bytes")
	flag.Parse()
	if flag.NArg() != 0 || cfg.cpu < 0 || cfg.samples < 1 || cfg.batch < 100*time.Microsecond || cfg.batch > time.Second || cfg.out == "" {
		flag.Usage()
		os.Exit(1)
	}
	if err := configure(&cfg, offsetList, lengthList); err != nil {
		fmt.Fprintln(os.Stderr, "offsets:", err)
		os.Exit(1)
	}
}

func configure(cfg *config, offsetList, lengthList string) error {
	var err error
	if cfg.offsets, err = parseList(offsetList, 1, historySize, true); err != nil {
		return fmt.Errorf("-offsets: %w", err)
	}
	if cfg.lengths, err = parseList(lengthList, 7, 1<<24, false); err != nil {
		return fmt.Errorf("-lengths: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, *cfg)
}

func parseList(list string, minValue, maxValue int, ranges bool) ([]int, error) {
	var result []int
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		first, last, hasRange := strings.Cut(item, "-")
		if !hasRange {
			last = first
		}
		start, startErr := strconv.Atoi(first)
		end, endErr := strconv.Atoi(last)
		if startErr != nil || endErr != nil || (hasRange && !ranges) || start < minValue || end < start || end > maxValue {
			return nil, fmt.Errorf("invalid value %q, expected %d through %d", item, minValue, maxValue)
		}
		for value := start; value <= end; value++ {
			result = append(result, value)
		}
	}
	slices.Sort(result)
	return slices.Compact(result), nil
}

func run(ctx context.Context, cfg config) error {
	if runtime.GOOS != "linux" {
		return errors.New("runner CPU affinity requires Linux taskset")
	}
	taskset, err := exec.LookPath("taskset")
	if err != nil {
		return err
	}
	launch := launcher{taskset: taskset, cpu: strconv.Itoa(cfg.cpu), env: append(os.Environ(), "GOMAXPROCS=1", "LC_ALL=C")}
	if output, err := exec.CommandContext(ctx, taskset, "-c", launch.cpu, "true").CombinedOutput(); err != nil {
		return fmt.Errorf("CPU %d is unavailable: %w: %s", cfg.cpu, err, output)
	}
	runners, err := selectRunners(cfg.binDir, cfg.decoderList)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(cfg.out), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(cfg.out, 0o755); err != nil {
		return fmt.Errorf("create new report directory: %w", err)
	}
	work, err := os.MkdirTemp("", "blood-lz4-offsets-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	started := time.Now()
	fmt.Fprintf(os.Stderr, "Preflight: %d fixtures × %d modes\n", len(cfg.offsets)*len(cfg.lengths), len(runners))
	trials, err := preflight(ctx, launch, cfg, work, runners)
	if err != nil {
		return err
	}
	order := rand.New(rand.NewPCG(orderSeed, 1))
	plan := slices.Clone(trials)
	shuffle(order, plan)

	fmt.Fprintf(os.Stderr, "Calibrating %d fixture/mode pairs after %s\n", len(plan), time.Since(started).Round(time.Second))
	for _, pair := range plan {
		pair.iterations, err = launch.calibrate(ctx, pair, cfg.batch)
		if err != nil {
			return trialError(pair, "calibration", err)
		}
		pair.samples = make([]measurement, 0, cfg.samples)
	}
	if err := observe(ctx, cfg, launch, order, plan, started); err != nil {
		return err
	}
	return writeSummary(cfg, trials)
}

func preflight(ctx context.Context, launch launcher, cfg config, work string, runners []runner) ([]*trial, error) {
	var trials []*trial
	destination := filepath.Join(work, "verify-output")
	for _, offset := range cfg.offsets {
		for _, length := range cfg.lengths {
			f, expected, err := makeFixture(work, offset, length)
			if err != nil {
				return nil, err
			}
			for _, r := range runners {
				pair := &trial{fixture: &f, runner: r}
				if err := launch.verify(ctx, pair, destination, expected); err != nil {
					return nil, trialError(pair, "preflight", err)
				}
				trials = append(trials, pair)
			}
		}
	}
	return trials, nil
}

func shuffle(order *rand.Rand, trials []*trial) {
	order.Shuffle(len(trials), func(i, j int) { trials[i], trials[j] = trials[j], trials[i] })
}

func trialError(pair *trial, phase string, err error) error {
	return fmt.Errorf("%s %s/%s offset %d match length %d: %w", phase, pair.runner.name, pair.runner.mode, pair.fixture.offset, pair.fixture.length, err)
}
