package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/pierrec/lz4/v4"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) < 4 || args[1] != "normal" ||
		!((args[0] == "decode" && len(args) == 5) || (args[0] == "bench" && len(args) == 6)) {
		fmt.Fprintln(os.Stderr, "usage: godec decode normal SRC SIZE DST | godec bench normal SRC SIZE WARMUP ITERS")
		return 1
	}
	size, err := strconv.Atoi(args[3])
	if err != nil || size < 0 || size > 0x7e000000 {
		fmt.Fprintln(os.Stderr, "invalid capacity")
		return 1
	}
	src, err := os.ReadFile(args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	dst := make([]byte, size)
	if args[0] == "decode" {
		n, err := lz4.UncompressBlock(src, dst)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		if err := os.WriteFile(args[4], dst[:n], 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	warmup, warmupErr := strconv.ParseUint(args[4], 10, 64)
	iterations, iterationsErr := strconv.ParseUint(args[5], 10, 64)
	if warmupErr != nil || iterationsErr != nil || iterations == 0 || size == 0 {
		fmt.Fprintln(os.Stderr, "invalid benchmark size or iteration count")
		return 1
	}
	warmSink, ok := decodeLoop(src, dst, warmup)
	if !ok {
		fmt.Fprintln(os.Stderr, "warmup decode returned an error or an unexpected size")
		return 2
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	sink, ok := decodeLoop(src, dst, iterations)
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(warmSink)
	if !ok {
		fmt.Fprintln(os.Stderr, "timed decode returned an error or an unexpected size")
		return 2
	}
	fmt.Printf("%d %d %d %d\n", elapsed.Nanoseconds(), size, sink, after.Mallocs-before.Mallocs)
	return 0
}

func decodeLoop(src, dst []byte, iterations uint64) (uint64, bool) {
	var sink uint64
	for iteration := uint64(0); iteration < iterations; iteration++ {
		n, err := lz4.UncompressBlock(src, dst)
		if err != nil || n != len(dst) {
			return 0, false
		}
		sink += uint64(n) + uint64(dst[iteration%uint64(n)])
	}
	return sink, true
}
