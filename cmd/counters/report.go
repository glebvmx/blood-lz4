// SPDX-License-Identifier: Apache-2.0

package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type metric struct {
	label, event, denominator string
	scale                     float64
}

var sections = []struct {
	title   string
	set     uint64
	metrics []metric
}{
	{
		title: "Core and branches", set: 0,
		metrics: []metric{
			{"Cycles/B", "cycles", "", 1},
			{"Instructions/B", "instructions", "", 1},
			{"IPC", "instructions", "cycles", 1},
			{"Branches/B", "branches", "", 1},
			{"Branch misses/B", "branch-misses", "", 1},
			{"Branch misses %", "branch-misses", "branches", 100},
		},
	},
	{
		title: "Cache and stalls", set: 1,
		metrics: []metric{
			{"Cache references/B", "cache-references", "", 1},
			{"Cache misses/B", "cache-misses", "", 1},
			{"Cache misses %", "cache-misses", "cache-references", 100},
			{"Frontend stalled cycles/B", "stalled-cycles-frontend", "", 1},
			{"Backend stalled cycles/B", "stalled-cycles-backend", "", 1},
			{"STLI other/B", "ls_bad_status2.stli_other", "", 1},
		},
	},
}

func render(data dataset) string {
	var out strings.Builder
	out.WriteString("# PMU counter summary\n\n")
	out.WriteString("Whole-process user-space counts include startup, fixture I/O in user space, warmup and the timed loop. Per-byte denominators are `1048576 × (warmup + iterations)`. Values are medians of per-process ratios within each event set. `N/A` indicates that a required counter was unavailable or a ratio denominator was zero in at least one repeat.\n\n")
	out.WriteString("Counter values use the scaling already applied by `perf stat`. `Min running %` is the lowest reported running percentage across supported counters and repeats. `Runtime ms` is the median of each repeat's shortest reported supported counter runtime, using repeats with an available runtime.\n\n")
	cells := make([]cell, 0, len(data))
	for key := range data {
		cells = append(cells, key)
	}
	slices.SortFunc(cells, func(a, b cell) int {
		if order := cmp.Compare(a.workload, b.workload); order != 0 {
			return order
		}
		if order := cmp.Compare(a.decoder, b.decoder); order != 0 {
			return order
		}
		return cmp.Compare(a.cpu, b.cpu)
	})
	for _, section := range sections {
		fmt.Fprintf(&out, "## %s\n\n", section.title)
		header := []string{"Workload", "Decoder", "CPU", "Repeats"}
		for _, metric := range section.metrics {
			header = append(header, metric.label)
		}
		header = append(header, "Min running %", "Runtime ms")
		writeRow(&out, header)
		alignment := []string{"---", "---"}
		for range header[2:] {
			alignment = append(alignment, "---:")
		}
		writeRow(&out, alignment)
		for _, key := range cells {
			runs := runsInSet(data[key], section.set)
			row := []string{key.workload, key.decoder, strconv.FormatUint(key.cpu, 10), strconv.Itoa(len(runs))}
			for _, metric := range section.metrics {
				row = append(row, format(metric.summarize(runs)))
			}
			running, runtime := coverage(runs)
			row = append(row, format(running), format(runtime))
			writeRow(&out, row)
		}
		out.WriteString("\n")
	}
	out.WriteString("STLI other is the raw event `ls_bad_status2.stli_other`.\n")
	return out.String()
}

func runsInSet(runs map[runID]*runCounters, set uint64) []*runCounters {
	var selected []*runCounters
	for id, run := range runs {
		if id.set == set {
			selected = append(selected, run)
		}
	}
	return selected
}

func (metric metric) summarize(runs []*runCounters) optional {
	values := make([]float64, 0, len(runs))
	for _, run := range runs {
		count := run.events[metric.event]
		if !count.supported {
			return optional{}
		}
		denominator := run.decodedBytes
		if metric.denominator != "" {
			counter := run.events[metric.denominator]
			if !counter.supported || counter.value == 0 {
				return optional{}
			}
			denominator = counter.value
		}
		values = append(values, metric.scale*float64(count.value)/float64(denominator))
	}
	return medianOf(values)
}

func coverage(runs []*runCounters) (running, runtime optional) {
	var runtimes []float64
	for _, run := range runs {
		shortest := math.Inf(1)
		for _, counter := range run.events {
			if counter.runningPct.valid && (!running.valid || counter.runningPct.value < running.value) {
				running = counter.runningPct
			}
			if counter.runtimeNS.valid {
				shortest = min(shortest, counter.runtimeNS.value)
			}
		}
		if !math.IsInf(shortest, 1) {
			runtimes = append(runtimes, shortest/1e6)
		}
	}
	return running, medianOf(runtimes)
}

func medianOf(values []float64) optional {
	if len(values) == 0 {
		return optional{}
	}
	return optional{value: median(values), valid: true}
}

func format(value optional) string {
	if !value.valid {
		return "N/A"
	}
	return strconv.FormatFloat(value.value, 'g', 5, 64)
}

func writeRow(out *strings.Builder, values []string) {
	for _, value := range values {
		out.WriteString("| ")
		out.WriteString(strings.ReplaceAll(value, "|", `\|`))
		out.WriteByte(' ')
	}
	out.WriteString("|\n")
}
