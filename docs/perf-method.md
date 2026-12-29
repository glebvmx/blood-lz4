# Reproduce the v0.1.1 performance measurements

The baseline is Blood v0.1.0, commit `81316b54385d2786372744dbd80153f3470ce0d7`. The selected decoder is commit `6894b21cfb5b91126aafbfea2ece1b0097fe2283`, with the same Blood driver and the same Rattle, Go and C control executables. The measurement host was Linux x86-64 with an AMD Ryzen 9 5900X. The child processes were pinned to logical CPU 21, with SMT sibling 9 and the `powersave` governor. [Baseline metadata](../results/v0.1.1/baseline/raw.json) · [Toolchain and corpus pins](builds.md) · [Selected source](https://github.com/glebvmx/blood-lz4/commit/6894b21cfb5b91126aafbfea2ece1b0097fe2283)

## Runner and fixture identity

Run the commands from the project root on the measurement machine. Use the pinned toolchains and the original runner bytes. Keep the v0.1.0 Blood executable in `.work/pe/controls/blood` and the selected executable in `.work/pe/final/blood`. Both Blood executables were built at their pinned source revisions with `blood build --release --opt 3 driver.main -o bin/blood`. Retain each build separately. Use byte-identical copies of `rattle`, `godec` and `cdec` in both runner directories. The measured Go control used the regular assembly-enabled build. The separate pure Go executable was built once from the same adapter and module with the command below. Reuse the pinned executable on subsequent runs. [Blood and control build procedure](reproduce.md)

```sh
go build -tags noasm -trimpath -o bin/gopure ./cmd/godec
```

Place the retained baseline runners and pure Go executable in `bin/` for the first-call, Go and offset experiments. The released baseline and the pair reports give the expected executable hashes. To check the original layout, run the following before measuring. A digest mismatch needs the matching artifact before the run.

```sh
set -eu
base_ref=81316b54385d2786372744dbd80153f3470ce0d7
after_ref=6894b21cfb5b91126aafbfea2ece1b0097fe2283
base_bin=.work/pe/controls
after_bin=.work/pe/final
out=.work/repro-v0.1.1
mkdir "$out"

for decoder in blood rattle godec cdec; do
  cmp "$base_bin/$decoder" "bin/$decoder"
done
for decoder in rattle godec cdec; do
  cmp "$base_bin/$decoder" "$after_bin/$decoder"
done
sha256sum -c <<'SUMS'
564450a66d6c09470d461d6e2c410f440f9eb7776265462e2c2272e82de73024  .work/pe/controls/blood
35866c96dab8d60c68a92400c9111d87eea53258ffcf7ea0defca02aa2e948af  .work/pe/final/blood
4d5d83b97e0ecbd1c9128bffdf15a0d982fa5595cc7d8c49354b0d33defc16f6  .work/pe/controls/rattle
fc46ae7d63856faab7e4f2481d6c56ca9c62543dd75a8049ad05c74f7c04fd10  .work/pe/controls/godec
71af24d8c248dc4b3ecee27b0245f501e741cd54e315b32bea150b92d34fb895  .work/pe/controls/cdec
dae78f50b83fea939c4acf5eabe228fcd08b0ce67a0cdac4ad84c506b67532dc  bin/gopure
c214c03af8eaacbaa560e3dcd92cb1ce6598a6e28a27c33911ad2e7c9f5708ae  .work/silesia.tgz
SUMS

go run ./cmd/shape -silesia .work/silesia.tgz \
  -run results/v0.1.1/baseline -out "$out/shape" -blocks .work/blocks
```

`shape` regenerates the benchmark matrix, checks the raw and packed SHA-256 values of all 48 blocks against the baseline manifest, and saves the verified raw LZ4 blocks as `<workload>-<bytes>.lz4`. Any existing block must match the same digest. [Fixture composition and digests](../results/v0.1.1/shape/summary.md)

## Full matrix and offset sweep

Run the two matrix stages from the same harness checkout, with 30 observations in a fresh process for each of the six configurations and 48 blocks. The default batch target is 12 ms. The two reports contain 8,640 observations each. The study report checks the CSV and JSON, the full input digests and the unchanged controls.

```sh
go run ./cmd/bench -cpu 21 -samples 30 -bin-dir "$base_bin" \
  -silesia .work/silesia.tgz -revision "$base_ref" -out "$out/baseline"
go run ./cmd/bench -cpu 21 -samples 30 -bin-dir "$after_bin" \
  -silesia .work/silesia.tgz -revision "$after_ref" -out "$out/after"
go run ./cmd/studyreport "$out/baseline" "$out/after" "$out/study"
```

The separate offset sweep uses the baseline Blood binary and four comparison executables. It decodes blocks with one match while varying offsets 1 through 128 and match lengths 16, 64, 256, 4,096 and 65,536 bytes. It targets 1 ms per batch and records 30 observations per cell. Its working set includes the literal history and final literals. [Offset summary](../results/v0.1.1/offsets/summary.csv)

```sh
go run ./cmd/offsets -cpu 21 -samples 30 -batch 1ms -bin-dir bin \
  -decoders blood/normal,rattle/normal,godec,cdec,gopure \
  -offsets 1-128 -lengths 16,64,256,4096,65536 -out "$out/offsets"
```

## Paired comparisons

Each comparison uses the same four 1 MiB blocks in the order repetitive, Silesia, logs and JSON. For each block, `pair` schedules 30 consecutive A/B pairs with 15 A-first and 15 B-first pairs in seeded random order. The warmed runs target 8 ms per side. `-warm=false` starts a fresh process for each observation and records one timed decode with zero warmup iterations. [Paired runner](../cmd/pair/main.go)

| Report | A | B | Mode | Measurement |
|---|---|---|---|---|
| [first](../results/v0.1.1/first/summary.csv) | Go assembly | Blood v0.1.0 | normal | First decode in a fresh process |
| [go-asm](../results/v0.1.1/go-asm/summary.csv) | Go assembly | Go `noasm` | normal | Warmed |
| [paired-final](../results/v0.1.1/paired-final/summary.csv) | Blood v0.1.0 | Selected Blood | normal | Warmed |
| [paired-strict](../results/v0.1.1/paired-strict/summary.csv) | Blood v0.1.0 | Selected Blood | strict | Warmed |
| [paired-first](../results/v0.1.1/paired-first/summary.csv) | Blood v0.1.0 | Selected Blood | normal | First decode in a fresh process |

```sh
pair_run() {
  name=$1
  left=$2
  right=$3
  shift 3
  go run ./cmd/pair -a "$left" -b "$right" -blocks .work/blocks \
    -cpu 21 -samples 30 -batch 8ms -sizes 1048576 \
    -kinds repetitive,silesia,logs,json -out "$out/$name" "$@"
}
pair_run first bin/godec bin/blood -mode normal -warm=false
pair_run go-asm bin/godec bin/gopure -mode normal
pair_run paired-final "$base_bin/blood" "$after_bin/blood" -mode normal
pair_run paired-strict "$base_bin/blood" "$after_bin/blood" -mode strict
pair_run paired-first "$base_bin/blood" "$after_bin/blood" -mode normal -warm=false
```

The exploratory runs used normal mode and the same warm settings. The A and B columns name the measured executable snapshots. Their source revisions come from the recorded experiment commits. Verify the retained historical binary bytes against the SHA-256 columns in the CSVs before running a pair.

| Report | A | B | Change compared with A |
|---|---|---|---|
| [ab-long](../results/v0.1.1/ab-long/summary.csv) | [v0.1.0][baseline] | [long][long] | Double the initialized prefix for long matches using `copy_within`. |
| [ab-prefix](../results/v0.1.1/ab-prefix/summary.csv) | [v0.1.0][baseline] | [prefix][prefix] | Double the initialized prefix with a forward copy loop. |
| [ab-distance](../results/v0.1.1/ab-distance/summary.csv) | [prefix][prefix] | [distance][distance] | Grow the period to at least 512 bytes before copying the rest of a long match at that distance. |
| [ab-tail](../results/v0.1.1/ab-tail/summary.csv) | [distance][distance] | [tail][tail] | End the final 32-byte lane on the match boundary for matches with sufficient distance. |
| [ab-late](../results/v0.1.1/ab-late/summary.csv) | [tail][tail] | [late][late] | Handle short, non-overlapping matches with a guarded copy after the initial probe misses. |
| [ab-split](../results/v0.1.1/ab-split/summary.csv) | [late][late] | [split][split] | Keep general match expansion out of the parser's inline path. |
| [ab-wide](../results/v0.1.1/ab-wide/summary.csv) | [split][split] | [wide][wide] | Extend the independent-match probe to 64 bytes with a guarded second snapshot. |
| [ab-double](../results/v0.1.1/ab-double/summary.csv) | [wide][wide] | [double][double] | Probe two sequences under a shared headroom check. |
| [ab-extend](../results/v0.1.1/ab-extend/summary.csv) | [wide][wide] | [extend][extend] | Load the first match extension unconditionally within the guard and use its value only for extended matches. |
| [ab-skip](../results/v0.1.1/ab-skip/summary.csv) | [wide][wide] | [skip][skip] | Branch around the literal snapshot for zero literals. |
| [ab-literal](../results/v0.1.1/ab-literal/summary.csv) | [wide][wide] | [literal][literal] | Use a bounded 32-byte snapshot in the short-literal fallback. This is the selected Blood executable. |
| [ab-inner](../results/v0.1.1/ab-inner/summary.csv) | [literal][literal] | [inner][inner] | Use a dedicated inner loop for consecutive independent sequences. |
| [ab-litprobe](../results/v0.1.1/ab-litprobe/summary.csv) | [literal][literal] | [litprobe][litprobe] | Accept a single literal-length extension in the initial probe. |
| [ab-outline](../results/v0.1.1/ab-outline/summary.csv) | [literal][literal] | [outline][outline] | Keep the checked length-extension parser out of line. |

[baseline]: https://github.com/glebvmx/blood-lz4/commit/81316b54385d2786372744dbd80153f3470ce0d7
[long]: https://github.com/glebvmx/blood-lz4/commit/7fcec499dfa39ad9a908114d6bf99ad5c7c733e6
[prefix]: https://github.com/glebvmx/blood-lz4/commit/a87fe9863f0027024e59a259f0f709999b7d3200
[distance]: https://github.com/glebvmx/blood-lz4/commit/b9fc80e9c218787b0fe2a80bb90fac022140dd53
[tail]: https://github.com/glebvmx/blood-lz4/commit/a68ed42abe6a17219d286349d72d1de80721255d
[late]: https://github.com/glebvmx/blood-lz4/commit/c51e5e6fabf0b993443f47160929a92bfb357168
[split]: https://github.com/glebvmx/blood-lz4/commit/8da9f2aaac79c62dbb1c499f0e74bb76d803b4b9
[wide]: https://github.com/glebvmx/blood-lz4/commit/8f6509aabb33049c0f2f9e8a1e424afce5711f99
[double]: https://github.com/glebvmx/blood-lz4/commit/7c6530c2067014ef25c27546e0b375649fd017a5
[extend]: https://github.com/glebvmx/blood-lz4/commit/9e7fb90a7bd9682cf7974dec69009d3e22b0664a
[skip]: https://github.com/glebvmx/blood-lz4/commit/676b95a310d617d3f285dbcd99eacb97f011bc40
[literal]: https://github.com/glebvmx/blood-lz4/commit/6894b21cfb5b91126aafbfea2ece1b0097fe2283
[inner]: https://github.com/glebvmx/blood-lz4/commit/bade69b9ddb3296613318d54b731cb4fd6722af5
[litprobe]: https://github.com/glebvmx/blood-lz4/commit/6b469bde1840d54681c560878eb31bbb20edb0e2
[outline]: https://github.com/glebvmx/blood-lz4/commit/fe5cbd1088763920ed2cc492b3ec48b470eb3327

```sh
awk -F, 'FNR == 2 { print $7 "  " $6; print $9 "  " $8 }' \
  results/v0.1.1/ab-*/summary.csv | sort -u | sha256sum -c -

while read -r name left right; do
  pair_run "$name" ".work/pe/$left" ".work/pe/$right" -mode normal
done <<'PAIRS'
ab-long controls/blood long
ab-prefix controls/blood prefix
ab-distance prefix distance
ab-tail distance tail
ab-late tail late
ab-split late split
ab-wide split wide
ab-double wide double
ab-extend wide extend
ab-skip wide skip
ab-literal wide literal
ab-inner literal inner
ab-litprobe literal litprobe
ab-outline literal outline
PAIRS
```

## Timing and interpretation

- Before timing, the harness verifies the full decoded bytes for each runner. The timed loop verifies length and adds the length and byte at `iteration % size` to an observable checksum. The harness checks the returned checksum. This makes decoded data observable to the optimizer and adds a small cost per iteration. The Blood driver also passes the checksum through `black_box`.
- The timer covers the decode loop, including its length and checksum operations. Process startup, file reads, buffer preparation, warmup and reporting occur outside that interval. Warmed runs reuse source and destination buffers. First-call measurements describe a new process after input and buffer setup. CPU cache state and page residency are uncontrolled, and a first call can include destination page faults.
- Blood reports the heap allocation-counter delta for the timed batch. Go reports the runtime allocation delta using counters read around the timed batch. The C runner allocates its buffers before timing and reports zero heap allocations in `LZ4_decompress_safe`. Rattle allocation counts are N/A. The full matrix records peak RSS for the whole child process through GNU Time.
- Latency is elapsed ns divided by timed decodes. Throughput uses decompressed bytes and binary MiB. The full study reports medians and IQR from interpolated quantiles and p95 by nearest rank. In paired reports, the speedup is the median of each pair's A latency divided by B latency. A value above 1 favors B.
- The nominal 95% intervals use the 10th and 21st order statistics at 30 observations, with 95.723% binomial coverage under independent continuous observations. The full matrix uses these ranks for per-run medians. The paired reports use them for the median of the within-pair ratios. CPU pinning and randomized order reduce scheduling and order effects. The host was shared, so load, frequency, cache state and dependency between observations can still affect the results. The intervals cover sampling variation under their model and carry no multiple-comparison adjustment. [Baseline load record](../results/v0.1.1/baseline/load.txt)

## Follow-up experiments

The change in machine load prompted two additional full paired comparisons. Each has 1,440 pairs, including the four primary 1 MiB cases. They are independent runs. Keep the earlier four-case comparisons separate when interpreting the confidence intervals. The selected executable also ran the single-match sweep, adding 19,200 observations. To investigate the small-block losses, we ran the saved binaries along the seven retained steps on the affected workloads.

```sh
go run ./cmd/offsets -cpu 21 -out "$out/offsets-final" -samples 30 \
  -bin-dir "$after_bin" -decoders blood/normal -offsets 1-128 \
  -lengths 16,64,256,4096,65536 -batch 1ms

for mode in normal strict; do
  go run ./cmd/pair -a "$base_bin/blood" -b "$after_bin/blood" \
    -blocks .work/blocks -out "$out/paired-matrix-$mode" \
    -cpu 21 -samples 30 -batch 8ms -mode "$mode" \
    -sizes 64,1024,4096,65536,1048576,16777216 \
    -kinds zeroes,repetitive,random,json,logs,silesia,literal-heavy,match-heavy
done

for pair in controls/blood:prefix prefix:distance distance:tail tail:late late:split split:wide wide:literal; do
  go run ./cmd/pair -a ".work/pe/${pair%:*}" -b ".work/pe/${pair#*:}" \
    -blocks .work/blocks -cpu 21 -batch 8ms -samples 30 -mode normal \
    -kinds zeroes,match-heavy -sizes 64,1024,4096 -out "$out/small-${pair#*:}"
done
```

[CPU counters, annotated disassembly and flame graphs](perf-counters.md) · [Results](performance.md) · [Результаты](performance.ru.md)
