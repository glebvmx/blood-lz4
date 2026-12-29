# blood-lz4 · Native LZ4 Block decoder in Blood

[Русский](README.ru.md) · [Correctness](https://github.com/glebvmx/blood-lz4/actions/workflows/correctness.yml) · [v0.1.2 measurements](results/v0.1.2/matrix/summary.md)

Decode one independent **LZ4 Block** in Blood or compare decompression
throughput with Rattle, Go, C (liblz4) and Rust (lz4_flex). The decoder ports the
sequence grammar, two ending policies and bounded copy strategies of
[rattle-rnd v0.1.5](https://github.com/glebvmx/rattle-rnd/tree/5fdfae7de9def70c0ff9131015d52b8feb4e4057).
The decoder uses the standard library, has no FFI and needs no host effects.
The caller supplies a destination slice and a capacity suitable for its data.
The input must be raw block bytes. Frames, prefixed lengths and external
dictionaries are outside this API.

## Decode into a reusable buffer

With the [pinned Blood toolchain](docs/reproduce.md), place this function in
a sibling source file under `src/` or copy [block.blood](src/block.blood)
into your Blood package.

```blood
namespace example

pub fn read_twice() -> bool {
    let dst = [0u8; 64]
    let data = [80u8, 104u8, 101u8, 108u8, 108u8, 111u8]
    let n = block.decode_into(data, mut dst, .Strict) ?? return false
    if n != 5 || dst[0] != 104 { return false }
    let m = block.decode_into([16u8, 65u8], mut dst, .Normal) ?? return false
    m == 1 && dst[0] == 65
}
```

Consume only `dst[..n]` after `.Some(n)`. The entire slice is scratch,
including the suffix. Discard partial writes on `.None`, which covers both
malformed input and insufficient capacity. Reuse never carries a dictionary
between calls. The included research driver accepts a capacity in bytes.

```sh
mkdir -p bin .work
blood build --release --opt 3 driver.main -o bin/blood
printf '\120hello' > .work/hello.lz4
bin/blood decode strict .work/hello.lz4 5 .work/hello.txt
cat .work/hello.txt
```

## How it works

Both modes require a final literal-only sequence and ignore its low token
nibble. After any match, Strict requires at least five final literals and
at least twelve decoded bytes from the start of the last match to the end.
Literal-only blocks can be shorter. The bytes `00` encode empty output.
An empty input is malformed.

The parser bounds length extensions by the remaining destination space,
validates little-endian offsets against the current output, and checks the
input before each load. Guarded 32-byte snapshots handle independent
matches up to 64 bytes and short literal runs. Long matches can grow the
initialized period before a forward copy. A one-byte period uses a fill.
[Architecture and verification](docs/blood.md)

## v0.1.2 benchmark

The matrix adds Rust in Normal mode with `lz4_flex` 1.0.1 and reuses the
four original Blood, Rattle, Go and C executables byte for byte. The
unchanged executables show between-run variation, which limits conclusions
from comparisons with the earlier matrix. [Executable hashes](results/v0.1.2/runners.sha256) · [Cross-run comparison](results/v0.1.2/report/comparison.md)

For 1 MiB blocks in this run, Rust had the highest observed Normal-mode
median on zeroes and match-heavy data. The table gives rounded median
throughput in decompressed MiB/s. [Rust analysis](docs/rust.md) · [Exact medians](results/v0.1.2/matrix/summary.csv)

| Workload | Blood Normal | Blood Strict | Rattle Normal | Rattle Strict | Go | C | Rust |
|---|---:|---:|---:|---:|---:|---:|---:|
| zeroes | 59696 | 64060 | 45825 | 46011 | 37949 | 14292 | 70138 |
| repetitive | 54911 | 57497 | 6518 | 6642 | 94926 | 7433 | 53875 |
| random | 45216 | 45938 | 42362 | 43783 | 12633 | 41564 | 45080 |
| json | 10097 | 10117 | 12094 | 12202 | 10759 | 7364 | 9139 |
| logs | 6003 | 6002 | 6386 | 6407 | 7068 | 6578 | 6640 |
| silesia | 4337 | 4297 | 4727 | 4714 | 5416 | 5159 | 4638 |
| literal-heavy | 41957 | 42583 | 41207 | 41243 | 12042 | 36467 | 39793 |
| match-heavy | 75349 | 67556 | 53658 | 57251 | 52678 | 55720 | 76682 |

![Median decompressed MiB/s](results/v0.1.2/matrix/throughput.svg)

[Full tables](results/v0.1.2/matrix/summary.md) · [Latency graphs](results/v0.1.2/matrix/latency.svg) · [Raw CSV](results/v0.1.2/matrix/raw.csv) · [Raw JSON](results/v0.1.2/matrix/raw.json)

## v0.1.1 optimization study

The six-configuration study measured Blood changes against v0.1.0. At 1 MiB
in Normal mode, Blood measured 54,049 MiB/s on repetitive data against a
50,000 target and 5,393 MiB/s on logs against 4,000. The 95% interval for
repetitive included its target and the logs interval cleared its target.
Silesia reached 3,364 MiB/s against 4,800 and JSON reached 9,138 MiB/s
against 11,500. Both intervals stayed below target. [Target intervals](results/v0.1.1/report/comparison.md#1-mib-blood-normal-targets)

Warmed 1 MiB pairs measured Blood Normal speedups of 8.31× on repetitive,
1.39× on Silesia and 1.36× on logs. JSON measured 1.00× with a 95% interval
of 0.993×–1.021×. The regression check found eight slower cases in Normal and
nine in Strict with individual intervals below parity. [Performance analysis](docs/performance.md) · [Paired measurements](results/v0.1.1/paired-final/summary.csv) · [Regression check](docs/performance.md#regression-check)

[v0.1.1 tables](results/v0.1.1/optimized/summary.md) · [Throughput](results/v0.1.1/optimized/throughput.svg) · [Latency](results/v0.1.1/optimized/latency.svg) · [Raw CSV](results/v0.1.1/optimized/raw.csv) · [Raw JSON](results/v0.1.1/optimized/raw.json) · [v0.1.0 results](docs/results.md)

## Reproduce and check

The Go harness verifies decoded bytes before timing. The v0.1.2 run covers
48 precompressed blocks, seven configurations and 30 process observations
per combination. Warmed runs reuse buffers and pin the decoders to a logical
CPU on a shared Ryzen 9 5900X. The latency p95 describes process-average ns/block.
[v0.1.2 reproduction](docs/rust-method.md) · [v0.1.1 reproduction](docs/perf-method.md) · [Builds and pins](docs/builds.md) · [Tests and profiling](docs/reproduce.md)

Blood release tests, ASan, seeded cases, guard bytes and differential checks
cover different failure modes. The compiler's verified arithmetic and
bounds checks cover parts of this implementation. The original Rattle
proofs apply to their own source. [Evidence and limitations](docs/blood.md)

Apache-2.0. [License](LICENSE) · [Provenance](NOTICE)
