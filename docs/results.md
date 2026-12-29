# What changed in v0.1.0

This report covers the original release. The [v0.1.1 performance study](performance.md) starts from the last stage below.

The measurements cover 48 blocks with six modes and 20 independent process
observations each, repeated at three revisions. The full records include
input and executable hashes, p95, IQR, minima, maxima, allocation counters
and process memory. Each run checked the decoded bytes against the fixture
and checked a rotating checksum after every timed batch.

| Stage | Decoder revision | Summary and raw data | Profiles |
|---|---|---|---|
| Forward copy | [0dc7e56](https://github.com/glebvmx/blood-lz4/commit/0dc7e562bac3124ded805a09e9d50f6bef4ab483) | [Table](../results/baseline/summary.md) · [CSV](../results/baseline/raw.csv) · [JSON](../results/baseline/raw.json) | [Samples](../results/baseline/samples.txt) · [Assembly](../results/baseline/assembly.txt) |
| Periodic lanes | [4705402](https://github.com/glebvmx/blood-lz4/commit/47054027e91738236545a2b5743d23e858d692d4) | [Table](../results/lanes/summary.md) · [CSV](../results/lanes/raw.csv) · [JSON](../results/lanes/raw.json) | [Samples](../results/lanes/samples.txt) · [Assembly](../results/lanes/assembly.txt) |
| Lanes and short sequences | [f4f19d3](https://github.com/glebvmx/blood-lz4/commit/f4f19d3373f94718e5b6b1ebfd7d8bbae5f361e1) | [Table](../results/optimized/summary.md) · [CSV](../results/optimized/raw.csv) · [JSON](../results/optimized/raw.json) | [Samples](../results/optimized/samples.txt) · [Assembly](../results/optimized/assembly.txt) |

## Observed trade-offs

Median ns/block for Blood normal. Each column used the same packed bytes.

| Workload | Forward copy | Periodic lanes | With short probe |
|---|---:|---:|---:|
| Match-heavy 1 MiB | 1,487,723 | 13,478 | 16,355 |
| JSON 1 MiB | 502,078 | 652,822 | 110,060 |
| Silesia 1 MiB | 867,532 | 1,005,263 | 381,695 |
| JSON 64 B | 7.35 | 8.13 | 13.12 |

* **Long matches.** The original offset-1 loop reads the preceding byte
  on every iteration. All 445 mapped SIGPROF samples in the baseline
  match-heavy case landed in the decoder. Its assembly includes vector
  paths for sufficiently distant data and scalar copies for close matches.
  Filling a repeated byte removed this dependency. Clang lowered the
  bounded fill to `memset`. The final 1 MiB match case took about 91 times
  less time than the baseline. The faster profiles have only four to seven
  mapped samples each, too few to estimate precise function shares.
* **Short sequences.** The first change regressed on JSON. Its general
  expansion path checks distance, seeds and tail lengths for each match.
  The short probe copies a qualifying sequence using fixed snapshots and
  skips that work. On the same 1 MiB JSON fixture the final version was
  4.56× faster than baseline. The 64-byte JSON fixture is a single
  literal sequence. Its token has a literal nibble of 15, so it skips
  the short probe entirely. The unchanged controls also slowed down
  on that fixture. The measurements do not establish the cause of
  the regression.
* **Literal traffic.** The original literal loop already compiled to
  `memcpy`. In the final 1 MiB literal-heavy case Blood normal measured
  44,473 MiB/s, C 42,742 and Rattle normal 42,221. The working set is
  reused. These rates describe cached block decoding.
* **Mixed input.** On 1 MiB Silesia, Blood normal achieved 2,621 MiB/s,
  about 38% below Rattle normal, 46% below Go and 44% below C. The
  fast path covers only independent short matches within its two size
  guards. Irregular sequences fall back to general parsing and forward
  expansion. The port probes one sequence at a time while Rattle can
  probe a pair. These are plausible contributors. No hardware branch
  or cache counters were available to attribute the gap.
* **Strict.** At 1 MiB, JSON changed from 110,060 to 116,514 ns/block
  with Strict. On Silesia the medians were 381,695 and 380,424 ns/block.
  Both modes share the same loop and perform the policy decision at the
  end. Variation in the shared host can be larger than this difference.

For all 48 inputs the median ratio of baseline to final median time was
1.778× in normal mode and 1.799× in Strict. The slowest relative case for
both modes was JSON 64 B. The geometric means are strongly influenced by
the synthetic distance-1 cases. [First change](../results/lanes/comparison.md) · [Final comparison](../results/comparison.md) · [Load and build timings](builds.md)

## Correctness and bounds

The final build passed five native Blood tests with release optimization
and with AddressSanitizer, a 64-seed sweep of the parameterized test,
and the 263-case differential suite with both the release and ASan drivers.
The extended release run used seed 71221 and 512 trials, producing 1,271
fixtures. All Blood and Rattle acceptance and byte comparisons passed.
The extended suite recorded 629 control differences outside the common
valid-block contract. Multiple backends can disagree on one fixture.
For example, some truncated sequences without a final token were accepted
by Go. Rattle is the policy reference for these cases.

The final BIR report lists 24 proved and 11 checked operations for
`decode_into`, 4 and 13 for `expand`, and 3 and 1 for `length`. These
counts concern compiler checks. Runtime tests separately cover buffer guards,
periodic semantics, input errors and the threshold between the generic
and short paths. Blood reported zero heap allocations across all 1,920
final timed batches. [BIR output](../results/optimized/prove.txt) · [Trust boundaries](blood.md)
