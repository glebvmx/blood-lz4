// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

func observe(ctx context.Context, cfg config, launch launcher, order *rand.Rand, plan []*trial, started time.Time) error {
	return writeCSV(filepath.Join(cfg.out, "raw.csv"), func(writer *csv.Writer) error {
		if err := writer.Write([]string{
			"sequence", "repeat", "offset", "match_length", "overlap", "bytes", "packed_bytes",
			"decoder", "mode", "iterations", "warmup_iterations", "elapsed_ns", "sink", "allocations",
			"ns_per_block", "mib_per_s",
		}); err != nil {
			return err
		}
		var sequence int
		for repeat := 1; repeat <= cfg.samples; repeat++ {
			shuffle(order, plan)
			for _, pair := range plan {
				sample, err := launch.measure(ctx, pair, pair.iterations)
				if err != nil {
					return trialError(pair, "measurement", err)
				}
				sequence++
				pair.samples = append(pair.samples, sample)
				if err := writeObservation(writer, pair, sample, sequence, repeat); err != nil {
					return err
				}
			}
			writer.Flush()
			if err := writer.Error(); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Round %d/%d, %d observations, total elapsed %s\n", repeat, cfg.samples, sequence, time.Since(started).Round(time.Second))
		}
		return nil
	})
}

func writeObservation(writer *csv.Writer, pair *trial, sample measurement, sequence, repeat int) error {
	f, r := pair.fixture, pair.runner
	latency := float64(sample.ns) / float64(pair.iterations)
	allocations := "N/A"
	if sample.hasAllocations {
		allocations = strconv.FormatUint(sample.allocations, 10)
	}
	return writer.Write([]string{
		strconv.Itoa(sequence), strconv.Itoa(repeat), strconv.Itoa(f.offset), strconv.Itoa(f.length),
		strconv.FormatBool(f.overlap()), strconv.Itoa(f.size()), strconv.Itoa(f.packedBytes), r.name, r.mode,
		strconv.FormatUint(pair.iterations, 10), strconv.FormatUint(warmup(pair.iterations), 10),
		strconv.FormatUint(sample.ns, 10), strconv.FormatUint(sample.sink, 10), allocations,
		number(latency), number(throughput(f.size(), latency)),
	})
}

func writeSummary(cfg config, trials []*trial) error {
	return writeCSV(filepath.Join(cfg.out, "summary.csv"), func(writer *csv.Writer) error {
		if err := writer.Write([]string{
			"offset", "match_length", "overlap", "bytes", "packed_bytes", "decoder", "mode", "samples",
			"history_bytes", "terminal_literal_bytes", "cpu", "order_seed", "target_batch_ns",
			"median_ns_per_block", "p95_ns_per_block", "iqr_ns_per_block", "min_ns_per_block", "max_ns_per_block",
			"median_mib_per_s", "median_allocations_per_block", "binary_sha256", "packed_sha256", "raw_sha256",
		}); err != nil {
			return err
		}
		for _, pair := range trials {
			if err := writer.Write(summaryRow(cfg, pair)); err != nil {
				return err
			}
		}
		return nil
	})
}

func summaryRow(cfg config, pair *trial) []string {
	f, r := pair.fixture, pair.runner
	latencies := make([]float64, len(pair.samples))
	var allocations []float64
	for i, sample := range pair.samples {
		latencies[i] = float64(sample.ns) / float64(pair.iterations)
		if sample.hasAllocations {
			allocations = append(allocations, float64(sample.allocations)/float64(pair.iterations))
		}
	}
	slices.Sort(latencies)
	median := quantile(latencies, 0.5)
	p95 := latencies[(95*len(latencies)+99)/100-1]
	medianAllocations := "N/A"
	if len(allocations) == len(latencies) {
		slices.Sort(allocations)
		medianAllocations = number(quantile(allocations, 0.5))
	}
	return []string{
		strconv.Itoa(f.offset), strconv.Itoa(f.length), strconv.FormatBool(f.overlap()),
		strconv.Itoa(f.size()), strconv.Itoa(f.packedBytes), r.name, r.mode, strconv.Itoa(len(latencies)),
		strconv.Itoa(historySize), strconv.Itoa(len(terminal)), strconv.Itoa(cfg.cpu), strconv.Itoa(orderSeed),
		strconv.FormatInt(cfg.batch.Nanoseconds(), 10), number(median), number(p95),
		number(quantile(latencies, 0.75) - quantile(latencies, 0.25)),
		number(latencies[0]), number(latencies[len(latencies)-1]), number(throughput(f.size(), median)),
		medianAllocations, r.sha, fmt.Sprintf("%x", f.packedHash), fmt.Sprintf("%x", f.rawHash),
	}
}

func writeCSV(path string, write func(*csv.Writer) error) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(file)
	err = write(writer)
	writer.Flush()
	return errors.Join(err, writer.Error(), file.Close())
}

func quantile(sorted []float64, probability float64) float64 {
	index := float64(len(sorted)-1) * probability
	lower, upper := int(index), int(math.Ceil(index))
	return sorted[lower] + (index-float64(lower))*(sorted[upper]-sorted[lower])
}

func number(value float64) string {
	return strconv.FormatFloat(value, 'f', 3, 64)
}

func throughput(size int, nsPerBlock float64) float64 {
	return float64(size) * 1e9 / (float64(1<<20) * nsPerBlock)
}
