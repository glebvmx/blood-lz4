package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

const (
	referenceStage = "reference"
	matrixStage    = "matrix"
)

type matrixMeasurement struct {
	Run string `json:"run"`
	cell
	stage
}

type matrixReport struct {
	Method       intervalMethod      `json:"median_interval"`
	Reference    environment         `json:"reference_environment"`
	Matrix       environment         `json:"matrix_environment"`
	Fixtures     []fixture           `json:"fixtures"`
	Measurements []matrixMeasurement `json:"measurements"`
}

func compareRust(referenceDir, matrixDir, outDir string) error {
	series := append(slices.Clone(configurations), configuration{"rustdec", "normal"})
	reference, err := load(referenceDir, configurations)
	if err != nil {
		return fmt.Errorf("%s: %w", referenceDir, err)
	}
	matrix, err := load(matrixDir, series)
	if err != nil {
		return fmt.Errorf("%s: %w", matrixDir, err)
	}
	if err := validatePair(reference, matrix, false); err != nil {
		return err
	}
	r := matrixReport{Method: medianInterval(observations), Reference: reference.environment, Matrix: matrix.environment}
	for _, workload := range corpus.Kinds {
		for _, size := range corpus.Sizes {
			id := fixtureID{workload, size}
			r.Fixtures = append(r.Fixtures, reference.fixtures[id])
			for _, config := range series {
				key := cell{id, config}
				if baseline := reference.batches[key]; baseline != nil {
					r.Measurements = append(r.Measurements, matrixMeasurement{referenceStage, key, summarize(baseline, size, r.Method)})
				}
				r.Measurements = append(r.Measurements, matrixMeasurement{matrixStage, key, summarize(matrix.batches[key], size, r.Method)})
			}
		}
	}
	return writeReportFiles(outDir, r, r.writeCSV, func() string { return r.markdown(series) })
}

func (r matrixReport) writeCSV(path string) error {
	var contents strings.Builder
	writer := csv.NewWriter(&contents)
	header := []string{"run", "workload", "bytes", "decoder", "mode", "observations"}
	for _, metric := range []string{"ns_per_block", "mib_per_second"} {
		for _, statistic := range []string{"median", "p95", "iqr", "median_ci_lower", "median_ci_upper"} {
			header = append(header, metric+"_"+statistic)
		}
	}
	if err := writer.Write(header); err != nil {
		return err
	}
	for _, row := range r.Measurements {
		fields := []string{row.Run, row.Workload, strconv.Itoa(row.Bytes), row.Decoder, row.Mode, strconv.Itoa(row.Observations)}
		for _, stat := range []statistics{row.NSPerBlock, row.MiBPerSecond} {
			fields = append(fields, exact(stat.Median), exact(stat.P95), exact(stat.IQR), exact(stat.CILower), exact(stat.CIUpper))
		}
		if err := writer.Write(fields); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(contents.String()), 0o644)
}

func (r matrixReport) markdown(series []configuration) string {
	var out strings.Builder
	out.WriteString("# Blood LZ4 comparison with Rust\n\n")
	fmt.Fprintf(&out, "The reference has six configurations and the new matrix has seven. Both cover %d fixtures with %d independent process observations per cell on CPU %d (%s). The fixture digests, recorded benchmark settings, and Blood, Rattle, Go and C executable pins match.\n\n",
		len(r.Fixtures), observations, r.Matrix.CPU, r.Matrix.CPUModel)
	fmt.Fprintf(&out, "The 95%% median intervals use ranks %d and %d, with %.3f%% binomial coverage under independent continuous observations. The median and IQR use interpolated quantiles, and p95 uses nearest rank. Throughput p95 describes the fast tail. Comparisons below use the same seven-configuration run. Between-run variation is visible in the reference statistics. [Full CSV](summary.csv) · [Reference and matrix metadata and statistics](summary.json)\n\n",
		r.Method.LowerRank, r.Method.UpperRank, r.Method.Coverage*100)

	current := make(map[cell]stage, len(r.Measurements))
	for _, row := range r.Measurements {
		if row.Run == matrixStage {
			current[row.cell] = row.stage
		}
	}
	writeNormalTable(&out, current, "1 MiB normal throughput in MiB/s", func(s stage) statistics { return s.MiBPerSecond })
	writeNormalTable(&out, current, "1 MiB normal latency in ns/block", func(s stage) statistics { return s.NSPerBlock })

	for _, config := range series {
		fmt.Fprintf(&out, "## %s %s\n\n", config.Decoder, config.Mode)
		out.WriteString("| Workload | Size | ns/block median [95% CI] | ns/block p95 | ns/block IQR | MiB/s median [95% CI] | MiB/s p95 | MiB/s IQR |\n")
		out.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|\n")
		for _, workload := range corpus.Kinds {
			for _, size := range corpus.Sizes {
				row := current[cell{fixtureID{workload, size}, config}]
				fmt.Fprintf(&out, "| %s | %s | %s | %.2f | %.2f | %s | %.2f | %.2f |\n", workload, sizeLabel(size),
					estimate(row.NSPerBlock), row.NSPerBlock.P95, row.NSPerBlock.IQR,
					estimate(row.MiBPerSecond), row.MiBPerSecond.P95, row.MiBPerSecond.IQR)
			}
		}
		out.WriteByte('\n')
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func writeNormalTable(out *strings.Builder, current map[cell]stage, heading string, metric func(stage) statistics) {
	fmt.Fprintf(out, "## %s\n\n", heading)
	out.WriteString("Medians with 95% confidence intervals.\n\n")
	out.WriteString("| Workload | Blood | Rattle | Go | C | Rust |\n")
	out.WriteString("|---|---:|---:|---:|---:|---:|\n")
	for _, workload := range corpus.Kinds {
		fmt.Fprintf(out, "| %s |", workload)
		for _, decoder := range []string{"blood", "rattle", "godec", "cdec", "rustdec"} {
			row := current[cell{fixtureID{workload, 1 << 20}, configuration{decoder, "normal"}}]
			fmt.Fprintf(out, " %s |", estimate(metric(row)))
		}
		out.WriteByte('\n')
	}
	out.WriteByte('\n')
}
