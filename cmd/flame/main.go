// Command flame renders perf script frame-pointer stacks as a static SVG.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	title := flag.String("title", "Decoder flame graph", "SVG title")
	out := flag.String("out", "", "SVG output path ending in .svg")
	binary := flag.String("binary", "", "retain samples with this exact DSO basename")
	flag.Parse()
	extension := filepath.Ext(*out)
	if !strings.EqualFold(extension, ".svg") || strings.ContainsAny(*binary, "/\\") || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(os.Stdin, *title, *out, *binary); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(input io.Reader, title, out, binary string) error {
	profile, err := readPerf(input, binary)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(profile.stacks))
	for stack := range profile.stacks {
		keys = append(keys, stack)
	}
	sort.Strings(keys)
	folded := strings.TrimSuffix(out, filepath.Ext(out)) + ".folded"
	var counts strings.Builder
	for _, stack := range keys {
		fmt.Fprintf(&counts, "%s %d\n", stack, profile.stacks[stack])
	}
	if err := writeFile(folded, counts.String()); err != nil {
		return err
	}
	return writeFile(out, renderSVG(title, keys, profile))
}

func writeFile(path, value string) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".flame-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.WriteString(value)
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), path)
}
