# Reproduce the v0.1.0 LZ4 Block benchmark

For v0.1.1 see the [30-sample protocol and paired experiments](perf-method.md) and [CPU profiling](perf-counters.md).

Use a Linux benchmark host with `taskset`, Go 1.22 or later, and the release runners from the same source revision. GNU Time is required for peak RSS. Run the baseline and the optimized version on the same logical CPU and record the kernel, CPU configuration, load, compiler versions, compiler flags, and binary hashes. Prefer a CPU whose SMT sibling is idle.

The comparison uses **liblz4 v1.12.0** at commit `36f36d0f3e59668936da3d2b3a48e85cd1613062`. The source archive for that commit has SHA-256 `b72b59238b072c7d74a0f041e268debdd7f7b1d9fd76ca3b104d8e33a52b2396`. The Go module is **pierrec/lz4/v4 v4.2.0** at commit `cfe76d53e0b97945ca29f44db14a7bf72d2238fc`, verified through `go.sum`. [liblz4 source](https://github.com/lz4/lz4/tree/36f36d0f3e59668936da3d2b3a48e85cd1613062) · [Go source](https://github.com/pierrec/lz4/tree/cfe76d53e0b97945ca29f44db14a7bf72d2238fc)

The following commands load the pinned corpus, build the Go and C comparison adapters, and run the benchmark. Set `LZ4_DIR` to the verified liblz4 source directory, `CPU` to the allocated logical CPU, and place the compiled Blood and Rattle runners in `bin/`.

```sh
mkdir -p bin .work
curl -fL -o .work/silesia.tar.gz \
  https://codeload.github.com/MiloszKrajewski/SilesiaCorpus/tar.gz/3f3fa2cdbbb3795c903b74e774acb309e1360337
sha256sum --check <<'SHA256'
c214c03af8eaacbaa560e3dcd92cb1ce6598a6e28a27c33911ad2e7c9f5708ae  .work/silesia.tar.gz
SHA256
go build -trimpath -o bin/godec ./cmd/godec
go build -trimpath -o bin/bench ./cmd/bench
clang -O3 -DNDEBUG -I "$LZ4_DIR/lib" \
  bench/c/main.c "$LZ4_DIR/lib/lz4.c" -o bin/cdec
bin/bench -cpu "$CPU" -out .work/baseline -silesia .work/silesia.tar.gz -revision "$(git rev-parse HEAD)"
```

Use a fresh output directory for each run. Build the baseline at `0dc7e562bac3124ded805a09e9d50f6bef4ab483`. In the same working directory switch to `f4f19d3373f94718e5b6b1ebfd7d8bbae5f361e1`, rebuild only Blood with the same compiler flags, rerun the correctness checks and repeat the full six-mode command with `-out .work/optimized`. Keep the three existing control executables. Run `go run ./cmd/compare .work/baseline .work/optimized` to check the pair.

`-samples` accepts 10 or more observations per case and mode. Its default is 20, required for the published comparison. `-batch` controls the target per observation and defaults to 12 ms. `-revision` records the benchmark source revision. A successful run has both raw and summary files. An interrupted run may leave a partial `raw.csv`.

## Workloads

The driver generates one raw LZ4 Block fixture per workload at 64 B, 1 KiB, 4 KiB, 64 KiB, 1 MiB, and 16 MiB. It compresses zeroes, repetitive strings, seeded random bytes, synthetic JSON, synthetic logs, and Silesia data using the pinned Go compressor with its full compression-bound capacity. JSON padding preserves valid JSON at each byte size. The log workload is the exact-length prefix of a generated log stream.

The Silesia fixture concatenates seeded windows from the 12 corpus members in name order. Each contributes an equal share within one byte, with the first members receiving any remainder. Raw JSON records each member, offset and length. Download the historical corpus mirror separately. The report includes digests and window descriptions. [Silesia mirror](https://github.com/MiloszKrajewski/SilesiaCorpus/tree/3f3fa2cdbbb3795c903b74e774acb309e1360337)

The two diagnostic workloads use an explicit literal-only block and a block containing one offset-1 match followed by five final literals. They exercise the literal-copy loop and the long overlapping-match path. [LZ4 Block format](https://github.com/lz4/lz4/blob/36f36d0f3e59668936da3d2b3a48e85cd1613062/doc/lz4_Block_format.md)

## Measurement

Every compared mode decodes the fixture to a file once, and the driver checks the full output byte for byte. The driver estimates an iteration count in unpublished calibration runs and then starts independent processes in seeded shuffled mode order for each case. Every runner is pinned to the same CPU, reads the block before the timer, allocates a reusable destination and warms up before timing.

The timed loop decodes the block, checks its length and adds the length and one output byte to a checksum per iteration. The driver checks the returned checksum against the fixture. Process startup, file I/O, fixture generation, timing of heap counters and summary generation take place outside the measured loop. These are hot-buffer decode measurements.

Raw CSV contains one row per independent process. Raw JSON also contains fixture and environment metadata. The reports use elapsed nanoseconds divided by iterations for ns/block and equivalent decompressed MiB/s. The median and interquartile range use linear interpolation over the independent observations. p95 uses nearest rank. The latency percentile describes the slow tail of process-average observations.

Go records the heap allocation-counter delta around the timed batch. The C adapter reports zero because its buffers are allocated before the loop and `LZ4_decompress_safe` uses no heap allocation. Allocation metrics for runners without counters are N/A. Peak RSS is the largest GNU Time reading across measured processes and includes startup, codec state and buffers. It is N/A if GNU Time is unavailable or does not produce a positive reading. Binary bytes are the sizes of the files invoked by the driver. Record separate build timings, options and runtime artifacts alongside the benchmark outputs when the build system exposes them. [GNU Time manual](https://www.gnu.org/software/time/manual/time.html)

## Runner interface

```text
RUNNER decode MODE SRC CAPACITY DST
RUNNER bench MODE SRC CAPACITY WARMUP ITERATIONS
```

Decode writes the decoded bytes to `DST` and returns exit 0. A rejected block returns exit 2. I/O and usage errors return exit 1. Bench writes three decimal fields for the elapsed nanoseconds, decoded size and unsigned 64-bit checksum, followed by an optional total allocation count. Its checksum starts at zero and adds the output size and the byte at `iteration % size` every iteration. The configured iteration bounds keep this sum within u64. Iteration numbering starts at zero in each warmup and timed batch.

## Intermediate revision

The first optimization at `47054027e91738236545a2b5743d23e858d692d4` is in
[results/lanes](../results/lanes/summary.md). To reproduce all three runs,
measure it between the baseline and final revision, changing the output
directory to `.work/lanes`. The release includes the separate
[comparison with the baseline](../results/lanes/comparison.md).
