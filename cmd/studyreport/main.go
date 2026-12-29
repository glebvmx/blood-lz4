package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

const confidence = 0.95

type intervalMethod struct {
	Confidence float64 `json:"confidence"`
	Coverage   float64 `json:"binomial_coverage"`
	LowerRank  int     `json:"lower_rank"`
	UpperRank  int     `json:"upper_rank"`
}

type statistics struct {
	Median  float64 `json:"median"`
	P95     float64 `json:"p95"`
	IQR     float64 `json:"iqr"`
	CILower float64 `json:"median_ci_lower"`
	CIUpper float64 `json:"median_ci_upper"`
}

type stage struct {
	Observations int        `json:"observations"`
	NSPerBlock   statistics `json:"ns_per_block"`
	MiBPerSecond statistics `json:"mib_per_second"`
}

type comparison struct {
	cell
	Baseline stage   `json:"baseline"`
	After    stage   `json:"after"`
	Speedup  float64 `json:"baseline_to_after_latency_ratio"`
}

type target struct {
	Workload string  `json:"workload"`
	MiBPerS  float64 `json:"target_mib_per_second"`
}

var targets = []target{
	{"repetitive", 50000}, {"silesia", 4800}, {"logs", 4000}, {"json", 11500},
}

type targetResult struct {
	target
	Baseline    statistics `json:"baseline_mib_per_second"`
	After       statistics `json:"after_mib_per_second"`
	MedianMeets bool       `json:"median_meets_target"`
	LowerMeets  bool       `json:"lower_interval_bound_meets_target"`
	UpperBelow  bool       `json:"upper_interval_bound_below_target"`
}

type regression struct {
	cell
	Speedup             float64 `json:"baseline_to_after_latency_ratio"`
	SeparatedIntervals  bool    `json:"higher_after_latency_ci_without_overlap"`
	ControlsSlower      int     `json:"unchanged_configurations_with_slower_median"`
	MinimumControlRatio float64 `json:"minimum_control_latency_ratio"`
	MaximumControlRatio float64 `json:"maximum_control_latency_ratio"`
}

type report struct {
	Method      intervalMethod `json:"median_interval"`
	Baseline    environment    `json:"baseline_environment"`
	After       environment    `json:"after_environment"`
	Fixtures    []fixture      `json:"fixtures"`
	Cells       []comparison   `json:"cells"`
	Targets     []targetResult `json:"targets_1mib_blood_normal"`
	Regressions []regression   `json:"blood_slower_medians"`
}

func main() {
	args := os.Args[1:]
	rustMode := len(args) > 0 && args[0] == "-rust"
	if rustMode {
		args = args[1:]
	}
	if len(args) != 3 {
		if rustMode {
			fmt.Fprintln(os.Stderr, "usage: studyreport -rust REFDIR MATRIXDIR OUTDIR")
		} else {
			fmt.Fprintln(os.Stderr, "usage: studyreport BASEDIR AFTERDIR OUTDIR")
		}
		os.Exit(1)
	}
	var err error
	if rustMode {
		err = compareRust(args[0], args[1], args[2])
	} else {
		err = compare(args[0], args[1], args[2])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compare(baselineDir, afterDir, outDir string) error {
	baseline, err := load(baselineDir, configurations)
	if err != nil {
		return fmt.Errorf("%s: %w", baselineDir, err)
	}
	after, err := load(afterDir, configurations)
	if err != nil {
		return fmt.Errorf("%s: %w", afterDir, err)
	}
	if err := validatePair(baseline, after, true); err != nil {
		return err
	}
	return buildReport(baseline, after).write(outDir)
}

func buildReport(baseline, after run) report {
	result := report{
		Method: medianInterval(observations), Baseline: baseline.environment, After: after.environment,
		Regressions: []regression{},
	}
	index := make(map[cell]comparison)
	for _, workload := range corpus.Kinds {
		for _, size := range corpus.Sizes {
			id := fixtureID{workload, size}
			result.Fixtures = append(result.Fixtures, baseline.fixtures[id])
			for _, configuration := range configurations {
				key := cell{id, configuration}
				beforeStats := summarize(baseline.batches[key], size, result.Method)
				afterStats := summarize(after.batches[key], size, result.Method)
				row := comparison{key, beforeStats, afterStats, beforeStats.NSPerBlock.Median / afterStats.NSPerBlock.Median}
				result.Cells = append(result.Cells, row)
				index[key] = row
			}
		}
	}
	for _, goal := range targets {
		key := cell{fixtureID{goal.Workload, 1 << 20}, configuration{"blood", "normal"}}
		row := index[key]
		before, after := row.Baseline.MiBPerSecond, row.After.MiBPerSecond
		result.Targets = append(result.Targets, targetResult{
			target: goal, Baseline: before, After: after, MedianMeets: after.Median >= goal.MiBPerS,
			LowerMeets: after.CILower >= goal.MiBPerS, UpperBelow: after.CIUpper < goal.MiBPerS,
		})
	}
	for _, row := range result.Cells {
		if row.Decoder != "blood" || row.Speedup >= 1 {
			continue
		}
		minControl, maxControl, slower := math.Inf(1), math.Inf(-1), 0
		for _, control := range configurations {
			if control.Decoder == "blood" {
				continue
			}
			ratio := index[cell{row.fixtureID, control}].Speedup
			minControl, maxControl = min(minControl, ratio), max(maxControl, ratio)
			if ratio < 1 {
				slower++
			}
		}
		result.Regressions = append(result.Regressions, regression{
			cell: row.cell, Speedup: row.Speedup, SeparatedIntervals: row.After.NSPerBlock.CILower > row.Baseline.NSPerBlock.CIUpper,
			ControlsSlower: slower, MinimumControlRatio: minControl, MaximumControlRatio: maxControl,
		})
	}
	return result
}

// For a continuous distribution, the number of observations below its median
// is Binomial(n, 1/2). Keep the narrowest symmetric order-statistic interval
// with at least the requested coverage.
func medianInterval(n int) intervalMethod {
	mass := math.Exp2(-float64(n))
	tail, rank := mass, 1
	for next := 2; next <= (n+1)/2; next++ {
		mass *= float64(n-next+2) / float64(next-1)
		if 1-2*(tail+mass) < confidence {
			break
		}
		rank, tail = next, tail+mass
	}
	return intervalMethod{confidence, 1 - 2*tail, rank, n + 1 - rank}
}

func summarize(batches *batch, size int, method intervalMethod) stage {
	latencies := slices.Clone(batches.latency[:])
	rates := make([]float64, len(latencies))
	for i, latency := range latencies {
		rates[i] = throughput(size, latency)
	}
	return stage{len(latencies), describe(latencies, method), describe(rates, method)}
}

func throughput(size int, latency float64) float64 {
	return float64(size) * 1e9 / (float64(1<<20) * latency)
}

func describe(values []float64, method intervalMethod) statistics {
	slices.Sort(values)
	return statistics{
		Median: quantile(values, .5), P95: values[(95*len(values)+99)/100-1],
		IQR:     quantile(values, .75) - quantile(values, .25),
		CILower: values[method.LowerRank-1], CIUpper: values[method.UpperRank-1],
	}
}

func quantile(sorted []float64, fraction float64) float64 {
	index := float64(len(sorted)-1) * fraction
	lower, upper := int(index), int(math.Ceil(index))
	return sorted[lower] + (index-float64(lower))*(sorted[upper]-sorted[lower])
}

func (r report) write(dir string) error {
	return writeReportFiles(dir, r, r.writeCSV, r.markdown)
}

func writeReportFiles(dir string, summary any, writeCSV func(string) error, markdown func() string) error {
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return fmt.Errorf("create new output directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := writeCSV(filepath.Join(dir, "summary.csv")); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "comparison.md"), []byte(markdown()), 0o644)
}

func (r report) writeCSV(path string) error {
	var contents strings.Builder
	writer := csv.NewWriter(&contents)
	header := []string{"workload", "bytes", "decoder", "mode", "observations_per_stage", "baseline_to_after_latency_ratio"}
	for _, prefix := range []string{"baseline_ns_per_block", "after_ns_per_block", "baseline_mib_per_second", "after_mib_per_second"} {
		for _, suffix := range []string{"median", "p95", "iqr", "median_ci_lower", "median_ci_upper"} {
			header = append(header, prefix+"_"+suffix)
		}
	}
	if err := writer.Write(header); err != nil {
		return err
	}
	for _, row := range r.Cells {
		record := []string{
			row.Workload, strconv.Itoa(row.Bytes), row.Decoder, row.Mode,
			strconv.Itoa(row.Baseline.Observations), exact(row.Speedup),
		}
		for _, stat := range []statistics{row.Baseline.NSPerBlock, row.After.NSPerBlock, row.Baseline.MiBPerSecond, row.After.MiBPerSecond} {
			record = append(record, exact(stat.Median), exact(stat.P95), exact(stat.IQR), exact(stat.CILower), exact(stat.CIUpper))
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(contents.String()), 0o644)
}

func exact(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func (r report) markdown() string {
	var out strings.Builder
	out.WriteString("# Blood LZ4 optimization study\n\n")
	fmt.Fprintf(&out, "Each stage has %d verified observations per case and configuration on CPU %d (%s). The baseline started at %s and the candidate at %s. Both stages used identical fixture digests and unchanged Rattle, Go and C executables.\n\n",
		observations, r.Baseline.CPU, r.Baseline.CPUModel, r.Baseline.StartedUTC.UTC().Format(time.RFC3339Nano),
		r.After.StartedUTC.UTC().Format(time.RFC3339Nano))
	fmt.Fprintf(&out, "The 95%% median intervals use order statistics at ranks %d and %d of the %d independent process averages. The two binomial tails leave %.3f%% coverage under independent continuous observations. p95 uses nearest rank, and the median and IQR use linearly interpolated quantiles. Throughput is computed per batch from decompressed bytes. Throughput p95 describes the fast tail. [Complete statistics](summary.csv) · [Machine-readable report](summary.json).\n\n",
		r.Method.LowerRank, r.Method.UpperRank, observations, 100*r.Method.Coverage)
	out.WriteString("Speedup is baseline median latency divided by candidate median latency. Controls show the size and direction of between-run variation with identical executables. The separate median intervals describe within-run variation. Host drift and multiple comparisons are outside the interval model. Speedup is a point estimate.\n\n")
	r.writeTargets(&out)
	r.writeRatios(&out)
	r.writeRegressions(&out)
	for _, configuration := range configurations {
		fmt.Fprintf(&out, "\n## %s %s\n\n", configuration.Decoder, configuration.Mode)
		out.WriteString("| Workload | Size | Baseline ns/block [95% CI] | After ns/block [95% CI] | Baseline MiB/s [95% CI] | After MiB/s [95% CI] | Speedup |\n")
		out.WriteString("|---|---:|---:|---:|---:|---:|---:|\n")
		for _, row := range r.Cells {
			if row.configuration == configuration {
				fmt.Fprintf(&out, "| %s | %s | %s | %s | %s | %s | %.3f× |\n", row.Workload, sizeLabel(row.Bytes),
					estimate(row.Baseline.NSPerBlock), estimate(row.After.NSPerBlock), estimate(row.Baseline.MiBPerSecond),
					estimate(row.After.MiBPerSecond), row.Speedup)
			}
		}
	}
	return out.String()
}

func (r report) writeTargets(out *strings.Builder) {
	out.WriteString("## 1 MiB Blood normal targets\n\n")
	out.WriteString("| Workload | Target MiB/s | Baseline MiB/s [95% CI] | After MiB/s [95% CI] | Result |\n")
	out.WriteString("|---|---:|---:|---:|---|\n")
	for _, goal := range r.Targets {
		status := "Median below target, interval includes target"
		switch {
		case goal.LowerMeets:
			status = "Lower interval bound meets target"
		case goal.UpperBelow:
			status = "Upper interval bound below target"
		case goal.MedianMeets:
			status = "Median meets target, interval includes target"
		}
		fmt.Fprintf(out, "| %s | %.0f | %s | %s | %s |\n", goal.Workload, goal.MiBPerS, estimate(goal.Baseline), estimate(goal.After), status)
	}
}

func (r report) writeRatios(out *strings.Builder) {
	out.WriteString("\n## Speedup across 48 fixtures per configuration\n\n")
	out.WriteString("| Decoder | Mode | Minimum | Median | Maximum | Geometric mean |\n")
	out.WriteString("|---|---|---:|---:|---:|---:|\n")
	for _, configuration := range configurations {
		var ratios []float64
		var logSum float64
		for _, row := range r.Cells {
			if row.configuration == configuration {
				ratios = append(ratios, row.Speedup)
				logSum += math.Log(row.Speedup)
			}
		}
		slices.Sort(ratios)
		fmt.Fprintf(out, "| %s | %s | %.3f× | %.3f× | %.3f× | %.3f× |\n", configuration.Decoder,
			configuration.Mode, ratios[0], quantile(ratios, .5), ratios[len(ratios)-1], math.Exp(logSum/float64(len(ratios))))
	}
}

func (r report) writeRegressions(out *strings.Builder) {
	fmt.Fprintf(out, "\n## Slower Blood medians\n\n%d Blood case and mode combinations had a slower median after the change. A same-direction shift in the controls is evidence of variation between runs. Causal attribution would require a separate experiment.\n\n", len(r.Regressions))
	if len(r.Regressions) == 0 {
		return
	}
	out.WriteString("| Workload | Size | Mode | Speedup | Latency CIs separated | Controls slower | Control speedup range |\n")
	out.WriteString("|---|---:|---|---:|---|---:|---:|\n")
	for _, row := range r.Regressions {
		separated := "No"
		if row.SeparatedIntervals {
			separated = "Yes"
		}
		fmt.Fprintf(out, "| %s | %s | %s | %.3f× | %s | %d/4 | %.3f×–%.3f× |\n", row.Workload, sizeLabel(row.Bytes),
			row.Mode, row.Speedup, separated, row.ControlsSlower, row.MinimumControlRatio, row.MaximumControlRatio)
	}
}

func estimate(stat statistics) string {
	return fmt.Sprintf("%.2f [%.2f–%.2f]", stat.Median, stat.CILower, stat.CIUpper)
}

func sizeLabel(size int) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%d MiB", size>>20)
	case size >= 1<<10:
		return fmt.Sprintf("%d KiB", size>>10)
	default:
		return fmt.Sprintf("%d B", size)
	}
}
