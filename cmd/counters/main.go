// SPDX-License-Identifier: Apache-2.0

// Command counters summarizes the whole-process perf counts from cmd/pmu.
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

const blockBytes = 1048576

type cell struct {
	workload, decoder string
	cpu               uint64
}

type runID struct {
	set, repeat uint64
}

type observation struct {
	value                 uint64
	supported             bool
	runtimeNS, runningPct optional
}

type optional struct {
	value float64
	valid bool
}

type runCounters struct {
	decodedBytes uint64
	events       map[string]observation
}

type dataset map[cell]map[runID]*runCounters

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: counters counts.csv")
		os.Exit(1)
	}
	if err := summarize(os.Args[1], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "counters:", err)
		os.Exit(1)
	}
}

func summarize(path string, out io.Writer) error {
	input, err := os.Open(path)
	if err != nil {
		return err
	}
	defer input.Close()
	data, err := readCounts(input)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, render(data))
	return err
}

func readCounts(input io.Reader) (dataset, error) {
	reader := csv.NewReader(input)
	head, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	columns, err := indexColumns(head)
	if err != nil {
		return nil, err
	}
	data := make(dataset)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if err := data.addRow(row, columns); err != nil {
			line, _ := reader.FieldPos(0)
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
	}
	if len(data) == 0 {
		return nil, errors.New("no counter observations")
	}
	return data, nil
}

func indexColumns(header []string) (map[string]int, error) {
	columns := make(map[string]int, len(header))
	for i, name := range header {
		if _, exists := columns[name]; exists {
			return nil, fmt.Errorf("duplicate CSV column %q", name)
		}
		columns[name] = i
	}
	for _, name := range []string{
		"decoder", "workload", "repeat", "set", "cpu", "warmup", "iterations", "event", "value", "runtime_ns", "running_pct",
	} {
		if _, exists := columns[name]; !exists {
			return nil, fmt.Errorf("missing CSV column %q", name)
		}
	}
	return columns, nil
}

func (data dataset) addRow(row []string, columns map[string]int) error {
	get := func(name string) string { return strings.TrimSpace(row[columns[name]]) }
	numbers := make(map[string]uint64)
	for _, field := range []string{"cpu", "set", "repeat", "warmup", "iterations"} {
		value, err := strconv.ParseUint(get(field), 10, 64)
		if err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
		numbers[field] = value
	}
	warmup, iterations := numbers["warmup"], numbers["iterations"]
	const maxBlocks = math.MaxUint64 / blockBytes
	if numbers["repeat"] == 0 || iterations == 0 || warmup > maxBlocks || iterations > maxBlocks-warmup {
		return errors.New("invalid repeat or decoded byte count")
	}
	key := cell{workload: get("workload"), decoder: get("decoder"), cpu: numbers["cpu"]}
	id := runID{set: numbers["set"], repeat: numbers["repeat"]}
	name := strings.TrimSuffix(strings.ToLower(get("event")), ":u")
	if key.workload == "" || key.decoder == "" || name == "" {
		return errors.New("missing workload, decoder, or event")
	}
	counter, err := parseCounter(get("value"), get("runtime_ns"), get("running_pct"))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	runs := data[key]
	if runs == nil {
		runs = make(map[runID]*runCounters)
		data[key] = runs
	}
	decodedBytes := blockBytes * (warmup + iterations)
	run := runs[id]
	if run == nil {
		run = &runCounters{decodedBytes: decodedBytes, events: make(map[string]observation)}
		runs[id] = run
	} else if run.decodedBytes != decodedBytes {
		return errors.New("inconsistent byte counts within one process observation")
	}
	if _, exists := run.events[name]; exists {
		return fmt.Errorf("duplicate event %q for set %d repeat %d", name, id.set, id.repeat)
	}
	run.events[name] = counter
	return nil
}

func parseCounter(value, runtime, running string) (observation, error) {
	if value == "N/A" {
		return observation{}, nil
	}
	count, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return observation{}, fmt.Errorf("value: %w", err)
	}
	nanoseconds, err := parseQuality(runtime)
	if err != nil {
		return observation{}, fmt.Errorf("runtime_ns: %w", err)
	}
	percentage, err := parseQuality(strings.TrimSpace(strings.TrimSuffix(running, "%")))
	if err != nil {
		return observation{}, fmt.Errorf("running_pct: %w", err)
	}
	if percentage.value > 100 {
		return observation{}, fmt.Errorf("running_pct above 100: %q", running)
	}
	return observation{value: count, supported: true, runtimeNS: nanoseconds, runningPct: percentage}, nil
}

func parseQuality(text string) (optional, error) {
	if text == "" || text == "N/A" {
		return optional{}, nil
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return optional{}, fmt.Errorf("invalid nonnegative number %q", text)
	}
	return optional{value: value, valid: true}, nil
}

func median(values []float64) float64 {
	slices.Sort(values)
	middle := len(values) / 2
	if len(values)%2 == 0 {
		return (values[middle-1] + values[middle]) / 2
	}
	return values[middle]
}
