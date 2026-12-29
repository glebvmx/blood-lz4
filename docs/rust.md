# Where safe Rust and Blood trade places

[Русский](rust.ru.md) · [Reproduction](rust-method.md) · [Five-language tables with intervals](../results/v0.1.2/report/comparison.md)

The first study asked how much Blood could gain from rewriting its copy loop. The follow-up adds [lz4_flex 1.0.1](https://docs.rs/lz4_flex/1.0.1/lz4_flex/block/fn.decompress_into.html), an independent safe Rust implementation. It can write a raw block into a reusable slice, making it possible to compare like operations. All four existing runners and all 48 input pairs retained their SHA-256 digests. The Blood source and API are unchanged.

## One mebibyte, two experiments

The middle columns give median decoded MiB/s in the seven-way run, including both Strict series in the schedule. The last column comes from **a separate paired experiment** using only Blood Normal and Rust. Each ratio divides Blood latency by Rust latency in one pair. Above 1 favors Rust, below 1 favors Blood. The median of ratios can differ from a ratio of medians.

| Workload | Blood | Rust | Paired median [95% CI] |
|---|---:|---:|---|
| zeroes | 59696 | 70138 | 1.048 [1.035–1.057] |
| repetitive | 54911 | 53875 | 0.976 [0.938–1.044] |
| random | 45216 | 45080 | 0.942 [0.917–0.968] |
| JSON | 10097 | 9139 | 0.832 [0.746–0.844] |
| logs | 6003 | 6640 | 1.111 [1.098–1.135] |
| Silesia | 4337 | 4638 | 1.087 [1.073–1.118] |
| literal-heavy | 41957 | 39793 | 0.935 [0.919–0.946] |
| match-heavy | 75349 | 76682 | 1.031 [1.002–1.114] |

Across all 48 size and data combinations, 21 paired intervals favored Rust and 17 favored Blood. Ten included parity. The intervals are individual, without multiple-comparison adjustment. The shared CPU, other jobs and changing frequency limit what a small difference can establish. [Raw paired runs](../results/v0.1.2/paired/raw.csv) · [Paired summaries](../results/v0.1.2/paired/summary.csv) · [Load](../results/v0.1.2/matrix/load.txt)

Three observations help interpret the numbers.

* With the 56-byte period on repetitive data, Blood and Rust are close. Go reached 94,926 MiB/s. The narrower question of which of these two safe decoders is faster remains open on this fixture.
* On Silesia Rust led Blood in both studies. In the seven-way run Go reached 5,416, C 5,159 and Rattle Normal 4,727 MiB/s. On JSON, Blood led Rust, and Rattle reached 12,094. The [block composition](../results/v0.1.1/shape/summary.md) shows how little overlapping expansion matters to either block.
* Unchanged Blood measured 4,337 MiB/s on Silesia here and 3,364 in the [v0.1.1 run](performance.md). That variation is a reason to keep the original targets tied to the original experiment. Absolute rates from different sessions cannot isolate implementation effects.

## The transition at distance 16

Each synthetic block has 128 literal bytes, a single match and five final literals. The [offset sweep](../results/v0.1.2/offsets/summary.csv) covers five lengths and 128 distances. The table shows median decoded MiB/s with a 65,536-byte match.

| Distance | Blood | Rust |
|---:|---:|---:|
| 1 | 99535 | 101293 |
| 7 | 43571 | 1593 |
| 15 | 43912 | 1853 |
| 16 | 50647 | 73172 |
| 17 | 44002 | 74034 |
| 56 | 44876 | 79195 |
| 64 | 43556 | 71508 |

The [pinned Rust implementation](https://github.com/PSeitz/lz4_flex/blob/3985f3d17268feb6894f5c313b6012d428af1454/src/block/decompress.rs#L317-L345) fills distance 1. Its general overlapping path uses a forward byte loop for distances 2–15. Starting at 16, each full copy doubles the initialized prefix. The [machine code](../results/v0.1.2/codegen/rustdec.txt) shows byte loads and stores at 0x18cbe and 0x18cc3 and a call to memcpy at 0x18e58 in the doubling path. The Rust median fell from 33,804 ns at 15 to 856 ns at 16. IQRs were 36,603 and 238 ns. The slower side had considerable dispersion. The change also appears at length 4096, where the medians were 1878 and 66 ns.

[Blood](../src/block.blood) grows the effective period for long matches beginning at length 256 and switches to a forward loop once the read distance reaches 512 bytes. This avoids a similar discontinuity between 15 and 16. Rust continues doubling. A 65,536-byte synthetic match and the roughly one-mebibyte repetitive fixture give different rankings even at distance 56. Actual block shape, alignment and working set matter. These timings and listings cannot apportion the difference to individual hardware stalls. [Raw sweep](../results/v0.1.2/offsets/raw.csv)

## Correctness and measurement limits

Blood Normal and Rust agreed on acceptance and decoded bytes in [2,423 fixtures](../results/v0.1.2/differential.txt). The other controls produced 1,235 differences outside the common contract. The count is per control comparison. These tests do not establish equivalence for every malformed block or assign Rust the project's Strict policy.

The [matrix](../results/v0.1.2/matrix/summary.csv) includes latency, throughput, p95, IQR, measured allocations where available, binary size and process peak RSS. Rust allocations are N/A. Reusing one destination and forbidding unsafe Rust do not measure heap activity. The Blood counter remained at zero. [Raw CSV](../results/v0.1.2/matrix/raw.csv) · [Raw JSON](../results/v0.1.2/matrix/raw.json) · [Per-series confidence intervals](../results/v0.1.2/report/summary.json)
