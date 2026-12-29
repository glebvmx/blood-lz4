// Command hot extracts sanitized hot symbols, offsets and flame graphs from perf.data files.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type config struct {
	dir   string
	out   string
	symfs string
	flame string
}

type recording struct {
	decoder  string
	workload string
	file     string
}

func (r recording) name() string { return r.decoder + "-" + r.workload }

type result struct {
	recording
	report       reportResult
	samples      uint64
	runnerLeaves uint64
	offsets      []offsetCount
}

var recordingName = regexp.MustCompile(`^(blood|rattle|godec|gopure|cdec)-([a-z0-9]+(?:-[a-z0-9]+)*)\.data$`)

func main() {
	var c config
	flag.StringVar(&c.dir, "dir", "", "directory with decoder-workload.data recordings")
	flag.StringVar(&c.out, "out", "", "output directory for sanitized summaries and flame graphs")
	flag.StringVar(&c.symfs, "symfs", "", "absolute perf symbol root for Blood only")
	flag.StringVar(&c.flame, "flame", "bin/flame", "compiled flame graph command")
	flag.Parse()
	if c.dir == "" || c.out == "" || c.flame == "" ||
		(c.symfs != "" && !filepath.IsAbs(c.symfs)) || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(c); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(c config) error {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return err
	}
	var recordings []recording
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".data") {
			continue
		}
		match := recordingName.FindStringSubmatch(entry.Name())
		if match == nil || entry.IsDir() {
			return fmt.Errorf("unexpected .data entry %q", entry.Name())
		}
		recordings = append(recordings, recording{match[1], match[2], filepath.Join(c.dir, entry.Name())})
	}
	if len(recordings) == 0 {
		return fmt.Errorf("no decoder-workload.data recordings in the input directory")
	}
	if err := os.MkdirAll(filepath.Join(c.out, "flame"), 0o755); err != nil {
		return err
	}

	results := make([]result, 0, len(recordings))
	for _, r := range recordings {
		row, err := inspect(c, r)
		if err != nil {
			return fmt.Errorf("%s: %w", r.name(), err)
		}
		results = append(results, row)
	}
	return writeReports(c.out, results)
}

func inspect(c config, r recording) (result, error) {
	reportData, err := perf(c, r, "report", "--stdio", "--no-children", "-g", "none", "--percent-limit", "0.5")
	if err != nil {
		return result{}, err
	}
	report := parseReport(reportData, r.decoder)
	script, err := perf(c, r, "script", "-F", "comm,ip,sym,symoff,dso")
	if err != nil {
		return result{}, err
	}
	samples, runnerLeaves, offsets, err := parseOffsets(script, r.decoder)
	if err != nil {
		return result{}, err
	}

	stacks, err := perf(c, r, "script", "-F", "comm,ip,sym,dso")
	if err != nil {
		return result{}, err
	}
	graph := filepath.Join(c.out, "flame", r.name()+".svg")
	cmd := exec.Command(c.flame, "-binary", r.decoder, "-title", r.decoder+" · "+r.workload, "-out", graph)
	cmd.Stdin = bytes.NewReader(stacks)
	if err := cmd.Run(); err != nil {
		return result{}, fmt.Errorf("flame graph: %w", err)
	}
	return result{r, report, samples, runnerLeaves, offsets}, nil
}

func perf(c config, r recording, args ...string) ([]byte, error) {
	args = append(args, "-i", r.file)
	if r.decoder == "blood" && c.symfs != "" {
		args = append(args, "--symfs", c.symfs)
	}
	cmd := exec.Command("perf", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("perf %s: %w", args[0], err)
	}
	return data, nil
}
