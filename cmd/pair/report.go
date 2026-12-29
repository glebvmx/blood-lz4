package main

import (
	"encoding/csv"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

const orderStream = 7

var commonHeader = []string{
	"workload", "decoded_bytes", "packed_bytes", "packed_sha256", "decoded_sha256",
	"runner_a", "runner_a_sha256", "runner_b", "runner_b_sha256", "decoder_mode", "measurement_mode",
	"cpu", "cache_state", "target_batch_ns", "order_seed", "order_stream",
}

var batchHeader = []string{"warmup_iterations", "timed_iterations", "elapsed_ns", "checksum", "allocations", "ns_per_block", "mib_per_s"}

type interval struct {
	lowerRank, upperRank int
	coverage             float64
}

type summary struct {
	aLatency, bLatency, aRate, bRate float64
	medianRatio, lower, upper        float64
	interval
}

func writeReports(cfg config, a, b executable, results []caseResult) error {
	if err := os.MkdirAll(filepath.Dir(cfg.out), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(cfg.out, 0o755); err != nil {
		return err
	}
	var raw, grouped strings.Builder
	rawRows, summarizedRows := csv.NewWriter(&raw), csv.NewWriter(&grouped)
	rawHeader := append(slices.Clone(commonHeader), "pair", "first_runner")
	for _, side := range []string{"a_", "b_"} {
		for _, name := range batchHeader {
			rawHeader = append(rawHeader, side+name)
		}
	}
	if err := rawRows.Write(append(rawHeader, "a_over_b_ns_ratio")); err != nil {
		return err
	}
	summaryHeader := append(slices.Clone(commonHeader),
		"pairs", "pairs_a_first", "pairs_b_first", "a_median_ns_per_block", "b_median_ns_per_block",
		"a_median_mib_per_s", "b_median_mib_per_s", "median_paired_a_over_b_ns_ratio", "paired_ratio_ci95_lower",
		"paired_ratio_ci95_upper", "paired_ratio_ci_lower_rank", "paired_ratio_ci_upper_rank", "paired_ratio_ci_binomial_coverage",
	)
	if err := summarizedRows.Write(summaryHeader); err != nil {
		return err
	}
	for _, result := range results {
		fields := commonFields(cfg, a, b, result.fixture)
		aFirst := 0
		for _, pair := range result.pairs {
			if pair.first == "A" {
				aFirst++
			}
			row := append(slices.Clone(fields), strconv.Itoa(pair.repeat), pair.first)
			row = append(row, pair.a.fields(result.size)...)
			row = append(row, pair.b.fields(result.size)...)
			if err := rawRows.Write(append(row, decimal(pair.a.latency()/pair.b.latency()))); err != nil {
				return err
			}
		}
		stats := summarize(result)
		row := append(slices.Clone(fields), strconv.Itoa(len(result.pairs)), strconv.Itoa(aFirst), strconv.Itoa(len(result.pairs)-aFirst),
			decimal(stats.aLatency), decimal(stats.bLatency), decimal(stats.aRate), decimal(stats.bRate),
			decimal(stats.medianRatio), decimal(stats.lower), decimal(stats.upper),
			strconv.Itoa(stats.lowerRank), strconv.Itoa(stats.upperRank), decimal(stats.coverage),
		)
		if err := summarizedRows.Write(row); err != nil {
			return err
		}
	}
	rawRows.Flush()
	if err := rawRows.Error(); err != nil {
		return err
	}
	summarizedRows.Flush()
	if err := summarizedRows.Error(); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cfg.out, "raw.csv"), []byte(raw.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(cfg.out, "summary.csv"), []byte(grouped.String()), 0o644)
}

func commonFields(cfg config, a, b executable, input fixture) []string {
	regime := "warmed-batch"
	target := strconv.FormatInt(cfg.batch.Nanoseconds(), 10)
	if !cfg.warm {
		regime, target = "fresh-process-first-call", "N/A"
	}
	return []string{
		input.kind, strconv.Itoa(input.size), strconv.Itoa(input.packedSize), input.packedSHA, input.rawSHA,
		a.label, a.sha, b.label, b.sha, cfg.mode, regime,
		strconv.Itoa(cfg.cpu), "uncontrolled", target, strconv.FormatUint(corpus.Seed, 10), strconv.Itoa(orderStream),
	}
}

func (b batch) fields(size int) []string {
	latency := b.latency()
	return []string{
		strconv.FormatUint(b.warmup, 10), strconv.FormatUint(b.iterations, 10), strconv.FormatUint(b.elapsed, 10),
		strconv.FormatUint(b.sink, 10), b.allocations, decimal(latency), decimal(throughput(size, latency)),
	}
}

func decimal(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func throughput(size int, latency float64) float64 {
	return float64(size) * 1e9 / (float64(1<<20) * latency)
}

func summarize(result caseResult) summary {
	var aLatencies, bLatencies, aRates, bRates, ratios []float64
	for _, pair := range result.pairs {
		aLatency, bLatency := pair.a.latency(), pair.b.latency()
		aLatencies, bLatencies = append(aLatencies, aLatency), append(bLatencies, bLatency)
		aRates, bRates = append(aRates, throughput(result.size, aLatency)), append(bRates, throughput(result.size, bLatency))
		ratios = append(ratios, aLatency/bLatency)
	}
	bounds := medianInterval(len(ratios))
	ratio := median(ratios)
	return summary{
		aLatency: median(aLatencies), bLatency: median(bLatencies), aRate: median(aRates), bRate: median(bRates),
		medianRatio: ratio, lower: ratios[bounds.lowerRank-1], upper: ratios[bounds.upperRank-1], interval: bounds,
	}
}

func median(values []float64) float64 {
	slices.Sort(values)
	mid := len(values) / 2
	if len(values)%2 == 1 {
		return values[mid]
	}
	return (values[mid-1] + values[mid]) / 2
}

// A symmetric order-statistic interval for the ratio median excludes two
// equal tails of Binomial(n, 1/2) under independent continuous observations.
func medianInterval(n int) interval {
	logMass := -float64(n) * math.Ln2
	tail, rank := math.Exp(logMass), 1
	for next := 2; next <= (n+1)/2; next++ {
		logMass += math.Log(float64(n-next+2)) - math.Log(float64(next-1))
		newTail := tail + math.Exp(logMass)
		if 1-2*newTail < .95 {
			break
		}
		tail, rank = newTail, next
	}
	return interval{rank, n + 1 - rank, 1 - 2*tail}
}
