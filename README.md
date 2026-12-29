# blood-lz4 · Native LZ4 Block decoder in Blood

[Русский](README.ru.md) · [Correctness](https://github.com/glebvmx/blood-lz4/actions/workflows/correctness.yml) · [Measurements](results/optimized/summary.md)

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
input before each load. Short non-overlapping sequences can use two
checked snapshots. A one-byte period becomes a fill. Longer overlapping
matches expand forward, doubling the available period before ordered
32-byte copies and finishing with a bounded tail. These fast paths are
written in Blood. [Architecture and verification](docs/blood.md)

## Results

At 1 MiB, Blood normal reached 61,144 MiB/s on an offset-1 match and 2,621 MiB/s on Silesia. Rattle reached 50,799 and 4,237 MiB/s respectively. Across the 48 cases the median speedup over the first Blood implementation was 1.78×. Small inputs sometimes regressed, including JSON at 64 bytes. The table gives median decompressed MiB/s.

| 1 MiB | Blood | Blood Strict | Rattle | Rattle Strict | Go | C |
|---|---:|---:|---:|---:|---:|---:|
| zeroes | 80263 | 79744 | 58465 | 59306 | 53678 | 19426 |
| repetitive | 6292 | 6297 | 6317 | 6314 | 55739 | 6952 |
| random | 46901 | 46189 | 45293 | 44757 | 11544 | 43796 |
| json | 9092 | 8607 | 11698 | 10375 | 9672 | 6202 |
| logs | 2570 | 2652 | 3775 | 3929 | 5502 | 4875 |
| silesia | 2621 | 2630 | 4237 | 3984 | 4825 | 4720 |
| literal-heavy | 44473 | 44728 | 42221 | 44444 | 12112 | 42742 |
| match-heavy | 61144 | 68552 | 50799 | 47100 | 39631 | 48799 |

![Median decompressed MiB/s](results/optimized/throughput.svg)

[Full tables](results/optimized/summary.md) · [Latency graphs](results/optimized/latency.svg) · [Raw CSV](results/optimized/raw.csv) · [Raw JSON](results/optimized/raw.json) · [All speedups and regressions](results/comparison.md) · [Analysis](docs/results.md)

## Reproduce and check

The Go harness validates outputs before timing. Each of three runs contains
48 precompressed fixtures, six modes and 20 independent processes per
combination. The baseline, the first change and the final short-copy path
are all retained. The study used a shared Ryzen 9 5900X with CPU affinity.
Differences include load variation. The reported p95 is over process-average
ns/block. [Builds and pins](docs/builds.md) · [Tests and profiling](docs/reproduce.md) · [Benchmark protocol](docs/benchmark.md)

Blood release tests, ASan, seeded cases, guard bytes and differential checks
cover different failure modes. The compiler's verified arithmetic and
bounds checks cover parts of this implementation. The original Rattle
proofs apply to their own source. [Evidence and limitations](docs/blood.md)

Apache-2.0. [License](LICENSE) · [Provenance](NOTICE)
