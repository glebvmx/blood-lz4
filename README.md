# blood-lz4 · Native LZ4 Block decoder in Blood

[Русский](README.ru.md) · [Correctness](https://github.com/glebvmx/blood-lz4/actions/workflows/correctness.yml) · [v0.1.1 measurements](results/v0.1.1/optimized/summary.md)

Decode one independent **LZ4 Block** in Blood or compare decompression
throughput with Rattle, Go and C (liblz4). The decoder ports the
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

## v0.1.1 results

For 1 MiB blocks in normal mode, Blood met the median targets for repetitive data at 54,049 MiB/s against 50,000 and for logs at 5,393 MiB/s against 4,000. The 95% interval for repetitive data includes its target. The logs interval is entirely above its target. Silesia reached 3,364 MiB/s against 4,800 and JSON reached 9,138 MiB/s against 11,500. Both intervals stay below target. [Target intervals](results/v0.1.1/report/comparison.md#1-mib-blood-normal-targets)

Among normal-mode decoders, Blood had the highest observed median for zeroes, random, literal-heavy and match-heavy blocks. The table gives median decompressed MiB/s at 1 MiB.

| Workload | Blood normal | Blood Strict | Rattle normal | Rattle Strict | Go | C |
|---|---:|---:|---:|---:|---:|---:|
| zeroes | 75611 | 76792 | 58183 | 57260 | 50492 | 18192 |
| repetitive | 54049 | 53452 | 6476 | 6393 | 95235 | 7452 |
| random | 47502 | 47311 | 45866 | 45384 | 10329 | 43728 |
| json | 9138 | 9539 | 11238 | 11107 | 9381 | 6856 |
| logs | 5393 | 5415 | 6152 | 5732 | 6819 | 6308 |
| silesia | 3364 | 3301 | 3527 | 3630 | 4422 | 4400 |
| literal-heavy | 42522 | 43621 | 39586 | 40961 | 11807 | 35679 |
| match-heavy | 78834 | 81030 | 58977 | 60987 | 54775 | 58746 |

In the warm paired comparison with v0.1.0, Blood normal was 8.31× as fast on repetitive data, 1.39× on Silesia and 1.36× on logs. JSON measured 1.00× with a 95% interval of 0.993×–1.021×. [Paired measurements](results/v0.1.1/paired-final/summary.csv)

The [paired regression check](docs/performance.md#regression-check) found eight slower cases in Normal and nine in Strict with individual intervals below parity. On 1 KiB of zeroes, Normal took 33.6 ns/block versus 28.1 ns in v0.1.0.

![Median decompressed MiB/s](results/v0.1.1/optimized/throughput.svg)

[Full tables](results/v0.1.1/optimized/summary.md) · [Latency graphs](results/v0.1.1/optimized/latency.svg) · [Raw CSV](results/v0.1.1/optimized/raw.csv) · [Raw JSON](results/v0.1.1/optimized/raw.json) · [Performance analysis](docs/performance.md) · [v0.1.0 results](docs/results.md)

## Reproduce and check

The Go harness verifies decoded bytes before timing. Each full run covers
48 precompressed blocks, six configurations and 30 process observations
per combination. Warmed runs reuse buffers and pin the decoders to a logical
CPU on a shared Ryzen 9 5900X. Unchanged controls also shifted between the
two full runs. The latency p95 describes process-average ns/block.
[v0.1.1 reproduction](docs/perf-method.md) · [Builds and pins](docs/builds.md) · [Tests and profiling](docs/reproduce.md)

Blood release tests, ASan, seeded cases, guard bytes and differential checks
cover different failure modes. The compiler's verified arithmetic and
bounds checks cover parts of this implementation. The original Rattle
proofs apply to their own source. [Evidence and limitations](docs/blood.md)

Apache-2.0. [License](LICENSE) · [Provenance](NOTICE)
