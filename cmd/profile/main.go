// Command profile generates two diagnostic blocks and samples the current
// Blood source. Run separately from the timed matrix.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

func main() {
	if err := profile(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func profile() error {
	if err := os.MkdirAll(".work", 0755); err != nil {
		return err
	}
	for _, kind := range []string{"match-heavy", "literal-heavy"} {
		data := corpus.Synthetic(kind, 1<<20)
		var block []byte
		if kind == "match-heavy" {
			block = corpus.MatchBlock(data)
		} else {
			block = corpus.LiteralBlock(data)
		}
		path := filepath.Join(".work", kind+".lz4")
		if err := os.WriteFile(path, block, 0644); err != nil {
			return err
		}
		fmt.Println(kind)
		cmd := exec.Command("blood", "profile", "driver.main", "--release", "--sample",
			"--sampler", "sigprof", "--no-checksum", "--", "bench", "normal", path, "1048576", "5", "1200")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}
