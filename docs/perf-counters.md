# Reproduce PMU counts and sampled code attribution

Use the pinned runners and verified 1 MiB blocks. The PMU runs used logical CPU 19 on the Ryzen 9 5900X, with SMT sibling 7. The baseline ran alongside the offset sweep on CPU 21. The selected Blood decoder was profiled in a separate run. Treat the counts as diagnostic observations under those host conditions. [Measurement procedure](perf-method.md)

| Tool | Version | Debian package SHA-256 |
| --- | --- | --- |
| `linux-perf` | `6.12.122-1` | `71018214ae5933ee301e65583f2b5420ce530fb15830eef42a4a206474d04419` |
| `llvm-19` | `1:19.1.7-3+b1` | `0b1b7263f4f45e261099240fdbf00fc14b42b88410fd829e041bf83ea45866cb` |
| GNU `objdump` and `objcopy` | Debian binutils `2.44` | N/A |

The Debian packages were checked against signed archive metadata. The site launcher supplied through `-perf` granted access to `perf` and ran the benchmark commands under the unprivileged caller. The host kept `perf_event_paranoid` at `3` and no sysctls changed. Set `PERF_LAUNCHER` to an authorized launcher where the site requires one. On a host where the caller already has event access, the default `perf` is sufficient. Use the pinned `perf` on `PATH` for offline report, script and annotation commands.

## Collect counts and cycle samples

Place byte-identical copies of the five baseline runners in `.work/pe/controls`, including the pinned `gopure` runner. The selected Blood binary belongs at `.work/pe/final/blood`. Run from the project root with fresh `-out` directories.

```sh
mkdir -p bin
for tool in pmu counters hot flame; do
  go build -o "bin/$tool" "./cmd/$tool"
done
perf_launcher=${PERF_LAUNCHER:-perf}
bin/pmu -cpu 19 -samples 3 -bin .work/pe/controls -blocks .work/blocks \
  -perf "$perf_launcher" -out .work/pe/base
bin/pmu -cpu 19 -samples 3 -bin .work/pe/final -blocks .work/blocks \
  -perf "$perf_launcher" -decoders blood -out .work/pe/after
bin/counters .work/pe/base/counts.csv > .work/pe/base/summary.md
bin/counters .work/pe/after/counts.csv > .work/pe/after/summary.md
```

Each normal-mode decoder sees the same repetitive, Silesia, logs and JSON blocks. `pmu` calibrates iterations for a roughly 300 ms internal timed batch, uses 32 warmup decodes and checks the runner checksum. It measures three fresh processes per event set. Set 0 includes cycles, instructions, branches and branch misses. Set 1 includes cache references and misses, frontend and backend stalled cycles and the AMD `ls_bad_status2.stli_other` event. Unsupported events remain `N/A`. The exported raw counts retain the counter runtime and running percentage.

The `:u` events count user-space activity across the process, including startup, preparation and warmup. The denominator is `1048576 × (warmup + iterations)` decoded bytes. IPC and miss ratios are computed within each observation before taking the median. Use the internal-timer results for latency and throughput. The separate `perf record` runs request `cycles:u` at 997 Hz with frame-pointer call graphs and three times the calibrated timed iterations. [Baseline counts](../results/v0.1.1/pmu-base/counts.csv) · [Baseline summary](../results/v0.1.1/pmu-base/summary.md) · [Selected Blood counts](../results/v0.1.1/pmu-after/counts.csv) · [Selected Blood summary](../results/v0.1.1/pmu-after/summary.md)

## Map Blood release samples

The [retrospective SHA-256 manifest](../results/v0.1.1/pmu.sha256) identifies four packed inputs, six executables, two count tables and 24 retained release recordings. We checked the command header of every recording for CPU 19, the executable, block, mode, size, warmup and three times the corresponding calibrated iteration count. The input and binary digests agree with the benchmark records. These digests were taken after collection. They allow integrity checks on the retained files, without proving their state at sampling time. The raw perf files contain host metadata and remain private. Published CSVs, folded stacks and annotations support independent checks of the summaries. New recordings will differ.

```sh
sha256sum --check --strict results/v0.1.1/pmu.sha256
perf report --header-only -i .work/pe/base/blood-repetitive.data
```

The measured Blood binaries have stripped local symbols. For these exact binaries, the caller, function prologues and padding in the disassembly, together with a separate `--symbols` diagnostic, locate the relevant ranges. The offsets below are relative to each ELF `.text` section. End addresses are exclusive. `unattributed_tail` prevents the last mapped name from extending beyond the inspected range.

| Blood build | `.text` VA | Inspected VA range | Synthetic symbol offsets |
| --- | --- | --- | --- |
| Baseline | `0x6640` | `0x9b00`–`0xb01d` | `block.decode_into` at `0x34c0`, `unattributed_tail` at `0x49dd` |
| Selected | `0x6700` | `0x9b80`–`0xb50f` | `block.decode_into` at `0x3480`, `block.expand` at `0x39c0`, `unattributed_tail` at `0x4e0f` |

Add the symbols to copies under a `--symfs` directory that mirrors the absolute runner paths recorded by `perf`. Dump `.text` into temporary files with explicit ELF output paths, verify the original section digest and compare the section bytes. Keep the original executables for all measurement runs.

```sh
set -eu
symfs="$PWD/.work/pe/sym"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT

symbol_copy() {
  original=$(realpath "$1")
  digest=$2
  shift 2
  copy="$symfs$original"
  mkdir -p -- "$(dirname "$copy")"
  objcopy "$@" "$original" "$copy"
  objcopy --dump-section ".text=$scratch/original.text" "$original" "$scratch/original.elf"
  objcopy --dump-section ".text=$scratch/symbols.text" "$copy" "$scratch/symbols.elf"
  printf '%s  %s\n' "$digest" "$scratch/original.text" | sha256sum --check --strict
  cmp "$scratch/original.text" "$scratch/symbols.text"
}

symbol_copy .work/pe/controls/blood 07d160d0f6200435d1ded03eae8ad4b3b4114d90d54c59bc3b0529b52d8ed699 \
  --add-symbol 'block.decode_into=.text:0x34c0,global,function' \
  --add-symbol 'unattributed_tail=.text:0x49dd,global,function'
symbol_copy .work/pe/final/blood e54d2363dc45d0fcf161fc6ed1ef828e949f2c0af4e4f7d22c24dad0b5eca79e \
  --add-symbol 'block.decode_into=.text:0x3480,global,function' \
  --add-symbol 'block.expand=.text:0x39c0,global,function' \
  --add-symbol 'unattributed_tail=.text:0x4e0f,global,function'
```

`hot` runs `perf report` for flat leaf overhead and `perf script` for sampled offsets and frame-pointer stacks. It passes `--symfs` for Blood only. `flame` renders SVGs and exports folded stacks, retaining samples with at least one frame from the named runner. Missing frames can limit call-path attribution. The output commands below use the published report paths. For a separate replay, select fresh output directories.

```sh
bin/hot -dir .work/pe/base -out results/v0.1.1/pmu-base/stacks \
  -symfs "$PWD/.work/pe/sym" -flame bin/flame
bin/hot -dir .work/pe/after -out results/v0.1.1/pmu-after/stacks \
  -symfs "$PWD/.work/pe/sym" -flame bin/flame
```

The sanitized reports include flat symbol shares, sampled instruction offsets, sample counts and the lost count reported by `perf`. The published offsets use the release maps above. [Baseline profiles](../results/v0.1.1/pmu-base/stacks/summary.md) · [Selected Blood profiles](../results/v0.1.1/pmu-after/stacks/summary.md)

## Inspect disassembly and annotations

Disassemble the same verified binaries and inspect the recorded address ranges. `go tool objdump` identifies the assembly decoder and the distinct pure Go path.

```sh
objdump -d -M intel -j .text --start-address=0x9b00 --stop-address=0xb01d .work/pe/controls/blood
objdump -d -M intel -j .text --start-address=0x9b80 --stop-address=0xb50f .work/pe/final/blood
llvm-objdump-19 -d --x86-asm-syntax=intel --start-address=0x9b80 \
  --stop-address=0xb50f .work/pe/final/blood
objdump -d -M intel --disassemble=LZ4_decompress_safe .work/pe/controls/cdec
objdump -d -M intel -j .text --disassemble='lz4::decode_into' .work/pe/controls/rattle
go tool objdump -s 'lz4block\.decodeBlock\.abi0$' .work/pe/controls/godec
go tool objdump -s 'lz4block\.decodeBlockGo$|runtime\.memmove$' .work/pe/controls/gopure
```

`perf annotate` crashed with the synthetic Blood maps and on the generic Go JSON recording. `perf report` and `perf script` produced the release profiles shown above. For Blood annotation, use separate recordings of diagnostic executables built with `blood build --release --opt 3 --symbols driver.main` at the two pinned source revisions. The diagnostic executables have different addresses. Use their symbols with their own recordings. The successful Blood annotations cover baseline repetitive data and selected logs. [Baseline Blood annotation](../results/v0.1.1/codegen/annotate-blood-base-repetitive.txt) · [Selected Blood annotation](../results/v0.1.1/codegen/annotate-blood-final-logs.txt)

The ordinary release controls also produced successful annotations on the workloads below. Pass each recorded binary's symbol to `perf annotate --stdio`.

```sh
perf annotate --stdio -i .work/pe/base/godec-repetitive.data \
  -s github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0
perf annotate --stdio -i .work/pe/base/cdec-logs.data -s LZ4_decompress_safe
perf annotate --stdio -i .work/pe/base/rattle-silesia.data -s 'lz4::decode_into'
perf annotate --stdio -i .work/pe/base/gopure-repetitive.data -s runtime.memmove
```

The repository includes the disassemblies and successful annotations. [Code-generation records](../results/v0.1.1/codegen/) · [perf stat](https://man7.org/linux/man-pages/man1/perf-stat.1.html) · [perf record](https://man7.org/linux/man-pages/man1/perf-record.1.html) · [perf report](https://man7.org/linux/man-pages/man1/perf-report.1.html) · [perf annotate](https://man7.org/linux/man-pages/man1/perf-annotate.1.html)
