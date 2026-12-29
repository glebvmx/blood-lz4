package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func writeReports(dir string, rows []result) error {
	summary := [][]string{{"decoder", "workload", "samples", "perf_report_samples", "lost_samples", "runner_leaf_samples", "runner_leaf_pct", "flame_svg", "folded"}}
	leaves := [][]string{{"decoder", "workload", "rank", "symbol", "self_overhead_pct"}}
	offsets := [][]string{{"decoder", "workload", "rank", "symbol", "offset", "samples", "pct_total_samples"}}
	for _, r := range rows {
		flame, folded := graphFiles(r)
		summary = append(summary, []string{
			r.decoder, r.workload, uintText(r.samples), r.report.samples, r.report.lost,
			uintText(r.runnerLeaves), percent(r.runnerLeaves, r.samples), flame, folded,
		})
		for rank, s := range r.report.leaves {
			leaves = append(leaves, []string{r.decoder, r.workload, strconv.Itoa(rank + 1), s.symbol, fmt.Sprintf("%.2f", s.pct)})
		}
		for rank, o := range r.offsets {
			offsets = append(offsets, []string{
				r.decoder, r.workload, strconv.Itoa(rank + 1), o.symbol, fmt.Sprintf("0x%x", o.offset),
				uintText(o.count), percent(o.count, r.samples),
			})
		}
	}

	reports := []struct {
		filename string
		rows     [][]string
	}{
		{"summary.csv", summary}, {"leaf-symbols.csv", leaves}, {"leaf-offsets.csv", offsets},
	}
	for _, report := range reports {
		if err := writeCSV(filepath.Join(dir, report.filename), report.rows); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "summary.md"), []byte(markdown(rows)), 0o644)
}

func writeCSV(path string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	writeErr := csv.NewWriter(f).WriteAll(rows)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func graphFiles(r result) (string, string) {
	base := "flame/" + r.name()
	return base + ".svg", base + ".folded"
}

func markdown(rows []result) string {
	var b strings.Builder
	b.WriteString("# PMU profile summaries\n\n")
	b.WriteString("Samples counts the stacks read by perf script. Perf report may abbreviate its sample count. Lost is the value perf report exposed. Leaf symbol overhead comes from the flat perf report at a 0.5% threshold. Offset shares use all observed samples for the input. Flame graphs retain samples with at least one frame from the named runner.\n\n")
	b.WriteString("| Decoder | Workload | Samples | Perf report samples | Lost | Runner leaves | Stacks |\n")
	b.WriteString("| --- | --- | ---: | ---: | ---: | ---: | --- |\n")
	for _, r := range rows {
		flame, folded := graphFiles(r)
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %s | %d (%s%%) | [SVG](%s) · [Folded](%s) |\n",
			r.decoder, r.workload, r.samples, r.report.samples, r.report.lost, r.runnerLeaves,
			percent(r.runnerLeaves, r.samples), flame, folded)
	}
	for _, r := range rows {
		fmt.Fprintf(&b, "\n## %s · %s\n\n", r.decoder, r.workload)
		if len(r.report.leaves) > 0 {
			b.WriteString("| Runner leaf symbol | Self overhead |\n| --- | ---: |\n")
			for _, s := range r.report.leaves {
				fmt.Fprintf(&b, "| %s | %.2f%% |\n", markdownCell(s.symbol), s.pct)
			}
		} else {
			b.WriteString("Runner leaf symbols at or above the reporting threshold: N/A.\n")
		}
		b.WriteString("\n")
		if len(r.offsets) == 0 {
			b.WriteString("Symbol-relative runner leaf offsets: N/A.\n")
			continue
		}
		b.WriteString("| Runner leaf symbol | Offset | Samples | Share of total |\n| --- | ---: | ---: | ---: |\n")
		for _, o := range r.offsets {
			fmt.Fprintf(&b, "| %s | `0x%x` | %d | %s%% |\n",
				markdownCell(o.symbol), o.offset, o.count, percent(o.count, r.samples))
		}
	}
	return b.String()
}

func markdownCell(text string) string {
	return strings.NewReplacer("\\", "\\\\", "|", "\\|", "<", "&lt;", ">", "&gt;",
		"[", "\\[", "]", "\\]", "`", "\\`").Replace(text)
}

func percent(part, total uint64) string {
	return fmt.Sprintf("%.3f", float64(part)*100/float64(total))
}

func uintText(n uint64) string { return strconv.FormatUint(n, 10) }
