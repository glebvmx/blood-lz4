# How a 56-byte dependency limited Blood LZ4

[Русский](performance.ru.md) · [Protocol and 14 experiments](perf-method.md) · [PMU commands](perf-counters.md) · [Full comparison](../results/v0.1.1/report/comparison.md)

The repetitive 1 MiB block contains **one match of 1,048,500 bytes**. Copying forward from an initialized prefix yielded 7.42× in isolation. Across all changes, v0.1.1 achieved an 8.31× speedup over v0.1.0 in warmed pairs. Nearly all 35,848 JSON sequences already fit the old fast path. JSON showed no clear gain in warmed pairs and a 1.096× speedup [1.036–1.178] on first calls in fresh processes.

## Repeating the baseline on a Ryzen 9 5900X

Throughput below is median decoded MiB/s, normal mode. The first two columns of measurements list Blood, Rattle, Go and C in that order. The last column uses 30 separate interleaved pairs of the two Blood versions on the same machine. Its statistic is the median latency ratio within pairs, with a nominal 95% interval.

| 1 MiB | v0.1.0 published | v0.1.0 repeated | Blood v0.1.1 [95% CI] | Target | Paired speedup [95% CI] |
|---|---|---|---|---:|---|
| repetitive | 6292 / 6317 / 55739 / 6952 | 6303 / 6311 / 54348 / 6973 | 54049 [42872–55249] | 50000 | 8.31 [7.83–8.54] |
| Silesia | 2621 / 4237 / 4825 / 4720 | 2296 / 3692 / 4389 / 4271 | 3364 [3170–3694] | 4800 | 1.39 [1.31–1.47] |
| logs | 2570 / 3775 / 5502 / 4875 | 2690 / 3921 / 5405 / 4864 | 5393 [4737–5989] | 4000 | 1.36 [1.26–1.38] |
| JSON | 9092 / 11698 / 9672 / 6202 | 7060 / 8802 / 7791 / 5515 | 9138 [7351–10910] | 11500 | 1.001 [0.993–1.021] |

Two medians meet their goals. Only logs clears the target across the interval. In the [final matrix](../results/v0.1.1/optimized/summary.md) Go reaches 95,235 MiB/s on repetitive, 1.76× Blood. On Silesia, Blood trails Go by 24% and C by 24%. On logs it trails Go by 21%. Rattle leads Blood by 23% on JSON. The Silesia measurement covers a fixed sample. Other sizes and data, including literal-heavy and match-heavy blocks, have their own rows in the matrix.

Both runs used logical CPU 21, a shared SMT core, and the same unmodified control binaries. One-minute load at the start fell from [32.31](../results/v0.1.1/baseline/load.txt) to [14.17](../results/v0.1.1/optimized/load.txt). Even unchanged Go gained 1.75× on repetitive between runs. Subtracting a universal correction for load would be misleading. The [normal](../results/v0.1.1/paired-final/summary.csv) and [Strict](../results/v0.1.1/paired-strict/summary.csv) pairs balance which executable runs first. Strict speedups were 7.94×, 1.34×, 1.37× and 1.01× in table order.

### What the clock sees

* The original and repeated manifests agree on all 48 raw and packed SHA-256 pairs. Both 8,640-observation runs used the same precompressed bytes. Full byte comparison preceded timing. The [Blood loop](../src/driver.blood) checks output length and adds length plus a rotating output byte on every call, then passes the sum through `black_box`. The harness verifies the returned sum. An observable checksum, retained calls in machine code and sampled decoder instructions provide complementary evidence against dead-code elimination. The checksum by itself cannot certify every byte.
* Timing excludes process launch, disk I/O, fixture preparation and warmup. Buffers are reused. The elapsed time includes length checks and checksum arithmetic. p95 describes process averages, including the slow tail for ns/block and the fast tail for throughput. For example, repetitive latency fell from 158,660 to 18,503 ns/block with a final p95 of 37,754 and IQR of 7,699 ns. [CSV with dispersion, RSS and allocation counts](../results/v0.1.1/optimized/summary.csv) · [Raw JSON](../results/v0.1.1/optimized/raw.json) · [Both runs with confidence intervals](../results/v0.1.1/report/summary.json)
* [First calls in fresh processes](../results/v0.1.1/paired-first/summary.csv) gave only 1.50× on repetitive, 1.18× on Silesia and logs, and 1.10× on JSON. Buffer initialization, page residency and runtime behavior vary across languages, as seen in the [Go versus Blood first-call run](../results/v0.1.1/first/summary.csv). Warm batches favor cache reuse. We did not flush caches, count page faults separately or establish a cold-cache latency.

## Why Go led by 8.86×

The original ratio was 55,739 / 6,292. The repeat gave 8.62×. The [4,194-byte compressed input](../results/v0.1.1/shape/shape.csv) has two sequences, a distance of 56 and almost all output in one overlapping match. Parsing a second token can explain very little of the gap.

The [old Blood listing](../results/v0.1.1/codegen/controls-blood.txt) contains this loop body.

```asm
adb2  vmovups ymm0,YMMWORD PTR [r15+rdx]
adb8  vmovups YMMWORD PTR [r15+rbx],ymm0
```

For an output position P, the load covers [P−56, P−24). It crosses the store boundary at P−32. Once the loop is running, parts of the load come from two very recent stores. The store instruction at `decode_into+0x12b8` accounted for 750 of 928 [cycle samples](../results/v0.1.1/pmu-base/stacks/leaf-offsets.csv). A sample can skid to a nearby instruction. [Rattle](../results/v0.1.1/codegen/rattle.txt) had a similar 32-byte store at 0x161dc with 45.3% of its samples. [C](../results/v0.1.1/codegen/cdec.txt) concentrated 79.7% at the 16-byte store at 0xb54d. The timing and instruction evidence is consistent with a store-to-load forwarding bottleneck.

[Go amd64](https://github.com/pierrec/lz4/blob/cfe76d53e0b97945ca29f44db14a7bf72d2238fc/internal/lz4block/decode_amd64.s#L472) expands short periods, then uses a multiple of the period at least 512 bytes behind the destination for long runs. Its [AVX2 loop](../results/v0.1.1/codegen/annotate-go-repetitive.txt) copies two 32-byte vectors per step. The [generic path](https://github.com/pierrec/lz4/blob/cfe76d53e0b97945ca29f44db14a7bf72d2238fc/internal/lz4block/decode_go.go#L114) doubles the initialized prefix with Go `copy`. It spends 90.76% of self overhead in [runtime.memmove](../results/v0.1.1/codegen/annotate-gopure-repetitive.txt), which itself uses vector instructions. Disabling the decoder assembly still leaves runtime SIMD. The [paired Go comparison](../results/v0.1.1/go-asm/summary.csv) measured 96,056 versus 54,579 MiB/s and an assembly/generic latency ratio of 0.578 [0.569–0.592]. Both paths avoid the persistent 56-byte dependency.

| Repetitive | cycles/B | instructions/B | IPC | STLI other/B | cache misses/B |
|---|---:|---:|---:|---:|---:|
| Blood v0.1.0 | 0.6770 | 0.736 | 1.09 | 0.037375 | 0.000466 |
| Rattle | 0.6704 | 0.145 | 0.22 | 0.090413 | 0.000559 |
| Go amd64 | 0.0752 | 0.184 | 2.45 | 0.002410 | 0.007159 |
| Go generic | 0.0938 | 0.139 | 1.48 | 0.000042 | 0.004458 |
| C | 0.6126 | 0.247 | 0.40 | 0.132000 | 0.000532 |
| Blood v0.1.1 | 0.0865 | 0.209 | 2.41 | 0.000045 | 0.000454 |

The Zen 3 event `ls_bad_status2.stli_other` is a proxy for store/load interaction. Its sharp decline in Blood accompanied a large drop in cycles/B while cache misses/B changed little. This event cannot assign an exact number of lost cycles to a specific load. PMU results are whole-process user-space medians from three repetitions per event set on CPU 19, with some concurrent work during baseline. Backend stalls were unavailable. [Baseline counters](../results/v0.1.1/pmu-base/summary.md) · [Final counters](../results/v0.1.1/pmu-after/summary.md)

### Varying the offset

A 128-byte literal history, one match and five terminal literals let us vary offset 1–128 independently of match length. Thirty processes per cell covered lengths 16, 64, 256, 4096 and 65536. This table shows medians in MiB/s at length 65536. The two sweeps took place separately, so comparison across offsets within a run is especially useful.

| Offset | Old Blood | Rattle | Go amd64 | Go generic | C | New Blood |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 70742 | 44692 | 57203 | 53915 | 54394 | 98675 |
| 7 | 5207 | 5493 | 37688 | 57441 | 58079 | 45097 |
| 32 | 11817 | 12865 | 67122 | 57767 | 61716 | 44756 |
| 48 | 6428 | 6331 | 50863 | 56671 | 60760 | 50966 |
| 56 | 6190 | 6351 | 49771 | 55477 | 57385 | 45433 |
| 64 | 19617 | 24448 | 64269 | 55719 | 64771 | 36309 |

Distance 1 uses a fill. Moving from 56 to 64 aligned the baseline Blood loads with previous stores and more than tripled throughput. Differences from the 1 MiB block, notably C at 56, show that offset alone cannot predict performance across block layouts. At distance 56 a 256-byte match took 48.8 ns before and 51.6 ns after, while a 4096-byte match fell from 637 to 153 ns. Growing the prefix has a cost. [96,000 observations](../results/v0.1.1/offsets/raw.csv) · [19,200 candidate observations](../results/v0.1.1/offsets-final/raw.csv)

## Short sequences and the remaining gap

The [composition model](../results/v0.1.1/shape/summary.md) describes the v0.1.0 probe. “Hit” below means a sequence would take its guarded path. The arrows compare the measured Blood versions. Branch misses are per 1,000 decoded bytes.

| 1 MiB | Sequences | Literals | Hit | cycles/B | instructions/B | Branch misses | Frontend stalled cycles/B |
|---|---:|---:|---:|---|---|---|---|
| Silesia | 53,171 | 38.25% | 84.73% | 1.836 → 1.022 | 4.66 → 3.62 | 22.01 → 13.58 | 0.166 → 0.066 |
| logs | 59,737 | 2.39% | 80.09% | 1.494 → 0.813 | 5.04 → 3.79 | 4.59 → 2.60 | 0.079 → 0.011 |
| JSON | 35,848 | 0.88% | 99.60% | 0.569 → 0.449 | 2.23 → 2.22 | 0.126 → 0.144 | 0.018 → 0.004 |

* **Silesia** has only 0.29% overlapping matches. Scalar tails cover 12.33% of matched bytes. The baseline byte store at 0xae03 accounted for 13.26% of samples. A guarded short-match snapshot after longer literals and a bounded 32-byte literal copy reduce fallback work. The final process still executes 3.62 instructions/B, versus 2.40 for Rattle and 2.11 for Go. Cache misses/B actually grew from 0.00125 to 0.00136.
* **Logs** have 11,886 matches longer than 32 bytes and no overlapping matches in this block. The same byte store took 5.60% of samples. Extending the probe to 64 bytes with a second exact-end snapshot gave [1.34× over the previous step](../results/v0.1.1/ab-wide/summary.csv). Branches/B fell from 1.40 to 0.96 across all changes. Go still uses 0.58.
* **JSON** has just 135 matches over 32 bytes. The old 32-byte store at 0x9d44 already dominated the samples at 15.98%. Rattle's compact parser used 1.39 instructions/B and 0.26 branches/B. Blood still uses 2.22 and 0.55 despite high IPC. The separate PMU runs show fewer cycles/B. Both paired timing studies include parity in their JSON intervals.

### Choosing the implementation

For matches of at least 256 bytes, [Blood](../src/block.blood) copies forward from an initialized prefix. Each complete step doubles the effective period until it reaches at least 512 or the match ends. At offset 56 this produces 112, 224, 448, then 896. The rest uses a forward loop at the enlarged distance. Offset 1 keeps its existing fill. The [first attempt](../results/v0.1.1/ab-long/summary.csv) used `copy_within`, which copies backwards for a higher destination in the pinned library. It gave 0.77× on repetitive. Forward copying produced [7.42×](../results/v0.1.1/ab-prefix/summary.csv) over v0.1.0, and [distance promotion](../results/v0.1.1/ab-distance/summary.csv) added 1.12× in its own paired comparison. Do not multiply these independent estimates.

The [selected machine code](../results/v0.1.1/codegen/final-blood-llvm.txt) isolates `expand` with `@inline(never)`. The parser's stack reservation fell from 0x128 to 0x38 bytes, with a separate 0xf8 in the callee. The original parser reloaded a pointer from [rbp−0x30] at 0x9d05. Stack traffic is evidence of register pressure, although a stack slot may also hold an addressable local. We have no exact spill count. The final probe requires 17 available input bytes after the token and 78 output bytes, and verifies independence before either match snapshot. Exact fallback paths handle smaller slices. The [compiler report](../results/v0.1.1/codegen/prove.txt) retains 13 BIR checks in the parser, 23 in expansion and one in length parsing. These obligations do not map one-to-one to machine branches. Removing safety checks was outside the experiment.

[All A/B runs](perf-method.md) include rejected changes. Probing twice slowed JSON to 0.92×, a dedicated inner loop to 0.80× and outlining length parsing to 0.91×. The selected version keeps the bounded literal fallback. [Flame graphs before](../results/v0.1.1/pmu-base/stacks/summary.md) · [Flame graphs after](../results/v0.1.1/pmu-after/stacks/summary.md) · [Disassembly and annotations](../results/v0.1.1/codegen/)

### Regression check

All 96 Blood medians improved in the separate full runs. The more informative interleaved full-matrix comparison found **eight losses in Normal and nine in Strict** with the entire individual interval below 1. Intervals were above 1 in 21 and 26 cases respectively. There is no correction for multiple comparisons. Each of these two studies used 48 blocks and 30 pairs per block. They also confirm the direction of the main repetitive, Silesia and logs results.

| Mode | Slower cases by paired interval |
|---|---|
| [Normal](../results/v0.1.1/paired-matrix-normal/summary.csv) | zeroes 64 B, 1/4/64 KiB · JSON 64 KiB · match-heavy 64 B, 1 KiB, 1 MiB |
| [Strict](../results/v0.1.1/paired-matrix-strict/summary.csv) | zeroes 64 B, 1/4/64 KiB · JSON 4/64 KiB · literal-heavy 4 KiB · match-heavy 64 B, 1 KiB |

For 1 KiB zeroes, Normal rose from 28.1 to 33.6 ns/block with a paired ratio of 0.823 [0.806–0.848]. A separate sweep of saved binaries found its largest step down at [out-of-line expansion](../results/v0.1.1/small-split/summary.csv), 0.903 [0.878–0.925]. The call adds fixed work to a very short decode. Other steps also cost time. We kept the split for its gains on larger sequences and disclose this trade-off for applications processing small blocks.

### Correctness boundary

The API, final sequence requirements, Strict endings and destination bounds are unchanged. The selected build passed seven native tests in release and ASan, a 128-seed property run, 2,423 release differential cases and 263 ASan cases. The suite separates invalid-input policy differences between libraries from actual failures. Guard bytes and ASan found no boundary violations. Blood's heap counter reported zero allocations throughout the timed matrix. Runner size increased from 198,152 to 199,432 bytes. New cold and incremental build timings are N/A. The [v0.1.0 timings](builds.md) remain historical. [Invariants and test scope](blood.md) distinguish tested behavior from static guarantees.
